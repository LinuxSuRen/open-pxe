package pxe

import (
	"fmt"
	"log/slog"
	"net"
	"strings"
	"sync"
	"time"

	"github.com/linuxsuren/open-pxe/internal/model"
	"github.com/linuxsuren/open-pxe/internal/store"
	"github.com/linuxsuren/open-pxe/internal/system"
)

type ServiceStatus struct {
	Running bool   `json:"running"`
	Address string `json:"address"`
	Error   string `json:"error"`
}

type Status struct {
	DHCP ServiceStatus `json:"dhcp"`
	TFTP ServiceStatus `json:"tftp"`
}

type Manager struct {
	store    *store.Store
	logger   *slog.Logger
	httpPort int
	mu       sync.Mutex
	dhcp     *DHCPServer
	tftp     *TFTPServer
	status   Status
}

func NewManager(st *store.Store, logger *slog.Logger, httpPort int) *Manager {
	return &Manager{store: st, logger: logger, httpPort: httpPort}
}

func (m *Manager) SetHTTPPort(port int) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.httpPort = port
}

func (m *Manager) Apply(settings model.Settings) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.stopLocked()
	m.status = Status{}
	if !settings.Enabled {
		return nil
	}
	cfg, err := buildConfig(settings, m.httpPort)
	if err != nil {
		m.status.DHCP = ServiceStatus{Error: err.Error()}
		m.status.TFTP = ServiceStatus{Error: err.Error()}
		return err
	}
	tftp := NewTFTPServer(cfg, m.logger)
	if err := tftp.Start(); err != nil {
		m.status.TFTP = ServiceStatus{Error: err.Error()}
		return err
	}
	dhcp := NewDHCPServer(cfg, m.store, m.logger)
	if err := dhcp.Start(); err != nil {
		tftp.Stop()
		m.status.TFTP = ServiceStatus{Error: "已因 DHCP 启动失败停止"}
		m.status.DHCP = ServiceStatus{Error: err.Error()}
		return err
	}
	m.tftp = tftp
	m.dhcp = dhcp
	m.status = Status{
		DHCP: ServiceStatus{Running: true, Address: "0.0.0.0:67"},
		TFTP: ServiceStatus{Running: true, Address: net.JoinHostPort(cfg.ServerIP.String(), "69")},
	}
	return nil
}

func (m *Manager) Stop() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.stopLocked()
	m.status = Status{}
}

func (m *Manager) stopLocked() {
	if m.dhcp != nil {
		m.dhcp.Stop()
		m.dhcp = nil
	}
	if m.tftp != nil {
		m.tftp.Stop()
		m.tftp = nil
	}
}

func (m *Manager) Status() Status {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.status
}

func (m *Manager) HTTPPort() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.httpPort
}

func buildConfig(settings model.Settings, httpPort int) (Config, error) {
	mode := settings.DHCPMode
	if mode != model.DHCPModeProxy && mode != model.DHCPModeServer {
		return Config{}, fmt.Errorf("DHCP 模式无效")
	}
	if settings.Interface == "" {
		return Config{}, fmt.Errorf("请选择装机网卡")
	}
	ifaces, err := system.ListInterfaces()
	if err != nil {
		return Config{}, fmt.Errorf("读取网卡信息失败: %w", err)
	}
	var iface *system.Interface
	for i := range ifaces {
		if ifaces[i].Name == settings.Interface {
			iface = &ifaces[i]
			break
		}
	}
	if iface == nil {
		return Config{}, fmt.Errorf("网卡 %s 不存在或没有 IPv4 地址", settings.Interface)
	}
	serverIP := net.ParseIP(strings.TrimSpace(settings.ServerIP)).To4()
	if serverIP == nil {
		return Config{}, fmt.Errorf("服务器 IP 地址无效")
	}
	var mask net.IPMask
	for _, cidr := range iface.IPv4 {
		ip, network, err := net.ParseCIDR(cidr)
		if err != nil {
			continue
		}
		if ip.Equal(serverIP) {
			mask = network.Mask
			break
		}
	}
	if mask == nil {
		return Config{}, fmt.Errorf("服务器 IP %s 不属于网卡 %s", settings.ServerIP, settings.Interface)
	}
	cfg := Config{
		Mode:        mode,
		Interface:   settings.Interface,
		ServerIP:    serverIP,
		Netmask:     mask,
		LeaseTime:   time.Duration(settings.LeaseTimeSec) * time.Second,
		HTTPPort:    httpPort,
		MenuTimeout: time.Duration(settings.MenuTimeoutSec) * time.Second,
	}
	if cfg.LeaseTime <= 0 {
		cfg.LeaseTime = time.Hour
	}
	if settings.Gateway != "" {
		cfg.Gateway = net.ParseIP(settings.Gateway).To4()
		if cfg.Gateway == nil {
			return Config{}, fmt.Errorf("网关地址无效")
		}
	}
	for _, raw := range []string{settings.DNS1, settings.DNS2} {
		if strings.TrimSpace(raw) == "" {
			continue
		}
		ip := net.ParseIP(raw).To4()
		if ip == nil {
			return Config{}, fmt.Errorf("DNS 地址 %s 无效", raw)
		}
		cfg.DNS = append(cfg.DNS, ip)
	}
	if mode == model.DHCPModeServer {
		cfg.RangeStart = net.ParseIP(strings.TrimSpace(settings.RangeStart)).To4()
		cfg.RangeEnd = net.ParseIP(strings.TrimSpace(settings.RangeEnd)).To4()
		if cfg.RangeStart == nil || cfg.RangeEnd == nil {
			return Config{}, fmt.Errorf("独立 DHCP 模式需要有效的地址池")
		}
		network := &net.IPNet{IP: serverIP.Mask(mask), Mask: mask}
		if !network.Contains(cfg.RangeStart) || !network.Contains(cfg.RangeEnd) {
			return Config{}, fmt.Errorf("地址池必须与服务器 IP 在同一网段")
		}
		if ipToUint32(cfg.RangeStart) > ipToUint32(cfg.RangeEnd) {
			return Config{}, fmt.Errorf("地址池起始地址不能大于结束地址")
		}
		if ipToUint32(cfg.RangeStart) <= ipToUint32(serverIP) && ipToUint32(serverIP) <= ipToUint32(cfg.RangeEnd) {
			return Config{}, fmt.Errorf("地址池不能包含服务器自身的 IP")
		}
	}
	return cfg, nil
}

// ValidateSettings performs the checks needed before saving settings.
func ValidateSettings(settings model.Settings) error {
	_, err := buildConfig(settings, 8088)
	return err
}
