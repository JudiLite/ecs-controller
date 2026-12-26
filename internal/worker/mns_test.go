package worker

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/JudiLite/ecs-controller/internal/app"
	"github.com/JudiLite/ecs-controller/internal/mns"
	"github.com/JudiLite/ecs-controller/internal/notify"
	"github.com/JudiLite/ecs-controller/internal/store"
)

type fakeMNSClient struct {
	queues   []mns.Queue
	messages []mns.Message
	listErr  error
	recvErr  error
	calls    int
}

func (f *fakeMNSClient) ListQueues(ctx context.Context) ([]mns.Queue, error) {
	return f.queues, f.listErr
}

func (f *fakeMNSClient) ReceiveMessages(ctx context.Context, queueName string, max int) ([]mns.Message, error) {
	f.calls++
	return f.messages, f.recvErr
}

func TestMNSForwardDeduplicatesAndUsesConfiguredChannels(t *testing.T) {
	st, err := store.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	var mu sync.Mutex
	messages := []map[string]string{}
	webhook := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var payload map[string]string
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			t.Errorf("decode webhook: %v", err)
		}
		mu.Lock()
		messages = append(messages, payload)
		mu.Unlock()
		w.WriteHeader(http.StatusNoContent)
	}))
	defer webhook.Close()

	for key, value := range map[string]string{
		"notify_email_enabled":   "0",
		"notify_wh_enabled":      "1",
		"notify_wh_url":          webhook.URL,
		"notify_wh_method":       http.MethodPost,
		"notify_wh_request_type": "JSON",
	} {
		if err := st.SetSetting(key, value); err != nil {
			t.Fatal(err)
		}
	}

	w := &Worker{Store: st}
	source := mnsSource{
		Group:     app.AccountGroup{RegionID: "cn-hongkong", Remark: "香港账号"},
		Label:     "香港账号",
		ClientKey: "https://123.mns.cn-hongkong.aliyuncs.com",
	}
	message := mns.Message{MessageID: "msg-1", MessageBody: "hello from MNS", EnqueueTime: time.Now().UnixMilli()}
	first, err := w.forwardMNSMessage(context.Background(), source, "alert-queue", message)
	if err != nil || !first {
		t.Fatalf("first forward: ok=%v err=%v", first, err)
	}
	second, err := w.forwardMNSMessage(context.Background(), source, "alert-queue", message)
	if err != nil || second {
		t.Fatalf("second forward should be deduplicated: ok=%v err=%v", second, err)
	}
	mu.Lock()
	count := len(messages)
	if count != 1 {
		t.Fatalf("expected one webhook delivery, got %d", count)
	}
	payload := messages[0]
	mu.Unlock()
	if !strings.Contains(payload["text"], "hello from MNS") || !strings.Contains(payload["text"], "msg-1") || !strings.Contains(payload["text"], "alert-queue") {
		t.Fatalf("unexpected webhook text: %#v", payload)
	}

	if err := st.SetSetting("notify_wh_enabled", "0"); err != nil {
		t.Fatal(err)
	}
	message.MessageID = "msg-2"
	forwarded, err := w.forwardMNSMessage(context.Background(), source, "alert-queue", message)
	if err != nil || forwarded {
		t.Fatalf("delivery without a channel should not forward: ok=%v err=%v", forwarded, err)
	}
	seen, err := st.MNSMessageSeen(source.ClientKey+"|alert-queue", "msg-2")
	if err != nil || seen {
		t.Fatalf("message without a configured channel must not be marked seen: seen=%v err=%v", seen, err)
	}
}

func TestMNSDiscoveryUsesAccountGroupsWithoutExtraConfig(t *testing.T) {
	st, err := store.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	if err := st.SaveGroups([]app.AccountGroup{{
		GroupKey: "g1", AccessKeyID: "ak-1", AccessKeySecret: "secret-1",
		RegionID: "cn-hongkong", Remark: "主账号", MaxTraffic: 200,
	}}); err != nil {
		t.Fatal(err)
	}
	fake := &fakeMNSClient{queues: []mns.Queue{{Name: "alerts"}, {Name: "ops"}}}
	w := &Worker{Store: st, MNSClientFactory: func(app.AccountGroup) (MNSClient, error) { return fake, nil }}
	sources := w.discoverMNSSources(context.Background(), &mnsLogThrottle{})
	if len(sources) != 1 {
		t.Fatalf("expected one discovered source, got %#v", sources)
	}
	if len(sources[0].Queues) != 2 || sources[0].Queues[0].Name != "alerts" {
		t.Fatalf("unexpected queues: %#v", sources[0].Queues)
	}
	if sources[0].Label != "主账号" {
		t.Fatalf("unexpected label %q", sources[0].Label)
	}
}

func TestMNSSyncIntervalUsesSettingAndClampsInvalidValues(t *testing.T) {
	st, err := store.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	w := &Worker{Store: st}
	if got := w.mnsSyncInterval(); got != 10*time.Minute {
		t.Fatalf("default interval = %v", got)
	}
	for input, want := range map[string]time.Duration{
		"10":    10 * time.Minute,
		"600":   10 * time.Minute,
		"1800":  30 * time.Minute,
		"3600":  time.Hour,
		"21600": 6 * time.Hour,
		"599":   10 * time.Minute,
		"21601": 10 * time.Minute,
	} {
		if err := st.SetSetting("mns_sync_interval", input); err != nil {
			t.Fatal(err)
		}
		if got := w.mnsSyncInterval(); got != want {
			t.Errorf("setting %q interval = %v, want %v", input, got, want)
		}
	}
}

func TestMNSNotificationEventContainsOriginalMessage(t *testing.T) {
	source := mnsSource{Group: app.AccountGroup{RegionID: "cn-hongkong"}, Label: "香港账号"}
	event := mnsNotificationEvent(source, "q1", "m1", time.Now().UnixMilli(), strings.Repeat("长", 4000))
	if event.Title != "MNS 队列消息" || event.Fields["message_id"] != "m1" || event.Fields["queue"] != "q1" {
		t.Fatalf("unexpected event: %#v", event)
	}
	if !strings.Contains(event.Fields["message"], "已截断") || len([]rune(event.Text)) > 3200 {
		t.Fatalf("message should be truncated for channel limits: %#v", event.Text)
	}
	_ = notify.Event{}
}
