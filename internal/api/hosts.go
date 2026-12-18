package api

import (
	"fmt"
	"net"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/linuxsuren/open-pxe/internal/model"
)

func (s *Server) listHosts(c *gin.Context) {
	hosts, err := s.store.ListHosts()
	if err != nil {
		s.logger.Error("读取主机列表失败", "error", err)
		fail(c, http.StatusInternalServerError, "internal", "读取主机列表失败")
		return
	}
	c.JSON(http.StatusOK, listOf(hosts, len(hosts)))
}

func (s *Server) createHost(c *gin.Context) {
	var req hostRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, http.StatusBadRequest, "invalid_request", "主机参数格式不正确")
		return
	}
	host, err := s.buildHost(req)
	if err != nil {
		fail(c, http.StatusBadRequest, "invalid_host", err.Error())
		return
	}
	host, err = s.store.CreateHost(host)
	if err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "unique") {
			fail(c, http.StatusConflict, "duplicate_mac", "该 MAC 地址已经绑定过主机")
			return
		}
		s.logger.Error("创建主机失败", "error", err)
		fail(c, http.StatusInternalServerError, "internal", "创建主机失败")
		return
	}
	s.logger.Info("绑定主机", "id", host.ID, "mac", host.MAC)
	c.JSON(http.StatusCreated, host)
}

func (s *Server) updateHost(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		return
	}
	existing, err := s.store.GetHost(id)
	if err != nil {
		fail(c, http.StatusNotFound, "not_found", "主机不存在")
		return
	}
	var req hostRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, http.StatusBadRequest, "invalid_request", "主机参数格式不正确")
		return
	}
	host, err := s.buildHost(req)
	if err != nil {
		fail(c, http.StatusBadRequest, "invalid_host", err.Error())
		return
	}
	host.ID = id
	host.CreatedAt = existing.CreatedAt
	if err := s.store.UpdateHost(host); err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "unique") {
			fail(c, http.StatusConflict, "duplicate_mac", "该 MAC 地址已经绑定过主机")
			return
		}
		s.logger.Error("更新主机失败", "error", err)
		fail(c, http.StatusInternalServerError, "internal", "更新主机失败")
		return
	}
	updated, err := s.store.GetHost(id)
	if err == nil {
		host = updated
	}
	c.JSON(http.StatusOK, host)
}

func (s *Server) buildHost(req hostRequest) (model.Host, error) {
	host := model.Host{
		Name:    strings.TrimSpace(req.Name),
		IP:      strings.TrimSpace(req.IP),
		Note:    strings.TrimSpace(req.Note),
		Enabled: req.Enabled,
		EntryID: req.EntryID,
	}
	mac, err := normalizeMAC(req.MAC)
	if err != nil {
		return host, err
	}
	host.MAC = mac
	if host.Name == "" {
		host.Name = "openpxe-" + strings.ReplaceAll(mac, ":", "")
	}
	if len([]rune(host.Name)) > 60 {
		return host, fmt.Errorf("主机名不能超过 60 个字符")
	}
	if host.EntryID != nil {
		if _, err := s.store.GetEntry(*host.EntryID); err != nil {
			return host, fmt.Errorf("选择的启动项不存在")
		}
	}
	if host.IP != "" {
		ip := net.ParseIP(host.IP)
		if ip == nil || ip.To4() == nil {
			return host, fmt.Errorf("保留 IP 地址格式不正确")
		}
		host.IP = ip.To4().String()
	}
	return host, nil
}

func (s *Server) deleteHost(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		return
	}
	if _, err := s.store.GetHost(id); err != nil {
		fail(c, http.StatusNotFound, "not_found", "主机不存在")
		return
	}
	if err := s.store.DeleteHost(id); err != nil {
		s.logger.Error("删除主机失败", "error", err)
		fail(c, http.StatusInternalServerError, "internal", "删除主机失败")
		return
	}
	c.Status(http.StatusNoContent)
}

func (s *Server) listLeases(c *gin.Context) {
	leases, err := s.store.ListLeases()
	if err != nil {
		s.logger.Error("读取租约失败", "error", err)
		fail(c, http.StatusInternalServerError, "internal", "读取租约失败")
		return
	}
	c.JSON(http.StatusOK, listOf(leases, len(leases)))
}

func (s *Server) listEvents(c *gin.Context) {
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "100"))
	if limit <= 0 {
		limit = 100
	}
	if limit > 500 {
		limit = 500
	}
	events, err := s.store.ListEvents(limit)
	if err != nil {
		s.logger.Error("读取启动记录失败", "error", err)
		fail(c, http.StatusInternalServerError, "internal", "读取启动记录失败")
		return
	}
	c.JSON(http.StatusOK, listOf(events, len(events)))
}
