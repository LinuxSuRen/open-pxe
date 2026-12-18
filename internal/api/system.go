package api

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/linuxsuren/open-pxe/internal/model"
	"github.com/linuxsuren/open-pxe/internal/pxe"
	"github.com/linuxsuren/open-pxe/internal/system"
)

type httpStatus struct {
	Running bool   `json:"running"`
	Address string `json:"address"`
	URL     string `json:"url"`
}

type runtimeStatus struct {
	DHCP      pxe.ServiceStatus `json:"dhcp"`
	TFTP      pxe.ServiceStatus `json:"tftp"`
	HTTP      httpStatus        `json:"http"`
	Settings  settingsResponse  `json:"settings"`
	BootFiles []string          `json:"boot_files"`
	Version   string            `json:"version"`
	UptimeSec int64             `json:"uptime_sec"`
	DataDir   string            `json:"data_dir"`
	BaseURL   string            `json:"base_url"`
}

func (s *Server) runtimeStatus() runtimeStatus {
	settings, _ := s.store.Settings()
	baseURL := ""
	if settings.ServerIP != "" {
		baseURL = "http://" + settings.ServerIP + ":" + strconv.Itoa(s.httpPort)
	}
	return runtimeStatus{
		DHCP:      s.pxe.Status().DHCP,
		TFTP:      s.pxe.Status().TFTP,
		HTTP:      httpStatus{Running: true, Address: s.cfg.Addr, URL: baseURL},
		Settings:  settingsDTO(settings),
		BootFiles: pxe.BootFiles(),
		Version:   s.version,
		UptimeSec: int64(time.Since(s.startedAt).Seconds()),
		DataDir:   s.cfg.DataDir,
		BaseURL:   baseURL,
	}
}

func (s *Server) status(c *gin.Context) {
	c.JSON(http.StatusOK, s.runtimeStatus())
}

func (s *Server) interfaces(c *gin.Context) {
	list, err := system.ListInterfaces()
	if err != nil {
		s.logger.Error("读取网卡列表失败", "error", err)
		fail(c, http.StatusInternalServerError, "internal", "读取网卡信息失败")
		return
	}
	c.JSON(http.StatusOK, listOf(list, len(list)))
}

func (s *Server) getSettings(c *gin.Context) {
	settings, err := s.store.Settings()
	if err != nil {
		s.logger.Error("读取设置失败", "error", err)
		fail(c, http.StatusInternalServerError, "internal", "读取设置失败")
		return
	}
	c.JSON(http.StatusOK, settingsDTO(settings))
}

func (s *Server) updateSettings(c *gin.Context) {
	var req settingsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, http.StatusBadRequest, "invalid_request", "设置参数格式不正确")
		return
	}
	old, err := s.store.Settings()
	if err != nil {
		fail(c, http.StatusInternalServerError, "internal", "读取设置失败")
		return
	}
	settings := model.Settings{
		Enabled:        req.Enabled,
		Interface:      strings.TrimSpace(req.Interface),
		ServerIP:       strings.TrimSpace(req.ServerIP),
		DHCPMode:       strings.TrimSpace(req.DHCPMode),
		RangeStart:     strings.TrimSpace(req.RangeStart),
		RangeEnd:       strings.TrimSpace(req.RangeEnd),
		Gateway:        strings.TrimSpace(req.Gateway),
		DNS1:           strings.TrimSpace(req.DNS1),
		DNS2:           strings.TrimSpace(req.DNS2),
		LeaseTimeSec:   req.LeaseTimeSec,
		MenuTimeoutSec: req.MenuTimeoutSec,
	}
	if settings.DHCPMode == "" {
		settings.DHCPMode = model.DHCPModeProxy
	}
	if settings.LeaseTimeSec <= 0 {
		settings.LeaseTimeSec = 3600
	}
	if settings.MenuTimeoutSec < 0 {
		settings.MenuTimeoutSec = 0
	}
	if settings.MenuTimeoutSec == 0 {
		settings.MenuTimeoutSec = 15
	}
	if settings.Enabled {
		if err := pxe.ValidateSettings(settings); err != nil {
			fail(c, http.StatusBadRequest, "invalid_settings", err.Error())
			return
		}
		if err := s.pxe.Apply(settings); err != nil {
			s.logger.Error("启动 PXE 服务失败", "error", err)
			_ = s.pxe.Apply(old)
			fail(c, http.StatusInternalServerError, "pxe_start_failed", "启动 PXE 服务失败，请检查网卡、端口占用和运行权限")
			return
		}
	} else {
		s.pxe.Stop()
	}
	if err := s.store.SaveSettings(settings); err != nil {
		s.logger.Error("保存设置失败", "error", err)
		fail(c, http.StatusInternalServerError, "internal", "保存设置失败")
		return
	}
	settings, _ = s.store.Settings()
	c.JSON(http.StatusOK, settingsDTO(settings))
}

func (s *Server) overview(c *gin.Context) {
	images, _ := s.store.CountImages()
	entries, _ := s.store.CountEntries()
	hosts, _ := s.store.CountHosts()
	leases, _ := s.store.CountLeases()
	events, _ := s.store.ListEvents(8)
	leaseList, _ := s.store.ListLeases()
	if len(leaseList) > 8 {
		leaseList = leaseList[:8]
	}
	settings, _ := s.store.Settings()
	c.JSON(http.StatusOK, gin.H{
		"status":         s.runtimeStatus(),
		"counts":         gin.H{"images": images, "entries": entries, "hosts": hosts, "leases": leases},
		"recent_events":  events,
		"recent_leases":  leaseList,
		"setup_complete": settings.Enabled && settings.ServerIP != "",
	})
}

func (s *Server) serviceLogs(c *gin.Context) {
	n, _ := strconv.Atoi(c.DefaultQuery("lines", "200"))
	if n <= 0 {
		n = 200
	}
	if n > 2000 {
		n = 2000
	}
	lines := s.logs.Tail(n)
	c.JSON(http.StatusOK, gin.H{"lines": lines, "total": len(lines)})
}
