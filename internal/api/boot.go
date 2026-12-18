package api

import (
	"fmt"
	"net/http"
	"os"
	"strconv"
	"sync/atomic"

	"github.com/gin-gonic/gin"
	"github.com/linuxsuren/open-pxe/internal/model"
	"github.com/linuxsuren/open-pxe/internal/pxe"
	"github.com/linuxsuren/open-pxe/internal/system"
)

func (s *Server) bootScript(c *gin.Context) {
	settings, err := s.store.Settings()
	if err != nil || !settings.Enabled || settings.ServerIP == "" {
		c.String(http.StatusServiceUnavailable, "#!ipxe\necho OpenPXE 服务尚未启用\nsleep 5\nexit\n")
		return
	}
	baseURL := fmt.Sprintf("http://%s:%d", settings.ServerIP, s.httpPort)
	arch := pxe.NormalizeArch(c.Query("arch"))
	script, err := pxe.RenderScript(s.store, baseURL, arch)
	if err != nil {
		s.logger.Error("生成 iPXE 菜单失败", "error", err)
		c.String(http.StatusInternalServerError, "#!ipxe\necho 生成启动菜单失败\nsleep 5\nexit\n")
		return
	}
	s.recordEvent(c, "menu", "请求启动菜单")
	c.Header("Cache-Control", "no-store")
	c.Data(http.StatusOK, "text/plain; charset=utf-8", []byte(script))
}

func (s *Server) bootImageFile(kind string) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := strconv.ParseInt(c.Param("id"), 10, 64)
		if err != nil || id <= 0 {
			c.Status(http.StatusNotFound)
			return
		}
		img, err := s.store.GetImage(id)
		if err != nil || img.Status != model.ImageStatusReady {
			c.Status(http.StatusNotFound)
			return
		}
		file := img.KernelPath
		if kind == "initrd" {
			file = img.InitrdPath
		}
		if file == "" {
			c.Status(http.StatusNotFound)
			return
		}
		if _, err := os.Stat(file); err != nil {
			s.logger.Warn("引导文件不存在", "file", file, "image", img.Name)
			c.Status(http.StatusNotFound)
			return
		}
		s.recordEventWithArch(c, kind, img.Name, img.Arch)
		c.Header("Cache-Control", "no-store")
		c.File(file)
	}
}

func (s *Server) isoFile(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		c.Status(http.StatusNotFound)
		return
	}
	img, err := s.store.GetImage(id)
	if err != nil || img.Status != model.ImageStatusReady {
		c.Status(http.StatusNotFound)
		return
	}
	if _, err := os.Stat(img.ISOPath); err != nil {
		s.logger.Warn("ISO 文件不存在", "path", img.ISOPath)
		c.Status(http.StatusNotFound)
		return
	}
	s.recordEventWithArch(c, "iso", img.Name, img.Arch)
	c.Header("Cache-Control", "no-store")
	c.Header("Content-Type", "application/octet-stream")
	c.File(img.ISOPath)
}

func (s *Server) autoinstallUserData(c *gin.Context) {
	entry, err := s.store.GetEntryByToken(c.Param("token"))
	if err != nil || !entry.Autoinstall || !entry.Enabled {
		c.String(http.StatusNotFound, "not found")
		return
	}
	data, err := pxe.RenderAutoinstallUserData(entry)
	if err != nil {
		s.logger.Warn("生成自动安装配置失败", "entry", entry.Name, "error", err)
		c.String(http.StatusInternalServerError, "autoinstall config error")
		return
	}
	s.recordEvent(c, "autoinstall", entry.Name)
	c.Header("Cache-Control", "no-store")
	c.Data(http.StatusOK, "text/plain; charset=utf-8", []byte(data))
}

func (s *Server) autoinstallEmptyData(c *gin.Context) {
	entry, err := s.store.GetEntryByToken(c.Param("token"))
	if err != nil || !entry.Autoinstall || !entry.Enabled {
		c.String(http.StatusNotFound, "not found")
		return
	}
	c.Header("Cache-Control", "no-store")
	c.Data(http.StatusOK, "text/plain; charset=utf-8", []byte("#cloud-config\n"))
}

func (s *Server) autoinstallMetaData(c *gin.Context) {
	entry, err := s.store.GetEntryByToken(c.Param("token"))
	if err != nil || !entry.Autoinstall || !entry.Enabled {
		c.String(http.StatusNotFound, "not found")
		return
	}
	s.recordEvent(c, "autoinstall", entry.Name)
	c.Header("Cache-Control", "no-store")
	c.Data(http.StatusOK, "text/plain; charset=utf-8", []byte(pxe.RenderAutoinstallMetaData(entry)))
}

var eventSeq atomic.Int64

func (s *Server) recordEventWithArch(c *gin.Context, event, detail, arch string) {
	ip := c.ClientIP()
	mac := ""
	if lease, err := s.store.LeaseByIP(ip); err == nil {
		mac = lease.MAC
	}
	if mac == "" {
		mac = system.MACForIP(ip)
	}
	if arch == "" {
		arch = pxe.NormalizeArch(c.Query("arch"))
	}
	if arch == model.ArchAny {
		arch = ""
	}
	if err := s.store.AddEvent(model.Event{MAC: mac, IP: ip, Arch: arch, Event: event, Detail: detail}); err != nil {
		s.logger.Warn("写入启动记录失败", "error", err)
	}
	if eventSeq.Add(1)%25 == 0 {
		_ = s.store.PruneEvents(1000)
	}
}

func (s *Server) recordEvent(c *gin.Context, event, detail string) {
	s.recordEventWithArch(c, event, detail, "")
}
