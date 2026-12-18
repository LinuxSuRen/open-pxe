package model

import "time"

const (
	DHCPModeProxy  = "proxy"
	DHCPModeServer = "server"

	ImageStatusPending   = "pending"
	ImageStatusImporting = "importing"
	ImageStatusParsing   = "parsing"
	ImageStatusReady     = "ready"
	ImageStatusFailed    = "failed"

	EntryKindImage  = "image"
	EntryKindCustom = "custom"

	ArchAny   = "any"
	ArchAMD64 = "amd64"
	ArchARM64 = "arm64"
)

type Settings struct {
	ID             int64
	Enabled        bool
	Interface      string
	ServerIP       string
	DHCPMode       string
	RangeStart     string
	RangeEnd       string
	Gateway        string
	DNS1           string
	DNS2           string
	LeaseTimeSec   int
	MenuTimeoutSec int
	UpdatedAt      time.Time
}

type User struct {
	ID                 int64
	Username           string
	PasswordHash       string
	MustChangePassword bool
	CreatedAt          time.Time
}

type Image struct {
	ID         int64     `json:"id"`
	Name       string    `json:"name"`
	Distro     string    `json:"distro"`
	Version    string    `json:"version"`
	Arch       string    `json:"arch"`
	ISOPath    string    `json:"-"`
	ISOName    string    `json:"iso_name"`
	ISOSize    int64     `json:"iso_size"`
	Status     string    `json:"status"`
	Error      string    `json:"error"`
	KernelPath string    `json:"-"`
	InitrdPath string    `json:"-"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

type Entry struct {
	ID                      int64     `json:"id"`
	Name                    string    `json:"name"`
	ImageID                 *int64    `json:"image_id"`
	ImageName               string    `json:"image_name,omitempty"`
	Kind                    string    `json:"kind"`
	KernelURL               string    `json:"kernel_url"`
	InitrdURL               string    `json:"initrd_url"`
	Cmdline                 string    `json:"cmdline"`
	Arch                    string    `json:"arch"`
	Autoinstall             bool      `json:"autoinstall"`
	AutoinstallToken        string    `json:"-"`
	AutoinstallUsername     string    `json:"autoinstall_username"`
	AutoinstallPasswordHash string    `json:"-"`
	AutoinstallSSHKey       string    `json:"autoinstall_ssh_key"`
	AutoinstallHostname     string    `json:"autoinstall_hostname"`
	AutoinstallMirror       string    `json:"autoinstall_mirror"`
	Enabled                 bool      `json:"enabled"`
	IsDefault               bool      `json:"is_default"`
	CreatedAt               time.Time `json:"created_at"`
	UpdatedAt               time.Time `json:"updated_at"`
}

type Host struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	MAC       string    `json:"mac"`
	EntryID   *int64    `json:"entry_id"`
	EntryName string    `json:"entry_name,omitempty"`
	IP        string    `json:"ip"`
	Note      string    `json:"note"`
	Enabled   bool      `json:"enabled"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type Lease struct {
	MAC       string    `json:"mac"`
	IP        string    `json:"ip"`
	Hostname  string    `json:"hostname"`
	ExpiresAt time.Time `json:"expires_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type Event struct {
	ID        int64     `json:"id"`
	MAC       string    `json:"mac"`
	IP        string    `json:"ip"`
	Arch      string    `json:"arch"`
	Event     string    `json:"event"`
	Detail    string    `json:"detail"`
	CreatedAt time.Time `json:"created_at"`
}
