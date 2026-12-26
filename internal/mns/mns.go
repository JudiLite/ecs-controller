// Package mns implements the small read-only subset of the Alibaba Cloud MNS
// API needed to discover queues and receive messages. It never calls any
// message-mutating API: no SendMessage, ChangeMessageVisibility, or
// DeleteMessage. A message can become briefly invisible after ReceiveMessage
// (that is part of MNS receive semantics), but it remains in the queue.
package mns

import (
	"context"
	"crypto/hmac"
	"crypto/md5"
	"crypto/sha1"
	"encoding/base64"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"time"
)

const (
	apiVersion = "2015-06-06"
	maxBatch   = 16
)

// APIError is an error returned by the MNS XML API.
type APIError struct {
	Code       string
	Message    string
	HTTPStatus int
}

func (e *APIError) Error() string {
	if e == nil {
		return ""
	}
	if e.Message == "" {
		return fmt.Sprintf("MNS %s (HTTP %d)", e.Code, e.HTTPStatus)
	}
	return fmt.Sprintf("MNS %s (HTTP %d): %s", e.Code, e.HTTPStatus, e.Message)
}

// IsMessageNotExist reports the normal empty-queue response.
func IsMessageNotExist(err error) bool {
	var apiErr *APIError
	return errors.As(err, &apiErr) && apiErr != nil && strings.EqualFold(apiErr.Code, "MessageNotExist")
}

// IsPermissionError reports errors that normally mean the AK is valid but the
// account has not granted the MNS read-only permission or has not activated
// MNS. The monitor treats these as a quiet, retryable discovery state.
func IsPermissionError(err error) bool {
	var apiErr *APIError
	if !errors.As(err, &apiErr) || apiErr == nil {
		return false
	}
	switch strings.ToLower(apiErr.Code) {
	case "accessdenied", "forbidden", "invalidaccesskeyid", "signaturedoesnotmatch",
		"invalidauthorizationheader", "usernotauthorized", "unauthorized", "nosuchservice":
		return true
	}
	return apiErr.HTTPStatus == http.StatusForbidden || apiErr.HTTPStatus == http.StatusUnauthorized
}

// Client is an MNS client bound to one account and region.
type Client struct {
	Endpoint        string
	AccessKeyID     string
	AccessKeySecret string
	HTTPClient      *http.Client
	Now             func() time.Time
}

// Queue is one discovered MNS queue.
type Queue struct {
	Name string
	URL  string
}

// Message is a message returned by BatchReceiveMessage.
type Message struct {
	MessageID     string `xml:"MessageId"`
	MessageBody   string `xml:"MessageBody"`
	EnqueueTime   int64  `xml:"EnqueueTime"`
	DequeueCount  int64  `xml:"DequeueCount"`
	Priority      int64  `xml:"Priority"`
	ReceiptHandle string `xml:"ReceiptHandle"`
}

// NewClient builds the legacy account-scoped MNS endpoint, which is the
// endpoint used by AliyunMNSReadOnlyAccess and the MNS queue APIs.
func NewClient(accountID, region, accessKeyID, accessKeySecret string) *Client {
	accountID = strings.TrimSpace(accountID)
	region = strings.TrimSpace(region)
	endpoint := ""
	if accountID != "" && region != "" {
		endpoint = fmt.Sprintf("https://%s.mns.%s.aliyuncs.com", accountID, region)
	}
	return &Client{
		Endpoint:        endpoint,
		AccessKeyID:     strings.TrimSpace(accessKeyID),
		AccessKeySecret: strings.TrimSpace(accessKeySecret),
		HTTPClient:      &http.Client{Timeout: 20 * time.Second},
	}
}

// ListQueues lists every queue in the client's account/region. It only uses
// ListQueue, a read action covered by AliyunMNSReadOnlyAccess.
func (c *Client) ListQueues(ctx context.Context) ([]Queue, error) {
	if c == nil || c.Endpoint == "" {
		return nil, fmt.Errorf("MNS endpoint is not configured")
	}
	var out []Queue
	marker := ""
	for page := 0; page < 100; page++ {
		headers := map[string]string{"x-mns-ret-number": "1000"}
		if marker != "" {
			headers["x-mns-marker"] = marker
		}
		body, err := c.do(ctx, http.MethodGet, "queues", headers)
		if err != nil {
			return nil, err
		}
		var response struct {
			Queues []struct {
				QueueURL string `xml:"QueueURL"`
			} `xml:"Queue"`
			NextMarker string `xml:"NextMarker"`
		}
		if err := xml.Unmarshal(body, &response); err != nil {
			return nil, fmt.Errorf("decode MNS ListQueue response: %w", err)
		}
		for _, item := range response.Queues {
			name := queueNameFromURL(item.QueueURL)
			if name == "" {
				continue
			}
			out = append(out, Queue{Name: name, URL: item.QueueURL})
		}
		if strings.TrimSpace(response.NextMarker) == "" {
			break
		}
		marker = response.NextMarker
	}
	return out, nil
}

// ReceiveMessages calls BatchReceiveMessage without deleting or explicitly
// changing visibility. The queue's configured visibility timeout applies.
// Messages left undeleted remain in MNS and can be received again later;
// callers are expected to deduplicate by MessageID.
func (c *Client) ReceiveMessages(ctx context.Context, queueName string, max int) ([]Message, error) {
	if c == nil || c.Endpoint == "" {
		return nil, fmt.Errorf("MNS endpoint is not configured")
	}
	queueName = strings.TrimSpace(queueName)
	if queueName == "" {
		return nil, fmt.Errorf("MNS queue name is empty")
	}
	if max <= 0 || max > maxBatch {
		max = maxBatch
	}
	resource := fmt.Sprintf("queues/%s/messages?numOfMessages=%d", url.PathEscape(queueName), max)
	body, err := c.do(ctx, http.MethodGet, resource, nil)
	if err != nil {
		if IsMessageNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	var response struct {
		Messages []Message `xml:"Message"`
	}
	if err := xml.Unmarshal(body, &response); err != nil {
		return nil, fmt.Errorf("decode MNS ReceiveMessage response: %w", err)
	}
	return response.Messages, nil
}

func queueNameFromURL(raw string) string {
	parsed, err := url.Parse(strings.TrimSpace(raw))
	if err != nil {
		return ""
	}
	path := strings.TrimRight(parsed.Path, "/")
	const prefix = "/queues/"
	if !strings.HasPrefix(path, prefix) {
		return ""
	}
	name, err := url.PathUnescape(strings.TrimPrefix(path, prefix))
	if err != nil {
		return ""
	}
	return strings.TrimSpace(name)
}

func (c *Client) do(ctx context.Context, method, resource string, extraHeaders map[string]string) ([]byte, error) {
	if c.Endpoint == "" || c.AccessKeyID == "" || c.AccessKeySecret == "" {
		return nil, fmt.Errorf("MNS client is not configured")
	}
	endpoint := strings.TrimRight(c.Endpoint, "/")
	target := endpoint + "/" + resource
	req, err := http.NewRequestWithContext(ctx, method, target, nil)
	if err != nil {
		return nil, err
	}

	now := time.Now
	if c.Now != nil {
		now = c.Now
	}
	date := now().UTC().Format(http.TimeFormat)
	// The official MNS SDK base64-encodes the lowercase hex MD5 string, not
	// the raw 16-byte digest. Mirror that wire format for compatibility.
	sum := md5.Sum(nil)
	contentMD5 := base64.StdEncoding.EncodeToString([]byte(fmt.Sprintf("%x", sum)))
	headers := map[string]string{
		"Content-Type":  "application/xml",
		"Content-MD5":   contentMD5,
		"Date":          date,
		"x-mns-version": apiVersion,
	}
	for key, value := range extraHeaders {
		lower := strings.ToLower(strings.TrimSpace(key))
		if strings.HasPrefix(lower, "x-mns-") {
			headers[lower] = strings.TrimSpace(value)
		}
	}
	canonicalHeaders := make([]string, 0, len(headers))
	for key, value := range headers {
		if strings.HasPrefix(strings.ToLower(key), "x-mns-") {
			canonicalHeaders = append(canonicalHeaders, strings.ToLower(key)+":"+strings.TrimSpace(value))
		}
	}
	sort.Strings(canonicalHeaders)
	stringToSign := method + "\n" + contentMD5 + "\n" + headers["Content-Type"] + "\n" + date + "\n" +
		strings.Join(canonicalHeaders, "\n") + "\n/" + resource
	mac := hmac.New(sha1.New, []byte(c.AccessKeySecret))
	_, _ = mac.Write([]byte(stringToSign))
	signature := base64.StdEncoding.EncodeToString(mac.Sum(nil))

	for key, value := range headers {
		req.Header.Set(key, value)
	}
	req.Header.Set("Authorization", "MNS "+c.AccessKeyID+":"+signature)

	client := c.HTTPClient
	if client == nil {
		client = http.DefaultClient
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return nil, err
	}
	if resp.StatusCode >= 300 {
		var apiErr struct {
			Code      string `xml:"Code"`
			Message   string `xml:"Message"`
			RequestID string `xml:"RequestId"`
		}
		_ = xml.Unmarshal(body, &apiErr)
		return nil, &APIError{Code: strings.TrimSpace(apiErr.Code), Message: strings.TrimSpace(apiErr.Message), HTTPStatus: resp.StatusCode}
	}
	return body, nil
}
