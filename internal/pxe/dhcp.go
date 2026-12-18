package pxe

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/insomniacslk/dhcp/dhcpv4"
	"github.com/insomniacslk/dhcp/iana"
	"github.com/linuxsuren/open-pxe/internal/model"
	"github.com/linuxsuren/open-pxe/internal/store"
)

type Config struct {
	Mode        string
	Interface   string
	ServerIP    net.IP
	Netmask     net.IPMask
	Gateway     net.IP
	DNS         []net.IP
	RangeStart  net.IP
	RangeEnd    net.IP
	LeaseTime   time.Duration
	HTTPPort    int
	MenuTimeout time.Duration
}

func (c Config) BaseURL() string {
	if c.ServerIP == nil {
		return ""
	}
	return fmt.Sprintf("http://%s:%d", c.ServerIP.String(), c.HTTPPort)
}

type DHCPServer struct {
	cfg    Config
	store  *store.Store
	logger *slog.Logger
	conn   net.PacketConn
	boot   net.PacketConn
	cancel context.CancelFunc
	wg     sync.WaitGroup
	mu     sync.Mutex

	declined map[string]time.Time
}

func NewDHCPServer(cfg Config, st *store.Store, logger *slog.Logger) *DHCPServer {
	return &DHCPServer{cfg: cfg, store: st, logger: logger, declined: map[string]time.Time{}}
}

func listenDHCPPort(iface string, port int) (net.PacketConn, error) {
	lc := net.ListenConfig{Control: func(_, _ string, c syscall.RawConn) error {
		var sockErr error
		if err := c.Control(func(fd uintptr) {
			if err := syscall.SetsockoptInt(int(fd), syscall.SOL_SOCKET, syscall.SO_REUSEADDR, 1); err != nil {
				sockErr = err
				return
			}
			if err := syscall.SetsockoptInt(int(fd), syscall.SOL_SOCKET, syscall.SO_BROADCAST, 1); err != nil {
				sockErr = err
				return
			}
			if err := dhcpv4.BindToInterface(int(fd), iface); err != nil {
				sockErr = err
			}
		}); err != nil {
			return err
		}
		return sockErr
	}}
	return lc.ListenPacket(context.Background(), "udp4", fmt.Sprintf("0.0.0.0:%d", port))
}

func (s *DHCPServer) Start() error {
	conn, err := listenDHCPPort(s.cfg.Interface, 67)
	if err != nil {
		return fmt.Errorf("监听 DHCP 端口失败: %w", err)
	}
	boot, err := listenDHCPPort(s.cfg.Interface, 4011)
	if err != nil {
		_ = conn.Close()
		return fmt.Errorf("监听 PXE Boot Server 端口 4011 失败: %w", err)
	}
	if udp, ok := conn.(*net.UDPConn); ok {
		_ = udp.SetReadBuffer(1 << 20)
		_ = udp.SetWriteBuffer(1 << 20)
	}
	ctx, cancel := context.WithCancel(context.Background())
	s.conn = conn
	s.boot = boot
	s.cancel = cancel
	s.wg.Add(2)
	go s.loop(ctx, conn, s.handle)
	go s.loop(ctx, boot, s.handleBootServer)
	s.logger.Info("DHCP 服务已启动", "mode", s.cfg.Mode, "interface", s.cfg.Interface, "server_ip", s.cfg.ServerIP.String())
	return nil
}

func (s *DHCPServer) loop(ctx context.Context, conn net.PacketConn, handler func([]byte, net.Addr)) {
	defer s.wg.Done()
	buf := make([]byte, 65535)
	for {
		n, src, err := conn.ReadFrom(buf)
		if err != nil {
			select {
			case <-ctx.Done():
				return
			default:
			}
			if errors.Is(err, net.ErrClosed) {
				return
			}
			s.logger.Warn("读取 DHCP 报文失败", "error", err)
			continue
		}
		data := make([]byte, n)
		copy(data, buf[:n])
		handler(data, src)
	}
}

func (s *DHCPServer) Stop() {
	if s.cancel != nil {
		s.cancel()
	}
	if s.conn != nil {
		_ = s.conn.Close()
	}
	if s.boot != nil {
		_ = s.boot.Close()
	}
	s.wg.Wait()
	s.conn = nil
	s.boot = nil
	s.cancel = nil
}

func (s *DHCPServer) handle(data []byte, src net.Addr) {
	req, err := dhcpv4.FromBytes(data)
	if err != nil || req.OpCode != dhcpv4.OpcodeBootRequest {
		return
	}
	mac := strings.ToLower(req.ClientHWAddr.String())
	arch := archOf(req)
	ipxe := isIPXE(req)
	pxe := isPXE(req)
	if !pxe && !ipxe {
		// In proxy mode only answer PXE clients. In DHCP mode every client gets a lease.
		if s.cfg.Mode == model.DHCPModeProxy {
			return
		}
	}
	switch req.MessageType() {
	case dhcpv4.MessageTypeDiscover:
		s.reply(req, dhcpv4.MessageTypeOffer, mac, arch, ipxe, pxe, src)
	case dhcpv4.MessageTypeRequest:
		if s.cfg.Mode == model.DHCPModeProxy {
			// The real DHCP server owns the address lease and sends the ACK.
			// A second ACK with yiaddr=0 confuses UEFI firmware into treating
			// the proxy as the address server.
			return
		}
		if s.cfg.Mode == model.DHCPModeServer {
			if sid := req.ServerIdentifier(); sid != nil && !sid.IsUnspecified() && !sid.Equal(s.cfg.ServerIP) {
				return
			}
		}
		s.reply(req, dhcpv4.MessageTypeAck, mac, arch, ipxe, pxe, src)
	case dhcpv4.MessageTypeRelease:
		if s.cfg.Mode == model.DHCPModeServer {
			if err := s.store.DeleteLease(mac); err != nil {
				s.logger.Warn("释放租约失败", "mac", mac, "error", err)
			}
		}
	case dhcpv4.MessageTypeDecline:
		if ip := req.RequestedIPAddress(); ip != nil {
			s.mu.Lock()
			s.declined[ip.String()] = time.Now().Add(time.Hour)
			s.mu.Unlock()
			_ = s.store.DeleteLease(mac)
			s.logger.Warn("客户端拒绝了地址", "mac", mac, "ip", ip.String())
		}
	}
}

// handleBootServer answers the PXE boot server request sent to UDP 4011. UEFI
// firmware performs this extra exchange after DHCP before it downloads the
// boot file; without it the firmware reports "PXE-E16: No valid offer received".
func (s *DHCPServer) handleBootServer(data []byte, src net.Addr) {
	req, err := dhcpv4.FromBytes(data)
	if err != nil || req.OpCode != dhcpv4.OpcodeBootRequest || !isPXE(req) {
		return
	}
	arch := archOf(req)
	ipxe := isIPXE(req)
	reply, err := dhcpv4.NewReplyFromRequest(req,
		dhcpv4.WithMessageType(dhcpv4.MessageTypeAck),
		dhcpv4.WithServerIP(s.cfg.ServerIP),
		dhcpv4.WithOption(dhcpv4.OptServerIdentifier(s.cfg.ServerIP)),
		dhcpv4.WithOption(dhcpv4.OptClassIdentifier("PXEClient")),
		dhcpv4.WithOption(dhcpv4.OptTFTPServerName(s.cfg.ServerIP.String())),
		dhcpv4.WithOption(dhcpv4.OptBootFileName(bootFileForClient(req, arch, ipxe, s.cfg.BaseURL()))),
	)
	if err != nil {
		s.logger.Warn("构造 PXE Boot Server 响应失败", "error", err)
		return
	}
	reply.OpCode = dhcpv4.OpcodeBootReply
	reply.BootFileName = bootFileForClient(req, arch, ipxe, s.cfg.BaseURL())
	reply.ServerIPAddr = s.cfg.ServerIP
	reply.YourIPAddr = net.IPv4zero
	reply.ClientIPAddr = req.ClientIPAddr
	dst, ok := src.(*net.UDPAddr)
	if !ok || dst == nil || dst.IP.IsUnspecified() {
		return
	}
	if _, err := s.boot.WriteTo(reply.ToBytes(), dst); err != nil {
		s.logger.Warn("发送 PXE Boot Server 响应失败", "error", err)
		return
	}
	s.logger.Info("已响应 PXE Boot Server 请求", "client", dst.String(), "arch", arch, "bootfile", reply.BootFileName)
}

func (s *DHCPServer) reply(req *dhcpv4.DHCPv4, msgType dhcpv4.MessageType, mac, arch string, ipxe, pxe bool, src net.Addr) {
	var assigned net.IP
	if s.cfg.Mode == model.DHCPModeServer {
		ip, err := s.allocate(req, mac)
		if err != nil {
			s.logger.Warn("分配地址失败", "mac", mac, "error", err)
			if msgType == dhcpv4.MessageTypeAck && req.ServerIdentifier() != nil && req.ServerIdentifier().Equal(s.cfg.ServerIP) && req.RequestedIPAddress() != nil {
				s.nak(req, src)
			}
			return
		}
		assigned = ip
	}

	mods := []dhcpv4.Modifier{
		dhcpv4.WithMessageType(msgType),
		dhcpv4.WithServerIP(s.cfg.ServerIP),
		dhcpv4.WithOption(dhcpv4.OptServerIdentifier(s.cfg.ServerIP)),
	}
	if pxe || ipxe {
		mods = append(mods,
			dhcpv4.WithOption(dhcpv4.OptClassIdentifier("PXEClient")),
			dhcpv4.WithOption(dhcpv4.OptTFTPServerName(s.cfg.ServerIP.String())),
			dhcpv4.WithOption(dhcpv4.OptBootFileName(bootFileForClient(req, arch, ipxe, s.cfg.BaseURL()))),
		)
	}
	if s.cfg.Mode == model.DHCPModeServer && assigned != nil {
		mods = append(mods,
			dhcpv4.WithYourIP(assigned),
			dhcpv4.WithNetmask(s.cfg.Netmask),
			dhcpv4.WithLeaseTime(uint32(s.cfg.LeaseTime.Seconds())),
			dhcpv4.WithOption(dhcpv4.OptBroadcastAddress(broadcastOf(s.cfg.ServerIP, s.cfg.Netmask))),
		)
		if s.cfg.Gateway != nil {
			mods = append(mods, dhcpv4.WithRouter(s.cfg.Gateway))
		}
		if len(s.cfg.DNS) > 0 {
			mods = append(mods, dhcpv4.WithDNS(s.cfg.DNS...))
		}
	}
	reply, err := dhcpv4.NewReplyFromRequest(req, mods...)
	if err != nil {
		s.logger.Warn("构造 DHCP 响应失败", "error", err)
		return
	}
	if pxe || ipxe {
		reply.BootFileName = bootFileForClient(req, arch, ipxe, s.cfg.BaseURL())
		reply.ServerIPAddr = s.cfg.ServerIP
	}
	if s.cfg.Mode == model.DHCPModeProxy {
		reply.YourIPAddr = net.IPv4zero
		reply.ClientIPAddr = net.IPv4zero
	}
	if err := s.send(reply, req, src); err != nil {
		s.logger.Warn("发送 DHCP 响应失败", "error", err)
		return
	}
	s.logger.Debug("DHCP 响应已发送", "mac", mac, "type", msgType.String(), "mode", s.cfg.Mode,
		"arch", arch, "ipxe", ipxe, "bootfile", reply.BootFileName)
}

func (s *DHCPServer) nak(req *dhcpv4.DHCPv4, src net.Addr) {
	reply, err := dhcpv4.NewReplyFromRequest(req,
		dhcpv4.WithMessageType(dhcpv4.MessageTypeNak),
		dhcpv4.WithServerIP(s.cfg.ServerIP),
		dhcpv4.WithOption(dhcpv4.OptServerIdentifier(s.cfg.ServerIP)),
	)
	if err != nil {
		return
	}
	_ = s.send(reply, req, src)
}

func (s *DHCPServer) send(reply *dhcpv4.DHCPv4, req *dhcpv4.DHCPv4, src net.Addr) error {
	var dst *net.UDPAddr
	switch {
	case req.GatewayIPAddr != nil && !req.GatewayIPAddr.IsUnspecified():
		dst = &net.UDPAddr{IP: req.GatewayIPAddr, Port: 67}
	case s.cfg.Mode == model.DHCPModeProxy:
		dst = &net.UDPAddr{IP: net.IPv4bcast, Port: 68}
	case req.ClientIPAddr != nil && !req.ClientIPAddr.IsUnspecified() && req.MessageType() != dhcpv4.MessageTypeDiscover:
		dst = &net.UDPAddr{IP: req.ClientIPAddr, Port: 68}
	default:
		dst = &net.UDPAddr{IP: net.IPv4bcast, Port: 68}
	}
	_, err := s.conn.WriteTo(reply.ToBytes(), dst)
	return err
}

func (s *DHCPServer) allocate(req *dhcpv4.DHCPv4, mac string) (net.IP, error) {
	start := ipToUint32(s.cfg.RangeStart)
	end := ipToUint32(s.cfg.RangeEnd)
	if start == 0 || end == 0 || end < start {
		return nil, fmt.Errorf("地址池未配置")
	}
	leases, err := s.store.ListLeases()
	if err != nil {
		return nil, err
	}
	used := map[uint32]string{}
	for _, l := range leases {
		if !l.ExpiresAt.After(time.Now()) {
			continue
		}
		used[ipToUint32(net.ParseIP(l.IP))] = l.MAC
	}
	hosts, _ := s.store.ListHosts()
	reserved := map[uint32]string{}
	hostIP := net.IP(nil)
	hostname := ""
	for _, h := range hosts {
		if h.IP == "" {
			continue
		}
		ip := net.ParseIP(h.IP).To4()
		if ip == nil {
			continue
		}
		if macKey(h.MAC) == mac {
			hostIP = ip
			hostname = h.Name
			continue
		}
		reserved[ipToUint32(ip)] = macKey(h.MAC)
	}
	s.mu.Lock()
	for ip, until := range s.declined {
		if time.Now().After(until) {
			delete(s.declined, ip)
		}
	}
	declined := make(map[uint32]bool, len(s.declined))
	for ip := range s.declined {
		declined[ipToUint32(net.ParseIP(ip))] = true
	}
	s.mu.Unlock()

	server := ipToUint32(s.cfg.ServerIP)
	pick := func(candidate net.IP) (net.IP, bool) {
		v := ipToUint32(candidate)
		if v < start || v > end || v == server || declined[v] {
			return nil, false
		}
		if owner, ok := used[v]; ok && owner != mac {
			return nil, false
		}
		if owner, ok := reserved[v]; ok && owner != mac {
			return nil, false
		}
		return candidate, true
	}

	var chosen net.IP
	if hostIP != nil {
		if ip, ok := pick(hostIP); ok {
			chosen = ip
		}
	}
	if chosen == nil {
		if existing, err := s.store.LeaseByMAC(mac); err == nil && existing.ExpiresAt.After(time.Now()) {
			if ip, ok := pick(net.ParseIP(existing.IP)); ok {
				chosen = ip
			}
		}
	}
	if chosen == nil {
		if reqIP := req.RequestedIPAddress(); reqIP != nil {
			if ip, ok := pick(reqIP); ok {
				chosen = ip
			}
		}
	}
	if chosen == nil {
		for v := start; v <= end; v++ {
			candidate := uint32ToIP(v)
			if ip, ok := pick(candidate); ok {
				chosen = ip
				break
			}
		}
	}
	if chosen == nil {
		return nil, fmt.Errorf("地址池已耗尽")
	}
	now := time.Now().UTC()
	if err := s.store.UpsertLease(model.Lease{
		MAC: mac, IP: chosen.String(), Hostname: hostname,
		ExpiresAt: now.Add(s.cfg.LeaseTime), UpdatedAt: now,
	}); err != nil {
		return nil, err
	}
	return chosen, nil
}

func isIPXE(req *dhcpv4.DHCPv4) bool {
	for _, uc := range req.UserClass() {
		if strings.EqualFold(strings.TrimSpace(uc), "iPXE") {
			return true
		}
	}
	return strings.Contains(strings.ToLower(req.ClassIdentifier()), "ipxe")
}

func isPXE(req *dhcpv4.DHCPv4) bool {
	if strings.HasPrefix(strings.ToUpper(req.ClassIdentifier()), "PXECLIENT") {
		return true
	}
	return len(req.ClientArch()) > 0
}

func archOf(req *dhcpv4.DHCPv4) string {
	archs := req.ClientArch()
	if len(archs) == 0 {
		if id, ok := archFromClass(req.ClassIdentifier()); ok {
			archs = []iana.Arch{iana.Arch(id)}
		}
	}
	for _, a := range archs {
		switch a {
		case iana.EFI_ARM64, iana.EFI_ARM64_HTTP, iana.UBOOT_ARM64, iana.UBOOT_ARM64_HTTP:
			return model.ArchARM64
		case iana.EFI_X86_64, iana.EFI_BC, iana.EFI_X86_64_HTTP, iana.EFI_X86_HTTP:
			return model.ArchAMD64
		case iana.INTEL_X86PC:
			return model.ArchAMD64
		}
	}
	return model.ArchAny
}

func archFromClass(class string) (uint16, bool) {
	idx := strings.Index(strings.ToUpper(class), "ARCH:")
	if idx < 0 {
		return 0, false
	}
	rest := class[idx+5:]
	end := strings.Index(rest, ":")
	if end < 0 {
		end = len(rest)
	}
	n, err := strconv.ParseUint(rest[:end], 10, 16)
	return uint16(n), err == nil
}

func ipToUint32(ip net.IP) uint32 {
	ip = ip.To4()
	if ip == nil {
		return 0
	}
	return uint32(ip[0])<<24 | uint32(ip[1])<<16 | uint32(ip[2])<<8 | uint32(ip[3])
}

func uint32ToIP(v uint32) net.IP {
	return net.IPv4(byte(v>>24), byte(v>>16), byte(v>>8), byte(v)).To4()
}

func broadcastOf(ip net.IP, mask net.IPMask) net.IP {
	ip = ip.To4()
	if ip == nil {
		return net.IPv4bcast
	}
	b := make(net.IP, 4)
	for i := 0; i < 4; i++ {
		b[i] = ip[i] | ^mask[i]
	}
	return b
}
