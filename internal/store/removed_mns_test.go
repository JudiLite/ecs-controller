package store

import "testing"

func TestOpenRemovesLegacyMNSState(t *testing.T) {
	dir := t.TempDir()
	s, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.SetSetting("mns_sync_interval", "1800"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.DB.Exec(`INSERT INTO runtime_status(component_key,label,status) VALUES('mns_forward','MNS 消息转发','ok')`); err != nil {
		t.Fatal(err)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}

	s, err = Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if got := s.GetSetting("mns_sync_interval", ""); got != "" {
		t.Fatalf("legacy mns_sync_interval was not removed: %q", got)
	}
	statuses, err := s.RuntimeStatuses()
	if err != nil {
		t.Fatal(err)
	}
	for _, item := range statuses {
		if item.Key == "mns_forward" {
			t.Fatalf("legacy MNS runtime status was not removed: %+v", item)
		}
	}
}
