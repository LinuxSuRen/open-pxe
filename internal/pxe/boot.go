package pxe

import (
	"fmt"
	"net"
	"net/url"
	"path"
	"strings"

	"github.com/insomniacslk/dhcp/dhcpv4"
	"github.com/insomniacslk/dhcp/iana"
	"github.com/linuxsuren/open-pxe/internal/model"
	"github.com/linuxsuren/open-pxe/internal/store"
)

type bootInfo struct {
	entry  model.Entry
	image  *model.Image
	kernel string
	initrd string
	args   string
	err    error
}

func archMatches(entryArch, clientArch string) bool {
	if entryArch == "" || entryArch == model.ArchAny {
		return true
	}
	if clientArch == "" || clientArch == model.ArchAny {
		return true
	}
	return entryArch == clientArch
}

func NormalizeArch(arch string) string {
	switch strings.ToLower(strings.TrimSpace(arch)) {
	case "arm64", "aarch64":
		return model.ArchARM64
	case "amd64", "x86_64", "x64":
		return model.ArchAMD64
	case "":
		return model.ArchAny
	default:
		return model.ArchAny
	}
}

func bootFileForClient(req *dhcpv4.DHCPv4, arch string, ipxeStage bool, baseURL string) string {
	if ipxeStage {
		return bootFileFor(arch, true, baseURL)
	}
	if isLegacyPXE(req) {
		return bootFileBIOS
	}
	return bootFileFor(arch, false, baseURL)
}

func isLegacyPXE(req *dhcpv4.DHCPv4) bool {
	archs := req.ClientArch()
	if len(archs) == 0 {
		if id, ok := archFromClass(req.ClassIdentifier()); ok {
			return id == 0 || id == 1 || id == 4 || id == 5
		}
		return true
	}
	for _, a := range archs {
		switch a {
		case iana.INTEL_X86PC, iana.NEC_PC98, iana.ARC_X86, iana.INTEL_LEAN_CLIENT:
			return true
		}
	}
	return false
}

func bootFileFor(arch string, ipxeStage bool, baseURL string) string {
	if ipxeStage {
		q := ""
		if arch == model.ArchARM64 || arch == model.ArchAMD64 {
			q = "?arch=" + arch
		}
		return baseURL + "/boot.ipxe" + q
	}
	switch arch {
	case model.ArchARM64:
		return bootFileARM64
	case model.ArchAMD64:
		return bootFileX86_64
	default:
		return bootFileBIOS
	}
}

func entryBoot(st *store.Store, e model.Entry, baseURL string) bootInfo {
	info := bootInfo{entry: e}
	if e.Kind == model.EntryKindCustom {
		info.kernel = absoluteURL(e.KernelURL, baseURL)
		info.initrd = absoluteURL(e.InitrdURL, baseURL)
		if info.kernel == "" {
			info.err = fmt.Errorf("自定义启动项缺少内核地址")
			return info
		}
		args := "ip=dhcp"
		if strings.TrimSpace(e.Cmdline) != "" {
			args += " " + singleLine(e.Cmdline)
		}
		info.args = args
		return info
	}
	if e.ImageID == nil {
		info.err = fmt.Errorf("启动项未关联镜像")
		return info
	}
	img, err := st.GetImage(*e.ImageID)
	if err != nil {
		info.err = fmt.Errorf("关联镜像不存在")
		return info
	}
	if img.Status != model.ImageStatusReady {
		info.err = fmt.Errorf("关联镜像尚未就绪")
		return info
	}
	info.image = &img
	info.kernel = fmt.Sprintf("%s/boot/images/%d/kernel", baseURL, img.ID)
	info.initrd = fmt.Sprintf("%s/boot/images/%d/initrd", baseURL, img.ID)
	args := []string{"ip=dhcp"}
	if strings.EqualFold(img.Distro, "ubuntu") {
		args = append(args, fmt.Sprintf("url=%s/files/isos/%d/%s", baseURL, img.ID, url.PathEscape(path.Base(img.ISOName))))
		if e.Autoinstall && e.AutoinstallToken != "" {
			args = append(args, "autoinstall", fmt.Sprintf("ds=nocloud-net;s=%s/api/v1/boot/autoinstall/%s/", baseURL, e.AutoinstallToken))
		}
	}
	if strings.TrimSpace(e.Cmdline) != "" {
		args = append(args, singleLine(e.Cmdline))
	}
	info.args = strings.Join(args, " ")
	return info
}

func absoluteURL(raw, baseURL string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}
	if strings.HasPrefix(raw, "/") {
		return baseURL + raw
	}
	if u, err := url.Parse(raw); err == nil && u.IsAbs() {
		return raw
	}
	return baseURL + "/" + raw
}

func singleLine(s string) string {
	s = strings.ReplaceAll(s, "\r", " ")
	s = strings.ReplaceAll(s, "\n", " ")
	return strings.TrimSpace(s)
}

func menuLabel(e model.Entry, img *model.Image) string {
	label := rawMenuLabel(e, img)
	if strings.HasPrefix(label, "-") {
		label = "Entry " + label
	}
	return label
}

func rawMenuLabel(e model.Entry, img *model.Image) string {
	if img != nil {
		name := strings.TrimSpace(img.Distro)
		switch strings.ToLower(name) {
		case "ubuntu":
			name = "Ubuntu"
		case "debian":
			name = "Debian"
		case "rocky":
			name = "Rocky Linux"
		case "almalinux":
			name = "AlmaLinux"
		case "centos":
			name = "CentOS"
		case "rhel":
			name = "RHEL"
		case "openeuler":
			name = "openEuler"
		default:
			if name == "" {
				name = "System"
			}
		}
		version := strings.TrimSpace(img.Version)
		if version != "" {
			name += " " + version
		}
		if e.Autoinstall {
			name += " autoinstall"
		} else {
			name += " installer"
		}
		if e.Arch != "" && e.Arch != model.ArchAny {
			name += " [" + e.Arch + "]"
		}
		return name
	}
	if name := asciiText(e.Name); name != "" {
		return name
	}
	return fmt.Sprintf("Boot entry %d", e.ID)
}

func asciiText(s string) string {
	s = singleLine(s)
	if s == "" {
		return ""
	}
	for _, r := range s {
		if r > 127 {
			return ""
		}
	}
	return s
}

func macKey(s string) string {
	hw, err := net.ParseMAC(strings.TrimSpace(s))
	if err != nil {
		return strings.ToLower(strings.TrimSpace(s))
	}
	return strings.ToLower(hw.String())
}

// RenderScript renders the iPXE script for one client architecture.
func RenderScript(st *store.Store, baseURL, arch string) (string, error) {
	settings, err := st.Settings()
	if err != nil {
		return "", err
	}
	entries, err := st.ListEntries()
	if err != nil {
		return "", err
	}
	hosts, err := st.ListHosts()
	if err != nil {
		return "", err
	}
	arch = NormalizeArch(arch)

	type item struct {
		entry model.Entry
		boot  bootInfo
	}
	var items []item
	var comments []string
	for _, e := range entries {
		if !e.Enabled {
			continue
		}
		if !archMatches(e.Arch, arch) {
			continue
		}
		boot := entryBoot(st, e, baseURL)
		if boot.err != nil {
			comments = append(comments, fmt.Sprintf("# 启动项 %q 已跳过: %v", e.Name, boot.err))
			continue
		}
		items = append(items, item{entry: e, boot: boot})
	}

	defaultLabel := ""
	for _, it := range items {
		if it.entry.IsDefault {
			defaultLabel = fmt.Sprintf("entry_%d", it.entry.ID)
			break
		}
	}

	var b strings.Builder
	b.WriteString("#!ipxe\n")
	b.WriteString(fmt.Sprintf("set server %s\n", baseURL))
	for _, c := range comments {
		b.WriteString(c + "\n")
	}
	b.WriteString("goto start\n\n")

	// Hosts with an assigned boot entry are installed unattended by default.
	for _, h := range hosts {
		if !h.Enabled || h.EntryID == nil {
			continue
		}
		var matched *item
		for i := range items {
			if items[i].entry.ID == *h.EntryID {
				matched = &items[i]
				break
			}
		}
		if matched == nil {
			continue
		}
		b.WriteString(fmt.Sprintf(":host_%d\n", h.ID))
		b.WriteString(fmt.Sprintf("set hostname %s\n", shellSafe(h.Name)))
		b.WriteString(fmt.Sprintf("kernel %s %s initrd=initrd\n", matched.boot.kernel, matched.boot.args))
		b.WriteString(fmt.Sprintf("initrd %s\n", matched.boot.initrd))
		b.WriteString("boot\n\n")
	}

	b.WriteString(":start\n")
	for _, h := range hosts {
		if !h.Enabled || h.EntryID == nil {
			continue
		}
		var matched *item
		for i := range items {
			if items[i].entry.ID == *h.EntryID {
				matched = &items[i]
				break
			}
		}
		if matched == nil {
			continue
		}
		b.WriteString(fmt.Sprintf("iseq ${net0/mac} %s && goto host_%d ||\n", macKey(h.MAC), h.ID))
	}
	b.WriteString("goto menu\n\n")

	b.WriteString(":menu\n")
	b.WriteString("menu OpenPXE boot menu\n")
	b.WriteString("item --gap Select an operating system\n")
	for _, it := range items {
		label := menuLabel(it.entry, it.boot.image)
		b.WriteString(fmt.Sprintf("item entry_%d %s\n", it.entry.ID, label))
	}
	b.WriteString("item --gap -- ----------------------------------------\n")
	b.WriteString("item local Boot from local disk\n")
	b.WriteString("item reboot Reboot\n")
	choose := "choose"
	if settings.MenuTimeoutSec > 0 && defaultLabel != "" {
		choose += fmt.Sprintf(" --timeout %d --default %s", settings.MenuTimeoutSec*1000, defaultLabel)
	}
	choose += " target && goto ${target}"
	b.WriteString(choose + "\n")
	b.WriteString("goto local\n\n")

	for _, it := range items {
		b.WriteString(fmt.Sprintf(":entry_%d\n", it.entry.ID))
		b.WriteString(fmt.Sprintf("kernel %s %s initrd=initrd\n", it.boot.kernel, it.boot.args))
		b.WriteString(fmt.Sprintf("initrd %s\n", it.boot.initrd))
		b.WriteString("boot\n\n")
	}
	b.WriteString(":local\nexit\n\n")
	b.WriteString(":reboot\nreboot\n")
	return b.String(), nil
}

func shellSafe(s string) string {
	s = singleLine(s)
	s = strings.ReplaceAll(s, " ", "-")
	if s == "" {
		return "openpxe-node"
	}
	return s
}

// RenderAutoinstallUserData renders the cloud-init user-data for an entry.
func RenderAutoinstallUserData(e model.Entry) (string, error) {
	if !e.Autoinstall || e.AutoinstallToken == "" {
		return "", fmt.Errorf("自动安装未启用")
	}
	username := strings.TrimSpace(e.AutoinstallUsername)
	if username == "" {
		return "", fmt.Errorf("自动安装用户名不能为空")
	}
	hostname := strings.TrimSpace(e.AutoinstallHostname)
	if hostname == "" {
		return "", fmt.Errorf("自动安装主机名不能为空")
	}
	if e.AutoinstallPasswordHash == "" {
		return "", fmt.Errorf("自动安装密码未设置")
	}
	var b strings.Builder
	b.WriteString("#cloud-config\n")
	b.WriteString("autoinstall:\n")
	b.WriteString("  version: 1\n")
	b.WriteString("  locale: en_US.UTF-8\n")
	b.WriteString("  keyboard:\n    layout: us\n")
	b.WriteString("  identity:\n")
	b.WriteString(fmt.Sprintf("    hostname: %s\n", yamlQuote(hostname)))
	b.WriteString(fmt.Sprintf("    username: %s\n", yamlQuote(username)))
	b.WriteString(fmt.Sprintf("    password: %s\n", yamlQuote(e.AutoinstallPasswordHash)))
	b.WriteString("  ssh:\n")
	b.WriteString("    install-server: true\n")
	b.WriteString("    allow-pw: true\n")
	if key := strings.TrimSpace(e.AutoinstallSSHKey); key != "" {
		b.WriteString("    authorized-keys:\n")
		for _, line := range strings.Split(key, "\n") {
			line = strings.TrimSpace(line)
			if line == "" {
				continue
			}
			b.WriteString(fmt.Sprintf("      - %s\n", yamlQuote(line)))
		}
	}
	mirror := strings.TrimSpace(e.AutoinstallMirror)
	if mirror != "" {
		b.WriteString("  apt:\n")
		b.WriteString("    preserve_sources_list: false\n")
		b.WriteString("    geoip: false\n")
		b.WriteString("    mirror-selection:\n")
		b.WriteString("      primary:\n")
		b.WriteString("        - uri: " + yamlQuote(mirror) + "\n")
		b.WriteString("    fallback: offline-install\n")
		// The live installer uses its own apt sources for the final
		// grub/kernel package installation. Point those at the same mirror,
		// otherwise a slow or unreachable ports.ubuntu.com stalls the install.
		b.WriteString("  early-commands:\n")
		cmd := fmt.Sprintf("sed -i -E 's#(http|https)://(archive|ports)\\.ubuntu\\.com/ubuntu(-ports)?#%s#g' /etc/apt/sources.list /etc/apt/sources.list.d/* 2>/dev/null || true", mirror)
		b.WriteString("    - " + yamlQuote(cmd) + "\n")
		b.WriteString("    - " + yamlQuote("apt-get update || true") + "\n")
	}
	b.WriteString("  storage:\n    layout:\n      name: direct\n")
	b.WriteString("  late-commands:\n")
	b.WriteString("    - curtin in-target -- systemctl enable ssh\n")
	if mirror != "" {
		cmd := fmt.Sprintf("sed -i -E 's#(http|https)://(archive|ports)\\.ubuntu\\.com/ubuntu(-ports)?#%s#g' /etc/apt/sources.list /etc/apt/sources.list.d/* 2>/dev/null || true", mirror)
		b.WriteString("    - " + yamlQuote("curtin in-target -- sh -c "+shellQuote(cmd)) + "\n")
	}
	return b.String(), nil
}

func RenderAutoinstallMetaData(e model.Entry) string {
	hostname := strings.TrimSpace(e.AutoinstallHostname)
	if hostname == "" {
		hostname = "openpxe-node"
	}
	return fmt.Sprintf("instance-id: openpxe-%d-%s\nlocal-hostname: %s\n", e.ID, shortToken(e.AutoinstallToken), hostname)
}

func shortToken(token string) string {
	if len(token) > 8 {
		return token[:8]
	}
	return token
}

func shellQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

func yamlQuote(s string) string {
	s = strings.ReplaceAll(s, `\`, `\\`)
	s = strings.ReplaceAll(s, `"`, `\"`)
	s = strings.ReplaceAll(s, "\n", `\n`)
	return `"` + s + `"`
}
