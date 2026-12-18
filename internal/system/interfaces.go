package system

import (
	"fmt"
	"net"
	"os"
	"path/filepath"
	"sort"
)

type Interface struct {
	Name     string   `json:"name"`
	MAC      string   `json:"mac"`
	MTU      int      `json:"mtu"`
	Up       bool     `json:"up"`
	Loopback bool     `json:"loopback"`
	Wireless bool     `json:"wireless"`
	IPv4     []string `json:"ipv4"`
}

func ListInterfaces() ([]Interface, error) {
	ifaces, err := net.Interfaces()
	if err != nil {
		return nil, err
	}
	out := make([]Interface, 0, len(ifaces))
	for _, iface := range ifaces {
		if iface.Flags&net.FlagLoopback != 0 {
			continue
		}
		item := Interface{
			Name: iface.Name,
			MAC:  iface.HardwareAddr.String(),
			MTU:  iface.MTU,
			Up:   iface.Flags&net.FlagUp != 0,
		}
		addrs, err := iface.Addrs()
		if err != nil {
			continue
		}
		for _, addr := range addrs {
			ipnet, ok := addr.(*net.IPNet)
			if !ok || ipnet.IP.To4() == nil {
				continue
			}
			item.IPv4 = append(item.IPv4, ipnet.String())
		}
		if len(item.IPv4) == 0 {
			continue
		}
		item.Wireless = isWireless(iface.Name)
		out = append(out, item)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out, nil
}

func isWireless(name string) bool {
	if _, err := os.Stat(filepath.Join("/sys/class/net", name, "wireless")); err == nil {
		return true
	}
	if _, err := os.Stat(filepath.Join("/sys/class/net", name, "phy80211")); err == nil {
		return true
	}
	return false
}

func FindInterface(name string) (Interface, error) {
	list, err := ListInterfaces()
	if err != nil {
		return Interface{}, err
	}
	for _, iface := range list {
		if iface.Name == name {
			return iface, nil
		}
	}
	return Interface{}, fmt.Errorf("网卡 %s 不存在或没有 IPv4 地址", name)
}

func InterfaceHasIP(name, ip string) bool {
	iface, err := FindInterface(name)
	if err != nil {
		return false
	}
	parsed := net.ParseIP(ip).To4()
	if parsed == nil {
		return false
	}
	for _, cidr := range iface.IPv4 {
		_, network, err := net.ParseCIDR(cidr)
		if err != nil {
			continue
		}
		if network.Contains(parsed) {
			return true
		}
	}
	return false
}
