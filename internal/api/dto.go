package api

import (
	"net"
	"strings"

	"github.com/linuxsuren/open-pxe/internal/model"
)

type listResponse struct {
	Data     any `json:"data"`
	Total    int `json:"total"`
	Page     int `json:"page"`
	PageSize int `json:"page_size"`
}

func listOf(data any, total int) listResponse {
	if total < 0 {
		total = 0
	}
	return listResponse{Data: data, Total: total, Page: 1, PageSize: total}
}

type settingsResponse struct {
	Enabled        bool   `json:"enabled"`
	Interface      string `json:"interface"`
	ServerIP       string `json:"server_ip"`
	DHCPMode       string `json:"dhcp_mode"`
	RangeStart     string `json:"range_start"`
	RangeEnd       string `json:"range_end"`
	Gateway        string `json:"gateway"`
	DNS1           string `json:"dns1"`
	DNS2           string `json:"dns2"`
	LeaseTimeSec   int    `json:"lease_time_sec"`
	MenuTimeoutSec int    `json:"menu_timeout_sec"`
}

func settingsDTO(st model.Settings) settingsResponse {
	return settingsResponse{
		Enabled: st.Enabled, Interface: st.Interface, ServerIP: st.ServerIP, DHCPMode: st.DHCPMode,
		RangeStart: st.RangeStart, RangeEnd: st.RangeEnd, Gateway: st.Gateway,
		DNS1: st.DNS1, DNS2: st.DNS2, LeaseTimeSec: st.LeaseTimeSec, MenuTimeoutSec: st.MenuTimeoutSec,
	}
}

type settingsRequest struct {
	Enabled        bool   `json:"enabled"`
	Interface      string `json:"interface"`
	ServerIP       string `json:"server_ip"`
	DHCPMode       string `json:"dhcp_mode"`
	RangeStart     string `json:"range_start"`
	RangeEnd       string `json:"range_end"`
	Gateway        string `json:"gateway"`
	DNS1           string `json:"dns1"`
	DNS2           string `json:"dns2"`
	LeaseTimeSec   int    `json:"lease_time_sec"`
	MenuTimeoutSec int    `json:"menu_timeout_sec"`
}

type entryResponse struct {
	model.Entry
	AutoinstallPasswordSet bool `json:"autoinstall_password_set"`
}

func entryDTO(e model.Entry) entryResponse {
	return entryResponse{Entry: e, AutoinstallPasswordSet: e.AutoinstallPasswordHash != ""}
}

type entryRequest struct {
	Name                string `json:"name"`
	Kind                string `json:"kind"`
	ImageID             *int64 `json:"image_id"`
	KernelURL           string `json:"kernel_url"`
	InitrdURL           string `json:"initrd_url"`
	Cmdline             string `json:"cmdline"`
	Arch                string `json:"arch"`
	Autoinstall         bool   `json:"autoinstall"`
	AutoinstallPassword string `json:"autoinstall_password"`
	AutoinstallUsername string `json:"autoinstall_username"`
	AutoinstallSSHKey   string `json:"autoinstall_ssh_key"`
	AutoinstallHostname string `json:"autoinstall_hostname"`
	AutoinstallMirror   string `json:"autoinstall_mirror"`
	Enabled             bool   `json:"enabled"`
	IsDefault           bool   `json:"is_default"`
}

type hostRequest struct {
	Name    string `json:"name"`
	MAC     string `json:"mac"`
	EntryID *int64 `json:"entry_id"`
	IP      string `json:"ip"`
	Note    string `json:"note"`
	Enabled bool   `json:"enabled"`
}

func normalizeMAC(raw string) (string, error) {
	hw, err := net.ParseMAC(strings.TrimSpace(raw))
	if err != nil || len(hw) != 6 {
		return "", errInvalidMAC
	}
	return strings.ToLower(hw.String()), nil
}

var errInvalidMAC = &simpleError{"MAC 地址格式不正确"}

type simpleError struct{ msg string }

func (e *simpleError) Error() string { return e.msg }
