package store

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/linuxsuren/open-pxe/internal/model"
)

func newTestStore(t *testing.T) *Store {
	t.Helper()
	st, err := Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	return st
}

func TestSettingsDefaultsAndSave(t *testing.T) {
	st := newTestStore(t)
	settings, err := st.Settings()
	if err != nil {
		t.Fatal(err)
	}
	if settings.ID != 1 || settings.DHCPMode != model.DHCPModeProxy || settings.MenuTimeoutSec != 15 {
		t.Fatalf("unexpected defaults: %+v", settings)
	}
	settings.Enabled = true
	settings.Interface = "eth0"
	settings.ServerIP = "192.168.1.1"
	settings.RangeStart = "192.168.1.100"
	settings.RangeEnd = "192.168.1.200"
	settings.DHCPMode = model.DHCPModeServer
	if err := st.SaveSettings(settings); err != nil {
		t.Fatal(err)
	}
	got, err := st.Settings()
	if err != nil {
		t.Fatal(err)
	}
	if !got.Enabled || got.Interface != "eth0" || got.RangeEnd != "192.168.1.200" {
		t.Fatalf("settings were not persisted: %+v", got)
	}
}

func TestImageEntryHostAndLease(t *testing.T) {
	st := newTestStore(t)
	img, err := st.CreateImage(model.Image{
		Name: "ubuntu.iso", ISOName: "ubuntu.iso", ISOPath: "/tmp/ubuntu.iso",
		Status: model.ImageStatusReady, Distro: "ubuntu", Arch: "arm64",
	})
	if err != nil {
		t.Fatal(err)
	}
	if img.ID == 0 {
		t.Fatal("expected image ID")
	}
	entry, err := st.CreateEntry(model.Entry{
		Name: "Ubuntu", ImageID: &img.ID, Kind: model.EntryKindImage, Arch: model.ArchARM64,
		Enabled: true, IsDefault: true, Autoinstall: true, AutoinstallToken: "token",
		AutoinstallPasswordHash: "$6$hash", AutoinstallUsername: "ubuntu", AutoinstallHostname: "node",
	})
	if err != nil {
		t.Fatal(err)
	}
	gotEntry, err := st.GetEntry(entry.ID)
	if err != nil {
		t.Fatal(err)
	}
	if gotEntry.ImageName != "ubuntu.iso" {
		t.Fatalf("expected joined image name, got %q", gotEntry.ImageName)
	}
	host, err := st.CreateHost(model.Host{
		Name: "node-01", MAC: "52:54:00:00:00:01", EntryID: &entry.ID, Enabled: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	gotHost, err := st.HostByMAC("52:54:00:00:00:01")
	if err != nil || gotHost.EntryName != "Ubuntu" || gotHost.ID != host.ID {
		t.Fatalf("unexpected host: %+v err=%v", gotHost, err)
	}
	expires := time.Now().Add(time.Hour)
	if err := st.UpsertLease(model.Lease{MAC: gotHost.MAC, IP: "192.168.1.100", ExpiresAt: expires}); err != nil {
		t.Fatal(err)
	}
	if n, err := st.CountLeases(); err != nil || n != 1 {
		t.Fatalf("expected one lease, got %d err=%v", n, err)
	}
	lease, err := st.LeaseByIP("192.168.1.100")
	if err != nil || lease.MAC != gotHost.MAC {
		t.Fatalf("unexpected lease: %+v err=%v", lease, err)
	}
	n, err := st.CountEntriesByImage(img.ID)
	if err != nil || n != 1 {
		t.Fatalf("expected one entry for image, got %d err=%v", n, err)
	}
}

func TestPruneEvents(t *testing.T) {
	st := newTestStore(t)
	for i := 0; i < 5; i++ {
		if err := st.AddEvent(model.Event{Event: "menu", IP: "192.168.1.2"}); err != nil {
			t.Fatal(err)
		}
	}
	if err := st.PruneEvents(2); err != nil {
		t.Fatal(err)
	}
	events, err := st.ListEvents(10)
	if err != nil {
		t.Fatal(err)
	}
	if len(events) != 2 {
		t.Fatalf("expected 2 events, got %d", len(events))
	}
}
