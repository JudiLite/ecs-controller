package server

import (
	"github.com/JudiLite/ecs-controller/internal/app"
	"github.com/JudiLite/ecs-controller/internal/store"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestDeleteLastConfiguredAccountRemainsDeleted(t *testing.T) {
	st, err := store.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	st.SaveGroups([]app.AccountGroup{{GroupKey: "g", AccessKeyID: "dummy", AccessKeySecret: "dummy", RegionID: "r"}})
	st.UpsertAccount(app.Account{GroupKey: "g", AccessKeyID: "dummy", AccessKeySecret: "dummy", RegionID: "r", InstanceID: "i", InstanceStatus: "Running"})
	srv := New(st, t.TempDir(), "", "setup-token", nil)
	if err = srv.saveConfig(map[string]any{"Accounts": []any{}}); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 3; i++ {
		groups, e := st.LoadGroups()
		if e != nil || len(groups) != 0 {
			t.Fatal("deleted account reappeared")
		}
	}
	rows, err := st.LoadAccounts(true)
	if err != nil || len(rows) != 0 {
		t.Fatalf("instance remained: %+v %v", rows, err)
	}
}
func TestDeleteAccountGroupReferencedByRotationRemainsBlocked(t *testing.T) {
	st, err := store.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	if err := st.SaveGroups([]app.AccountGroup{{GroupKey: "g", AccessKeyID: "dummy", AccessKeySecret: "dummy", RegionID: "r", MaxTraffic: 200}}); err != nil {
		t.Fatal(err)
	}
	if err := st.UpsertAccount(app.Account{GroupKey: "g", AccessKeyID: "dummy", AccessKeySecret: "dummy", RegionID: "r", InstanceID: "i", InstanceStatus: "Running"}); err != nil {
		t.Fatal(err)
	}
	instances, err := st.LoadAccounts(false)
	if err != nil || len(instances) != 1 {
		t.Fatalf("instance setup failed: %+v %v", instances, err)
	}
	if err := st.SaveRotationGroups([]app.RotationGroup{{
		ID:       "rg",
		Name:     "轮转组",
		Domain:   "svc.example.com",
		Provider: "cloudflare",
		DNS:      app.DNSCredentials{CloudflareToken: "token", TTL: 600},
		Members:  []app.RotationMember{{AccountID: instances[0].ID}},
	}}); err != nil {
		t.Fatal(err)
	}
	srv := New(st, t.TempDir(), "", "setup-token", nil)
	err = srv.saveConfig(map[string]any{"Accounts": []any{}})
	if err == nil || !strings.Contains(err.Error(), "轮转组") {
		t.Fatalf("deleting a rotation member account group should be blocked, got %v", err)
	}
	groups, loadErr := st.LoadGroups()
	if loadErr != nil || len(groups) != 1 {
		t.Fatalf("account group was removed despite rotation membership: %+v %v", groups, loadErr)
	}
	rows, loadErr := st.LoadAccounts(true)
	if loadErr != nil || len(rows) != 1 {
		t.Fatalf("instance was removed despite rotation membership: %+v %v", rows, loadErr)
	}
}

func TestSetupCannotResetAnInitializedPassword(t *testing.T) {
	st, err := store.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	srv := New(st, t.TempDir(), "", "setup-token", nil)
	req := httptest.NewRequest(http.MethodPost, "/?action=setup", strings.NewReader(`{"admin_username":"admin","admin_password":"admin-password","traffic_threshold":95}`))
	req.Header.Set("X-Setup-Token", "setup-token")
	w := httptest.NewRecorder()
	srv.Handler().ServeHTTP(w, req)
	if w.Code != 200 {
		t.Fatalf("initial setup rejected: %s", w.Body.String())
	}
	req = httptest.NewRequest(http.MethodPost, "/?action=setup", strings.NewReader(`{"admin_username":"admin","admin_password":"replacement"}`))
	req.Header.Set("X-Setup-Token", "setup-token")
	w = httptest.NewRecorder()
	srv.Handler().ServeHTTP(w, req)
	if w.Code != 403 || !st.CheckAdminPassword("admin-password") {
		t.Fatal("setup reset an initialized password")
	}
}
