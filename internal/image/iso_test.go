package image

import (
	"strings"
	"testing"
)

func TestNormalizeISOArch(t *testing.T) {
	cases := map[string]string{
		"ubuntu-24.04-live-server-arm64.iso": "arm64",
		"ubuntu-22.04-live-server-amd64.iso": "amd64",
		"rocky-9-aarch64-dvd.iso":            "arm64",
		"debian-12-x86_64-netinst.iso":       "amd64",
		"unknown.iso":                        "",
	}
	for name, want := range cases {
		if got := normalizeISOArch(name); got != want {
			t.Errorf("normalizeISOArch(%q) = %q, want %q", name, got, want)
		}
	}
}

func TestVersionFromName(t *testing.T) {
	if got := versionFromName("Ubuntu-Server 22.04.5 LTS arm64"); got != "22.04.5" {
		t.Fatalf("unexpected version: %q", got)
	}
	if got := versionFromName("no version here"); got != "" {
		t.Fatalf("expected empty version, got %q", got)
	}
}

func TestISOCandidatesUseFilesystemPaths(t *testing.T) {
	for _, c := range isoCandidates {
		if strings.HasPrefix(c.kernel, "/") || strings.HasPrefix(c.initrd, "/") {
			t.Fatalf("ISO paths must not start with a slash: %+v", c)
		}
	}
}
