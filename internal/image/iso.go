package image

import (
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/diskfs/go-diskfs"
	"github.com/diskfs/go-diskfs/filesystem"
)

type isoDetails struct {
	Name       string
	Distro     string
	Version    string
	Arch       string
	KernelPath string
	InitrdPath string
}

type isoCandidate struct {
	distro string
	kernel string
	initrd string
	arch   string
}

var isoCandidates = []isoCandidate{
	{"ubuntu", "casper/vmlinuz", "casper/initrd", ""},
	{"ubuntu", "casper/vmlinuz", "casper/initrd.gz", ""},
	{"debian", "install.amd/vmlinuz", "install.amd/initrd.gz", "amd64"},
	{"debian", "install.arm64/vmlinuz", "install.arm64/initrd.gz", "arm64"},
	{"rhel", "images/pxeboot/vmlinuz", "images/pxeboot/initrd.img", ""},
	{"suse", "boot/aarch64/loader/linux", "boot/aarch64/loader/initrd", "arm64"},
	{"suse", "boot/x86_64/loader/linux", "boot/x86_64/loader/initrd", "amd64"},
}

var versionRe = regexp.MustCompile(`([0-9]+\.[0-9]+(?:\.[0-9]+)?)`)

func versionFromName(name string) string {
	if m := versionRe.FindStringSubmatch(name); len(m) > 1 {
		return m[1]
	}
	return ""
}

func normalizeISOArch(name string) string {
	low := strings.ToLower(name)
	switch {
	case strings.Contains(low, "arm64"), strings.Contains(low, "aarch64"):
		return "arm64"
	case strings.Contains(low, "amd64"), strings.Contains(low, "x86_64"), strings.Contains(low, "x64"):
		return "amd64"
	default:
		return ""
	}
}

func detectISODetails(fsys filesystem.FileSystem, filename string) (isoDetails, error) {
	label := strings.TrimSpace(fsys.Label())
	var info string
	if data, err := fs.ReadFile(fsys, ".disk/info"); err == nil {
		info = strings.TrimSpace(string(data))
	}
	var treeinfo string
	if data, err := fs.ReadFile(fsys, ".treeinfo"); err == nil {
		treeinfo = string(data)
	}
	combined := strings.Join([]string{filename, label, info, treeinfo}, " ")
	details := isoDetails{
		Name:    filename,
		Version: versionFromName(combined),
		Arch:    normalizeISOArch(combined),
	}

	exists := func(p string) bool {
		_, err := fs.Stat(fsys, strings.TrimPrefix(p, "/"))
		return err == nil
	}
	for _, cand := range isoCandidates {
		if !exists(cand.kernel) || !exists(cand.initrd) {
			continue
		}
		details.Distro = cand.distro
		details.KernelPath = cand.kernel
		details.InitrdPath = cand.initrd
		if cand.arch != "" && details.Arch == "" {
			details.Arch = cand.arch
		}
		break
	}
	if details.Distro == "" {
		return details, fmt.Errorf("无法识别镜像中的内核与 initrd，请确认这是可 PXE 安装的系统 ISO")
	}
	switch details.Distro {
	case "ubuntu":
		if info != "" {
			lower := strings.ToLower(info)
			if !strings.Contains(lower, "ubuntu") {
				details.Distro = "ubuntu"
			}
		}
	case "rhel":
		low := strings.ToLower(combined)
		switch {
		case strings.Contains(low, "rocky"):
			details.Distro = "rocky"
		case strings.Contains(low, "alma"):
			details.Distro = "almalinux"
		case strings.Contains(low, "centos"):
			details.Distro = "centos"
		case strings.Contains(low, "openeuler"):
			details.Distro = "openeuler"
		}
	case "debian":
		if strings.Contains(strings.ToLower(info), "debian") {
			details.Distro = "debian"
		}
	}
	if details.Arch == "" {
		details.Arch = normalizeISOArch(details.KernelPath + " " + details.InitrdPath)
	}
	return details, nil
}

func extractISO(isoPath, destDir string) (isoDetails, error) {
	disk, err := diskfs.Open(isoPath, diskfs.WithOpenMode(diskfs.ReadOnly))
	if err != nil {
		return isoDetails{}, fmt.Errorf("无法打开 ISO: %w", err)
	}
	defer disk.Close()
	fsys, err := disk.GetFilesystem(0)
	if err != nil {
		return isoDetails{}, fmt.Errorf("无法读取 ISO 文件系统: %w", err)
	}
	defer fsys.Close()
	details, err := detectISODetails(fsys, filepath.Base(isoPath))
	if err != nil {
		return details, err
	}
	if err := os.MkdirAll(destDir, 0o750); err != nil {
		return details, err
	}
	out := map[string]string{
		details.KernelPath: filepath.Join(destDir, "kernel"),
		details.InitrdPath: filepath.Join(destDir, "initrd"),
	}
	for src, dst := range out {
		if err := copyFromISO(fsys, src, dst); err != nil {
			return details, err
		}
	}
	return details, nil
}

func copyFromISO(fsys filesystem.FileSystem, src, dst string) error {
	src = strings.TrimPrefix(src, "/")
	in, err := fsys.OpenFile(src, os.O_RDONLY)
	if err != nil {
		return fmt.Errorf("读取 %s 失败: %w", src, err)
	}
	defer in.Close()
	tmp := dst + ".tmp"
	out, err := os.OpenFile(tmp, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		os.Remove(tmp)
		return err
	}
	if err := out.Close(); err != nil {
		os.Remove(tmp)
		return err
	}
	return os.Rename(tmp, dst)
}

func isoBasename(p string) string {
	return path.Base(strings.ReplaceAll(p, "\\", "/"))
}
