package pxe

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/linuxsuren/open-pxe/internal/model"
	"github.com/linuxsuren/open-pxe/internal/store"
)

func bootTestStore(t *testing.T) *store.Store {
	t.Helper()
	st, err := store.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	return st
}

func TestRenderScriptForUbuntuAutoinstall(t *testing.T) {
	st := bootTestStore(t)
	settings, _ := st.Settings()
	settings.ServerIP = "192.168.150.1"
	settings.MenuTimeoutSec = 20
	if err := st.SaveSettings(settings); err != nil {
		t.Fatal(err)
	}
	img, err := st.CreateImage(model.Image{
		Name: "ubuntu.iso", ISOName: "ubuntu-server-22.04.5-arm64.iso", ISOPath: "/tmp/ubuntu.iso",
		Status: model.ImageStatusReady, Distro: "ubuntu", Version: "22.04.5", Arch: "arm64",
	})
	if err != nil {
		t.Fatal(err)
	}
	entry, err := st.CreateEntry(model.Entry{
		Name: "中文启动项", ImageID: &img.ID, Kind: model.EntryKindImage, Arch: model.ArchARM64,
		Enabled: true, IsDefault: true, Autoinstall: true, AutoinstallToken: "abcdef0123456789",
		AutoinstallPasswordHash: "$6$hash", AutoinstallUsername: "ubuntu", AutoinstallHostname: "openpxe-node",
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := st.CreateHost(model.Host{
		Name: "node-01", MAC: "52:54:00:12:34:56", EntryID: &entry.ID, Enabled: true,
	}); err != nil {
		t.Fatal(err)
	}

	script, err := RenderScript(st, "http://192.168.150.1:8088", "arm64")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"menu OpenPXE boot menu",
		"Ubuntu 22.04.5 autoinstall [arm64]",
		"url=http://192.168.150.1:8088/files/isos/1/ubuntu-server-22.04.5-arm64.iso",
		"autoinstall ds=nocloud-net;s=http://192.168.150.1:8088/api/v1/boot/autoinstall/abcdef0123456789/",
		"iseq ${net0/mac} 52:54:00:12:34:56 && goto host_1 ||",
	} {
		if !strings.Contains(script, want) {
			t.Errorf("script is missing %q:\n%s", want, script)
		}
	}
	if strings.Contains(script, "中文启动项") {
		t.Error("iPXE menu should not contain non-ASCII labels")
	}
}

func TestRenderScriptWaitsWithoutDefault(t *testing.T) {
	st := bootTestStore(t)
	img, _ := st.CreateImage(model.Image{
		Name: "ubuntu.iso", ISOName: "ubuntu.iso", ISOPath: "/tmp/ubuntu.iso",
		Status: model.ImageStatusReady, Distro: "ubuntu", Arch: "arm64",
	})
	if _, err := st.CreateEntry(model.Entry{
		Name: "Ubuntu", ImageID: &img.ID, Kind: model.EntryKindImage, Arch: model.ArchARM64, Enabled: true,
	}); err != nil {
		t.Fatal(err)
	}
	script, err := RenderScript(st, "http://192.168.150.1:8088", "arm64")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(script, "--default") || strings.Contains(script, "--timeout") {
		t.Fatalf("menu without an explicit default should wait for input:\n%s", script)
	}
}

func TestRenderScriptFiltersArchitecture(t *testing.T) {
	st := bootTestStore(t)
	img, _ := st.CreateImage(model.Image{
		Name: "ubuntu.iso", ISOName: "ubuntu.iso", ISOPath: "/tmp/ubuntu.iso",
		Status: model.ImageStatusReady, Distro: "ubuntu", Arch: "arm64",
	})
	if _, err := st.CreateEntry(model.Entry{
		Name: "ARM", ImageID: &img.ID, Kind: model.EntryKindImage, Arch: model.ArchARM64, Enabled: true,
	}); err != nil {
		t.Fatal(err)
	}
	script, err := RenderScript(st, "http://192.168.150.1:8088", "amd64")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(script, "entry_1") {
		t.Fatalf("amd64 script should not include arm64 entry:\n%s", script)
	}
}

func TestRenderAutoinstall(t *testing.T) {
	data, err := RenderAutoinstallUserData(model.Entry{
		Autoinstall: true, AutoinstallToken: "token", AutoinstallUsername: "ubuntu",
		AutoinstallHostname: "node-1", AutoinstallPasswordHash: "$6$hash",
		AutoinstallSSHKey: "ssh-ed25519 AAAA test",
		AutoinstallMirror: "http://mirrors.aliyun.com/ubuntu-ports/",
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"#cloud-config", "hostname: \"node-1\"", "username: \"ubuntu\"", "password: \"$6$hash\"", "ssh-ed25519 AAAA test", "http://mirrors.aliyun.com/ubuntu-ports/"} {
		if !strings.Contains(data, want) {
			t.Errorf("autoinstall data missing %q:\n%s", want, data)
		}
	}
	meta := RenderAutoinstallMetaData(model.Entry{ID: 1, AutoinstallToken: "abcdef0123456789", AutoinstallHostname: "node-1"})
	if !strings.Contains(meta, "instance-id: openpxe-1-abcdef01") {
		t.Errorf("unexpected meta-data: %s", meta)
	}
}
