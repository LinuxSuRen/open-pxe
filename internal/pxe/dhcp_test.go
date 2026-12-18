package pxe

import (
	"io"
	"log/slog"
	"net"
	"path/filepath"
	"testing"
	"time"

	"github.com/insomniacslk/dhcp/dhcpv4"
	"github.com/insomniacslk/dhcp/iana"
	"github.com/linuxsuren/open-pxe/internal/model"
	"github.com/linuxsuren/open-pxe/internal/store"
)

func TestArchAndBootFile(t *testing.T) {
	cases := []struct {
		arch iana.Arch
		want string
		file string
	}{
		{iana.EFI_ARM64, model.ArchARM64, bootFileARM64},
		{iana.EFI_X86_64, model.ArchAMD64, bootFileX86_64},
		{iana.INTEL_X86PC, model.ArchAMD64, bootFileBIOS},
	}
	for _, tc := range cases {
		req, err := dhcpv4.NewDiscovery(mustMAC("52:54:00:00:00:01"))
		if err != nil {
			t.Fatal(err)
		}
		req.UpdateOption(dhcpv4.OptClientArch(tc.arch))
		if got := archOf(req); got != tc.want {
			t.Errorf("archOf(%v) = %q, want %q", tc.arch, got, tc.want)
		}
		if got := bootFileForClient(req, tc.want, false, "http://192.168.1.1:8088"); got != tc.file {
			t.Errorf("bootFileForClient(%v) = %q, want %q", tc.arch, got, tc.file)
		}
	}
}

func TestIPXEStageBootFile(t *testing.T) {
	got := bootFileFor(model.ArchARM64, true, "http://192.168.1.1:8088")
	if got != "http://192.168.1.1:8088/boot.ipxe?arch=arm64" {
		t.Fatalf("unexpected iPXE boot file: %s", got)
	}
}

func TestAllocateFromPoolAndReservation(t *testing.T) {
	st, err := store.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	cfg := Config{
		Mode: model.DHCPModeServer, Interface: "test0",
		ServerIP:   mustIP("192.168.150.1"),
		Netmask:    mustMask("192.168.150.1/24"),
		RangeStart: mustIP("192.168.150.100"),
		RangeEnd:   mustIP("192.168.150.102"),
		LeaseTime:  time.Hour,
	}
	srv := NewDHCPServer(cfg, st, testLogger())
	mac1 := "52:54:00:00:00:01"
	req, _ := dhcpv4.NewDiscovery(mustMAC(mac1))
	ip, err := srv.allocate(req, mac1)
	if err != nil {
		t.Fatal(err)
	}
	if ip.String() != "192.168.150.100" {
		t.Fatalf("expected first free address, got %s", ip)
	}
	mac2 := "52:54:00:00:00:02"
	req2, _ := dhcpv4.NewDiscovery(mustMAC(mac2))
	ip2, err := srv.allocate(req2, mac2)
	if err != nil {
		t.Fatal(err)
	}
	if ip2.String() != "192.168.150.101" {
		t.Fatalf("expected second free address, got %s", ip2)
	}
	if _, err := srv.allocate(req, mac1); err != nil {
		t.Fatal(err)
	}
	if lease, err := st.LeaseByMAC(mac1); err != nil || lease.IP != "192.168.150.100" {
		t.Fatalf("unexpected lease: %+v err=%v", lease, err)
	}
}

func mustIP(s string) net.IP {
	ip := net.ParseIP(s).To4()
	if ip == nil {
		panic("bad IP " + s)
	}
	return ip
}

func mustMask(cidr string) net.IPMask {
	_, network, err := net.ParseCIDR(cidr)
	if err != nil {
		panic(err)
	}
	return network.Mask
}

func mustMAC(s string) net.HardwareAddr {
	mac, err := net.ParseMAC(s)
	if err != nil {
		panic(err)
	}
	return mac
}

func testLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}
