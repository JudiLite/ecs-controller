package mns

import (
	"context"
	"crypto/hmac"
	"crypto/md5"
	"crypto/sha1"
	"encoding/base64"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

type signer struct {
	secret string
	date   time.Time
}

func (s signer) signature(method, resource string, headers map[string]string) string {
	mnsHeaders := []string{}
	for key, value := range headers {
		if strings.HasPrefix(strings.ToLower(key), "x-mns-") {
			mnsHeaders = append(mnsHeaders, strings.ToLower(key)+":"+strings.TrimSpace(value))
		}
	}
	sortStrings(mnsHeaders)
	sum := md5.Sum(nil)
	md5Header := base64.StdEncoding.EncodeToString([]byte(fmt.Sprintf("%x", sum)))
	stringToSign := method + "\n" + md5Header + "\napplication/xml\n" + s.date.UTC().Format(http.TimeFormat) + "\n" +
		strings.Join(mnsHeaders, "\n") + "\n/" + resource
	mac := hmac.New(sha1.New, []byte(s.secret))
	_, _ = mac.Write([]byte(stringToSign))
	return base64.StdEncoding.EncodeToString(mac.Sum(nil))
}

func sortStrings(values []string) {
	for i := 1; i < len(values); i++ {
		for j := i; j > 0 && values[j] < values[j-1]; j-- {
			values[j], values[j-1] = values[j-1], values[j]
		}
	}
}

func TestListQueuesAndReceiveMessages(t *testing.T) {
	now := time.Date(2026, 12, 26, 12, 0, 0, 0, time.UTC)
	var methods []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		methods = append(methods, r.Method)
		resource := strings.TrimPrefix(r.URL.RequestURI(), "/")
		signHeaders := map[string]string{}
		for key, values := range r.Header {
			if strings.HasPrefix(strings.ToLower(key), "x-mns-") && len(values) > 0 {
				signHeaders[key] = values[0]
			}
		}
		expected := "MNS test-ak:" + (signer{secret: "test-secret", date: now}).signature(r.Method, resource, signHeaders)
		if got := r.Header.Get("Authorization"); got != expected {
			t.Errorf("unexpected Authorization for %s: got %q want %q", resource, got, expected)
		}
		if got := r.Header.Get("x-mns-version"); got != apiVersion {
			t.Errorf("unexpected version %q", got)
		}
		emptyMD5 := md5.Sum(nil)
		if got, want := r.Header.Get("Content-MD5"), base64.StdEncoding.EncodeToString([]byte(fmt.Sprintf("%x", emptyMD5))); got != want {
			t.Errorf("unexpected Content-MD5 %q want %q", got, want)
		}
		switch r.URL.Path {
		case "/queues":
			if got := r.Header.Get("x-mns-ret-number"); got != "1000" {
				t.Errorf("unexpected ret number %q", got)
			}
			_, _ = fmt.Fprint(w, `<?xml version="1.0" encoding="UTF-8"?>
<Queues><Queue><QueueURL>https://123.mns.cn-hangzhou.aliyuncs.com/queues/alert-queue</QueueURL></Queue></Queues>`)
		case "/queues/alert-queue/messages":
			if got := r.URL.Query().Get("numOfMessages"); got != "16" {
				t.Errorf("unexpected batch size %q", got)
			}
			if r.URL.Query().Get("peekonly") != "" {
				t.Errorf("peekonly should not be set: %s", r.URL.RawQuery)
			}
			_, _ = fmt.Fprint(w, `<?xml version="1.0" encoding="UTF-8"?>
<Messages><Message><MessageId>msg-1</MessageId><MessageBody>hello</MessageBody><EnqueueTime>1730000000000</EnqueueTime><DequeueCount>1</DequeueCount></Message><Message><MessageId>msg-2</MessageId><MessageBody>world</MessageBody><EnqueueTime>1730000001000</EnqueueTime></Message></Messages>`)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	client := &Client{
		Endpoint:        server.URL,
		AccessKeyID:     "test-ak",
		AccessKeySecret: "test-secret",
		Now:             func() time.Time { return now },
	}
	queues, err := client.ListQueues(context.Background())
	if err != nil {
		t.Fatalf("ListQueues: %v", err)
	}
	if len(queues) != 1 || queues[0].Name != "alert-queue" {
		t.Fatalf("unexpected queues: %#v", queues)
	}
	messages, err := client.ReceiveMessages(context.Background(), "alert-queue", 16)
	if err != nil {
		t.Fatalf("ReceiveMessages: %v", err)
	}
	if len(messages) != 2 || messages[0].MessageID != "msg-1" || messages[1].MessageBody != "world" {
		t.Fatalf("unexpected messages: %#v", messages)
	}
	for _, method := range methods {
		if method == http.MethodDelete || method == http.MethodPost || method == http.MethodPut {
			t.Fatalf("read-only client issued %s", method)
		}
	}
}

func TestEmptyQueueReturnsNoMessages(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		_, _ = fmt.Fprint(w, `<Error><Code>MessageNotExist</Code><Message>no message</Message></Error>`)
	}))
	defer server.Close()
	client := &Client{Endpoint: server.URL, AccessKeyID: "ak", AccessKeySecret: "sk"}
	messages, err := client.ReceiveMessages(context.Background(), "q", 16)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(messages) != 0 {
		t.Fatalf("unexpected messages: %#v", messages)
	}
}
