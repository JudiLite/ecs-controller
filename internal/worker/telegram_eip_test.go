package worker

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/JudiLite/ecs-controller/internal/app"
	"github.com/JudiLite/ecs-controller/internal/cloud"
	"github.com/JudiLite/ecs-controller/internal/store"
)

type telegramEIPCloud struct {
	fakeCloud
	profile         *app.EIPProfile
	inspectErr      error
	allocateErr     error
	addPackageErr   error
	allocOpts       cloud.EIPAllocateOptions
	addPackageID    string
	addAllocationID string
	addCalls        int
	releasedIDs     []string
}

func (f *telegramEIPCloud) InspectEIPProfile(context.Context, string, string) (*app.EIPProfile, error) {
	return f.profile, f.inspectErr
}

func (f *telegramEIPCloud) AllocateEIPWithProfile(_ context.Context, opts cloud.EIPAllocateOptions) (string, string, error) {
	f.allocOpts = opts
	if f.allocateErr != nil {
		return "", "", f.allocateErr
	}
	return "eip-new", "203.0.113.11", nil
}

func (f *telegramEIPCloud) AddCommonBandwidthPackageIP(_ context.Context, _ string, packageID, allocationID string) error {
	f.addCalls++
	f.addPackageID = packageID
	f.addAllocationID = allocationID
	return f.addPackageErr
}

func (f *telegramEIPCloud) RemoveCommonBandwidthPackageIP(context.Context, string, string, string) error {
	return nil
}

func (f *telegramEIPCloud) DescribeCommonBandwidthPackages(context.Context, string) ([]map[string]any, error) {
	return nil, nil
}

func (f *telegramEIPCloud) AddEIPToCommonBandwidthPackage(context.Context, string, string, string) error {
	return nil
}

func (f *telegramEIPCloud) RemoveEIPFromCommonBandwidthPackage(context.Context, string, string, string) error {
	return nil
}

func (f *telegramEIPCloud) ReleaseEIP(ctx context.Context, region, allocationID string) error {
	f.releasedIDs = append(f.releasedIDs, allocationID)
	return f.fakeCloud.ReleaseEIP(ctx, region, allocationID)
}

func newTelegramEIPTestWorker(t *testing.T, fake *telegramEIPCloud) (*Worker, *store.Store, int64) {
	t.Helper()
	st, err := store.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	account := app.Account{
		ID:                7,
		AccessKeyID:       "ak",
		AccessKeySecret:   "sk",
		RegionID:          "cn-hongkong",
		GroupKey:          "g",
		InstanceID:        "i-test",
		InstanceStatus:    "Running",
		PublicIP:          "203.0.113.10",
		EIPAddress:        "203.0.113.10",
		EIPAllocationID:   "eip-old",
		PublicIPMode:      "eip",
		EIPManaged:        true,
		InternetBandwidth: 10,
		MaxTraffic:        200,
	}
	if err := st.UpsertAccount(account); err != nil {
		t.Fatal(err)
	}
	w := &Worker{Store: st, CloudFactory: func(app.AccountGroup) cloud.Client { return fake }}
	return w, st, account.ID
}

func TestTelegramReplaceInheritsSharedPackageAndReleasesOldIP(t *testing.T) {
	fake := &telegramEIPCloud{profile: &app.EIPProfile{
		AllocationID:       "eip-old",
		IPAddress:          "203.0.113.10",
		RegionID:           "cn-hongkong",
		ISP:                "BGP",
		Netmode:            "public",
		InternetChargeType: "PayByTraffic",
		InstanceChargeType: "PostPaid",
		Bandwidth:          999,
		ResourceGroupID:    "rg-test",
		Name:               "old-eip",
		BandwidthPackageID: "cbwp-auto",
	}}
	w, st, id := newTelegramEIPTestWorker(t, fake)

	message, err := w.replaceTelegramIP(context.Background(), id)
	if err != nil {
		t.Fatalf("replaceTelegramIP: %v", err)
	}
	if fake.allocOpts.Bandwidth != "5" {
		t.Fatalf("shared package baseline should be 5 Mbps, got %q", fake.allocOpts.Bandwidth)
	}
	if fake.allocOpts.ISP != "BGP" || fake.allocOpts.Netmode != "public" ||
		fake.allocOpts.InternetChargeType != "PayByTraffic" ||
		fake.allocOpts.InstanceChargeType != "PostPaid" ||
		fake.allocOpts.ResourceGroupID != "rg-test" || fake.allocOpts.Name != "old-eip" {
		t.Fatalf("old EIP profile was not inherited: %+v", fake.allocOpts)
	}
	if fake.addCalls != 1 || fake.addPackageID != "cbwp-auto" || fake.addAllocationID != "eip-new" {
		t.Fatalf("new EIP was not added to the inherited package: calls=%d package=%q allocation=%q", fake.addCalls, fake.addPackageID, fake.addAllocationID)
	}
	if len(fake.releasedIDs) != 1 || fake.releasedIDs[0] != "eip-old" {
		t.Fatalf("old EIP should be released by default, released=%v", fake.releasedIDs)
	}
	updated, err := st.Account(id, false)
	if err != nil {
		t.Fatal(err)
	}
	if updated.EIPAllocationID != "eip-new" || updated.PublicIP != "203.0.113.11" {
		t.Fatalf("account network was not updated: %+v", updated)
	}
	if !strings.Contains(message, "已自动继承 cbwp-auto") || !strings.Contains(message, "旧 EIP：已释放") {
		t.Fatalf("unexpected Telegram result: %s", message)
	}
}

func TestTelegramReplaceKeepsOldIPWhenPackageJoinFails(t *testing.T) {
	fake := &telegramEIPCloud{
		profile: &app.EIPProfile{
			AllocationID:       "eip-old",
			Bandwidth:          50,
			BandwidthPackageID: "cbwp-auto",
		},
		addPackageErr: errors.New("join denied"),
	}
	w, st, id := newTelegramEIPTestWorker(t, fake)

	_, err := w.replaceTelegramIP(context.Background(), id)
	if err == nil || !strings.Contains(err.Error(), "旧 IP 保持不变") {
		t.Fatalf("expected package join failure, got %v", err)
	}
	if len(fake.releasedIDs) != 1 || fake.releasedIDs[0] != "eip-new" {
		t.Fatalf("new EIP should be cleaned while old EIP stays allocated, released=%v", fake.releasedIDs)
	}
	updated, loadErr := st.Account(id, false)
	if loadErr != nil {
		t.Fatal(loadErr)
	}
	if updated.EIPAllocationID != "eip-old" || updated.PublicIP != "203.0.113.10" {
		t.Fatalf("old EIP must remain in local state: %+v", updated)
	}
}

func TestTelegramReplaceConfirmShowsInheritedPackageWithoutManualPicker(t *testing.T) {
	fake := &telegramEIPCloud{profile: &app.EIPProfile{
		AllocationID:       "eip-old",
		ISP:                "BGP",
		InternetChargeType: "PayByTraffic",
		Bandwidth:          20,
		BandwidthPackageID: "cbwp-auto",
	}}
	w, _, id := newTelegramEIPTestWorker(t, fake)
	body, keyboard, err := w.telegramReplaceConfirm(context.Background(), "user-1", "chat-1", id, 1)
	if err != nil {
		t.Fatalf("telegramReplaceConfirm: %v", err)
	}
	if !strings.Contains(body, "自动继承 cbwp-auto") || !strings.Contains(body, "默认释放旧 EIP") {
		t.Fatalf("confirmation should explain automatic inheritance and release: %s", body)
	}
	raw, _ := json.Marshal(keyboard)
	if strings.Contains(string(raw), "replace_select") || strings.Contains(string(raw), "不加入共享带宽") {
		t.Fatalf("Telegram should not ask user to pick a shared bandwidth package: %s", raw)
	}
	if !strings.Contains(string(raw), "replace_confirm") {
		t.Fatalf("confirmation button missing: %s", raw)
	}
}
