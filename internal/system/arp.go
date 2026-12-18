package system

import (
	"net"
	"os"
	"strings"
)

// MACForIP returns the MAC address from the kernel neighbour table. This is a
// best-effort fallback for proxy DHCP mode, where OpenPXE does not own leases.
func MACForIP(ip string) string {
	parsed := net.ParseIP(ip)
	if parsed == nil {
		return ""
	}
	data, err := os.ReadFile("/proc/net/arp")
	if err != nil {
		return ""
	}
	for _, line := range strings.Split(string(data), "\n")[1:] {
		fields := strings.Fields(line)
		if len(fields) < 4 || fields[0] != parsed.String() {
			continue
		}
		mac := strings.ToLower(fields[3])
		if mac == "00:00:00:00:00:00" {
			return ""
		}
		return mac
	}
	return ""
}
