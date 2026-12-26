package worker

import (
	"context"
	"crypto/sha1"
	"encoding/hex"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/JudiLite/ecs-controller/internal/app"
	"github.com/JudiLite/ecs-controller/internal/cloud"
	"github.com/JudiLite/ecs-controller/internal/mns"
	"github.com/JudiLite/ecs-controller/internal/notify"
)

// MNSClient is the read-only MNS surface used by the monitor. It deliberately
// has no delete, send, or visibility-change method.
type MNSClient interface {
	ListQueues(ctx context.Context) ([]mns.Queue, error)
	ReceiveMessages(ctx context.Context, queueName string, max int) ([]mns.Message, error)
}

type mnsSource struct {
	Group     app.AccountGroup
	Label     string
	Client    MNSClient
	ClientKey string
	Queues    []mns.Queue
}

type mnsLogThrottle struct {
	last map[string]time.Time
}

func (t *mnsLogThrottle) allow(key string, interval time.Duration) bool {
	if t.last == nil {
		t.last = map[string]time.Time{}
	}
	now := time.Now()
	if previous, ok := t.last[key]; ok && now.Sub(previous) < interval {
		return false
	}
	t.last[key] = now
	return true
}

func (w *Worker) mnsClientForGroup(ctx context.Context, group app.AccountGroup) (MNSClient, error) {
	if w.MNSClientFactory != nil {
		return w.MNSClientFactory(group)
	}
	accountID, err := cloud.GetCallerIdentity(ctx, group.AccessKeyID, group.AccessKeySecret)
	if err != nil {
		return nil, err
	}
	return mns.NewClient(accountID, group.RegionID, group.AccessKeyID, group.AccessKeySecret), nil
}

func mnsGroupLabel(group app.AccountGroup) string {
	for _, value := range []string{group.Remark, group.GroupKey, group.AccessKeyID} {
		if value = strings.TrimSpace(value); value != "" {
			return value
		}
	}
	return "未命名账号组"
}

// MNSMonitor continuously discovers MNS queues with each account group's
// existing AK/SK and forwards new messages through the already configured
// notification channels. The only MNS setting is the polling interval; queue
// names, endpoints, and credentials still come from the account groups. The
// worker never deletes a queue message.
func (w *Worker) MNSMonitor(ctx context.Context) {
	if w == nil || w.Store == nil {
		return
	}
	const discoveryInterval = 5 * time.Minute
	const settingsCheckInterval = time.Second
	throttle := &mnsLogThrottle{}
	var sources []mnsSource
	var nextDiscovery time.Time
	var nextPoll time.Time
	interval := w.mnsSyncInterval()
	w.setRuntimeWaiting(runtimeMNS, "等待检查 MNS 只读权限和通知通道", time.Now())

	ticker := time.NewTicker(settingsCheckInterval)
	defer ticker.Stop()
	for {
		now := time.Now()
		if latest := w.mnsSyncInterval(); latest != interval {
			interval = latest
			nextPoll = now.Add(interval)
		}
		if nextPoll.IsZero() || !now.Before(nextPoll) {
			cfg := notify.ConfigFromSettings(w.Store.Settings(), w.Store.OpenSecret)
			if !hasConfiguredNotificationChannel(cfg) {
				w.setRuntimeDisabled(runtimeMNS, "未启用通知通道，暂不读取 MNS 消息")
			} else {
				if nextDiscovery.IsZero() || !now.Before(nextDiscovery) {
					sources = w.discoverMNSSources(ctx, throttle)
					nextDiscovery = now.Add(discoveryInterval)
					_ = w.Store.PruneMNSSeenMessages(now.AddDate(0, 0, -14))
				}
				if len(sources) == 0 {
					w.setRuntimeDisabled(runtimeMNS, "当前账号组 AK 无 MNS 只读权限，或对应地域未发现队列")
				} else {
					queueCount := 0
					for _, source := range sources {
						queueCount += len(source.Queues)
					}
					started := w.beginRuntime(runtimeMNS, fmt.Sprintf("正在巡检 %d 个 MNS 队列", queueCount), now.Add(interval))
					forwarded, err := w.pollMNSSources(ctx, sources, throttle)
					detail := fmt.Sprintf("本轮转发 %d 条新消息，未删除任何队列消息", forwarded)
					w.finishRuntime(runtimeMNS, started, detail, now.Add(interval), err)
				}
			}
			nextPoll = now.Add(interval)
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

func (w *Worker) mnsSyncInterval() time.Duration {
	seconds, _ := strconv.ParseInt(w.Store.GetSetting("mns_sync_interval", "600"), 10, 64)
	if seconds < 600 || seconds > 21600 {
		seconds = 600
	}
	return time.Duration(seconds) * time.Second
}

func (w *Worker) discoverMNSSources(ctx context.Context, throttle *mnsLogThrottle) []mnsSource {
	groups, err := w.Store.LoadGroups()
	if err != nil {
		if throttle.allow("groups", time.Hour) {
			w.Store.AddLog("warning", "读取账号组以发现 MNS 队列失败: "+err.Error())
		}
		return nil
	}
	seenClients := map[string]bool{}
	var sources []mnsSource
	for _, group := range groups {
		if ctx.Err() != nil {
			return sources
		}
		if strings.TrimSpace(group.AccessKeyID) == "" || strings.TrimSpace(group.AccessKeySecret) == "" || strings.TrimSpace(group.RegionID) == "" {
			continue
		}
		client, err := w.mnsClientForGroup(ctx, group)
		if err != nil {
			key := "client:" + group.AccessKeyID + ":" + group.RegionID
			if throttle.allow(key, 6*time.Hour) {
				w.Store.AddLog("warning", fmt.Sprintf("MNS 只读客户端初始化失败（%s/%s）: %v", mnsGroupLabel(group), group.RegionID, err))
			}
			continue
		}
		clientKey := mnsClientKey(client, group)
		if seenClients[clientKey] {
			continue
		}
		seenClients[clientKey] = true
		queues, err := client.ListQueues(ctx)
		if err != nil {
			if mns.IsPermissionError(err) {
				if throttle.allow("permission:"+clientKey, 12*time.Hour) {
					w.Store.AddLog("info", fmt.Sprintf("账号组 %s 没有可用的 MNS 只读权限或未开通 MNS，已跳过自动发现", mnsGroupLabel(group)))
				}
			} else if throttle.allow("list:"+clientKey, time.Hour) {
				w.Store.AddLog("warning", fmt.Sprintf("MNS 队列发现失败（%s/%s）: %v", mnsGroupLabel(group), group.RegionID, err))
			}
			continue
		}
		if len(queues) == 0 {
			continue
		}
		sources = append(sources, mnsSource{
			Group:     group,
			Label:     mnsGroupLabel(group),
			Client:    client,
			ClientKey: clientKey,
			Queues:    queues,
		})
	}
	return sources
}

func mnsClientKey(client MNSClient, group app.AccountGroup) string {
	if concrete, ok := client.(*mns.Client); ok {
		if strings.TrimSpace(concrete.Endpoint) != "" {
			return concrete.Endpoint
		}
	}
	return strings.TrimSpace(group.AccessKeyID) + "|" + strings.TrimSpace(group.RegionID)
}

func (w *Worker) pollMNSSources(ctx context.Context, sources []mnsSource, throttle *mnsLogThrottle) (int, error) {
	forwarded := 0
	var errs []string
	if throttle == nil {
		throttle = &mnsLogThrottle{}
	}
	for _, source := range sources {
		for _, queue := range source.Queues {
			if ctx.Err() != nil {
				break
			}
			messages, err := source.Client.ReceiveMessages(ctx, queue.Name, 16)
			if err != nil {
				if !mns.IsMessageNotExist(err) {
					errs = append(errs, fmt.Sprintf("%s/%s: %v", source.Label, queue.Name, err))
					throttleKey := "receive:" + source.ClientKey + ":" + queue.Name
					if throttle.allow(throttleKey, time.Hour) {
						w.Store.AddLog("warning", fmt.Sprintf("MNS 队列读取失败（%s/%s）: %v", source.Label, queue.Name, err))
					}
				}
				continue
			}
			for _, message := range messages {
				ok, forwardErr := w.forwardMNSMessage(ctx, source, queue.Name, message)
				if forwardErr != nil {
					errs = append(errs, fmt.Sprintf("%s/%s: %v", source.Label, queue.Name, forwardErr))
					throttleKey := "forward:" + queue.Name + ":" + mnsMessageID(message)
					if throttle.allow(throttleKey, time.Hour) {
						w.Store.AddLog("warning", fmt.Sprintf("MNS 消息转发失败（%s/%s）: %v", source.Label, queue.Name, forwardErr))
					}
				}
				if ok {
					forwarded++
				}
			}
		}
	}
	if len(errs) > 0 {
		return forwarded, errors.New(strings.Join(errs, " | "))
	}
	return forwarded, nil
}

func (w *Worker) forwardMNSMessage(ctx context.Context, source mnsSource, queueName string, message mns.Message) (bool, error) {
	messageID := strings.TrimSpace(message.MessageID)
	body := strings.TrimSpace(message.MessageBody)
	if messageID == "" {
		sum := sha1.Sum([]byte(fmt.Sprintf("%s|%d|%s", queueName, message.EnqueueTime, body)))
		messageID = "derived-" + hex.EncodeToString(sum[:])
	}
	queueKey := source.ClientKey + "|" + queueName
	seen, err := w.Store.MNSMessageSeen(queueKey, messageID)
	if err != nil {
		return false, err
	}
	if seen {
		return false, nil
	}
	cfg := notify.ConfigFromSettings(w.Store.Settings(), w.Store.OpenSecret)
	if !hasConfiguredNotificationChannel(cfg) {
		return false, nil
	}
	if body == "" {
		body = "（空消息）"
	}
	event := mnsNotificationEvent(source, queueName, messageID, message.EnqueueTime, body)
	if err := w.dispatchEvent(ctx, event); err != nil {
		// A partial success already reached at least one channel. Mark it so
		// Telegram/email does not receive the same MNS message every ten
		// seconds; the warning is still recorded by dispatchEvent.
		if !strings.HasPrefix(err.Error(), "部分通知成功") {
			return false, err
		}
	}
	if err := w.Store.MarkMNSMessageSeen(queueKey, messageID, time.Now()); err != nil {
		return false, err
	}
	return true, nil
}

func mnsNotificationEvent(source mnsSource, queueName, messageID string, enqueueTime int64, body string) notify.Event {
	preview := mnsTruncate(body, 3000)
	enqueueText := "-"
	if enqueueTime > 0 {
		enqueueText = time.UnixMilli(enqueueTime).Format("2006-01-02 15:04:05")
	}
	summary := fmt.Sprintf("%s / %s: %s", source.Label, queueName, mnsTruncate(body, 160))
	text := fmt.Sprintf("【ECS 控制台】MNS 队列消息\n账号组: %s\n地域: %s\n队列: %s\n消息 ID: %s\n入队时间: %s\n消息内容:\n%s",
		source.Label, source.Group.RegionID, queueName, messageID, enqueueText, preview)
	return notify.Event{
		Title:     "MNS 队列消息",
		Summary:   summary,
		AccountID: source.Label,
		Text:      text,
		Fields: map[string]string{
			"queue":        queueName,
			"message_id":   messageID,
			"region":       source.Group.RegionID,
			"group":        source.Label,
			"message":      preview,
			"enqueue_time": enqueueText,
		},
	}
}

func mnsTruncate(value string, limit int) string {
	runes := []rune(value)
	if limit <= 0 || len(runes) <= limit {
		return value
	}
	return string(runes[:limit]) + "…（已截断）"
}

func mnsMessageID(message mns.Message) string {
	if id := strings.TrimSpace(message.MessageID); id != "" {
		return id
	}
	sum := sha1.Sum([]byte(fmt.Sprintf("%d|%s", message.EnqueueTime, message.MessageBody)))
	return hex.EncodeToString(sum[:])
}
