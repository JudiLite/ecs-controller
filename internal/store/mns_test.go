package store

import (
	"testing"
	"time"
)

func TestMNSMessageDedupePersists(t *testing.T) {
	s, err := Open(t.TempDir())
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer s.Close()
	seen, err := s.MNSMessageSeen("endpoint|queue", "msg-1")
	if err != nil {
		t.Fatalf("MNSMessageSeen: %v", err)
	}
	if seen {
		t.Fatal("fresh message reported as seen")
	}
	if err := s.MarkMNSMessageSeen("endpoint|queue", "msg-1", time.Now()); err != nil {
		t.Fatalf("MarkMNSMessageSeen: %v", err)
	}
	seen, err = s.MNSMessageSeen("endpoint|queue", "msg-1")
	if err != nil || !seen {
		t.Fatalf("seen=%v err=%v", seen, err)
	}
	if err := s.PruneMNSSeenMessages(time.Now().AddDate(0, 0, 1)); err != nil {
		t.Fatalf("PruneMNSSeenMessages: %v", err)
	}
	seen, err = s.MNSMessageSeen("endpoint|queue", "msg-1")
	if err != nil || seen {
		t.Fatalf("pruned seen=%v err=%v", seen, err)
	}
}
