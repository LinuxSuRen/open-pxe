package api

import (
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/linuxsuren/open-pxe/internal/auth"
	"github.com/linuxsuren/open-pxe/internal/model"
	"github.com/linuxsuren/open-pxe/internal/pxe"
)

var hostnameRe = regexp.MustCompile(`^[a-zA-Z0-9]([a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?$`)

func (s *Server) listEntries(c *gin.Context) {
	entries, err := s.store.ListEntries()
	if err != nil {
		s.logger.Error("读取启动项失败", "error", err)
		fail(c, http.StatusInternalServerError, "internal", "读取启动项失败")
		return
	}
	out := make([]entryResponse, 0, len(entries))
	for _, e := range entries {
		out = append(out, entryDTO(e))
	}
	c.JSON(http.StatusOK, listOf(out, len(out)))
}

func (s *Server) createEntry(c *gin.Context) {
	var req entryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, http.StatusBadRequest, "invalid_request", "启动项参数格式不正确")
		return
	}
	entry, err := s.buildEntry(req, nil)
	if err != nil {
		fail(c, http.StatusBadRequest, "invalid_entry", err.Error())
		return
	}
	entry, err = s.store.CreateEntry(entry)
	if err != nil {
		s.logger.Error("创建启动项失败", "error", err)
		fail(c, http.StatusInternalServerError, "internal", "创建启动项失败")
		return
	}
	if entry.IsDefault {
		_ = s.store.ClearDefaultEntries(entry.ID)
	}
	s.logger.Info("创建启动项", "id", entry.ID, "name", entry.Name)
	c.JSON(http.StatusCreated, entryDTO(entry))
}

func (s *Server) updateEntry(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		return
	}
	existing, err := s.store.GetEntry(id)
	if err != nil {
		fail(c, http.StatusNotFound, "not_found", "启动项不存在")
		return
	}
	var req entryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, http.StatusBadRequest, "invalid_request", "启动项参数格式不正确")
		return
	}
	entry, err := s.buildEntry(req, &existing)
	if err != nil {
		fail(c, http.StatusBadRequest, "invalid_entry", err.Error())
		return
	}
	entry.ID = id
	entry.CreatedAt = existing.CreatedAt
	if err := s.store.UpdateEntry(entry); err != nil {
		s.logger.Error("更新启动项失败", "error", err)
		fail(c, http.StatusInternalServerError, "internal", "更新启动项失败")
		return
	}
	if entry.IsDefault {
		_ = s.store.ClearDefaultEntries(entry.ID)
	}
	updated, err := s.store.GetEntry(entry.ID)
	if err != nil {
		updated = entry
	}
	c.JSON(http.StatusOK, entryDTO(updated))
}

func (s *Server) buildEntry(req entryRequest, existing *model.Entry) (model.Entry, error) {
	entry := model.Entry{
		Name:                strings.TrimSpace(req.Name),
		Kind:                strings.TrimSpace(req.Kind),
		ImageID:             req.ImageID,
		KernelURL:           strings.TrimSpace(req.KernelURL),
		InitrdURL:           strings.TrimSpace(req.InitrdURL),
		Cmdline:             strings.TrimSpace(req.Cmdline),
		Arch:                pxe.NormalizeArch(req.Arch),
		Autoinstall:         req.Autoinstall,
		AutoinstallUsername: strings.TrimSpace(req.AutoinstallUsername),
		AutoinstallSSHKey:   strings.TrimSpace(req.AutoinstallSSHKey),
		AutoinstallHostname: strings.TrimSpace(req.AutoinstallHostname),
		AutoinstallMirror:   strings.TrimSpace(req.AutoinstallMirror),
		Enabled:             req.Enabled,
		IsDefault:           req.IsDefault,
	}
	if entry.Name == "" {
		return entry, fmt.Errorf("请填写启动项名称")
	}
	if len([]rune(entry.Name)) > 80 {
		return entry, fmt.Errorf("启动项名称不能超过 80 个字符")
	}
	if len(entry.Cmdline) > 2000 {
		return entry, fmt.Errorf("内核参数不能超过 2000 个字符")
	}
	if entry.Kind == "" {
		entry.Kind = model.EntryKindImage
	}
	if entry.Kind != model.EntryKindImage && entry.Kind != model.EntryKindCustom {
		return entry, fmt.Errorf("启动项类型无效")
	}
	var img *model.Image
	if entry.Kind == model.EntryKindImage {
		if entry.ImageID == nil || *entry.ImageID <= 0 {
			return entry, fmt.Errorf("请选择要启动的镜像")
		}
		found, err := s.store.GetImage(*entry.ImageID)
		if err != nil {
			return entry, fmt.Errorf("选择的镜像不存在")
		}
		if found.Status != model.ImageStatusReady {
			return entry, fmt.Errorf("镜像尚未就绪，请等待解析完成")
		}
		img = &found
		entry.ImageName = found.Name
		if entry.Arch != model.ArchAny && found.Arch != "" && entry.Arch != found.Arch {
			return entry, fmt.Errorf("启动项架构与镜像架构不一致")
		}
	} else {
		if entry.KernelURL == "" {
			return entry, fmt.Errorf("自定义启动项需要填写内核地址")
		}
		entry.ImageID = nil
	}
	if entry.Autoinstall {
		if entry.Kind != model.EntryKindImage || img == nil {
			return entry, fmt.Errorf("自动安装需要关联 Ubuntu 镜像")
		}
		if !strings.EqualFold(img.Distro, "ubuntu") {
			return entry, fmt.Errorf("当前仅 Ubuntu 镜像支持自动安装")
		}
		if entry.AutoinstallUsername == "" {
			entry.AutoinstallUsername = "ubuntu"
		}
		if entry.AutoinstallHostname == "" {
			entry.AutoinstallHostname = "openpxe-node"
		}
		if !hostnameRe.MatchString(entry.AutoinstallHostname) {
			return entry, fmt.Errorf("主机名只能包含字母、数字和短横线，且不能以短横线开头或结尾")
		}
		if !hostnameRe.MatchString(entry.AutoinstallUsername) {
			return entry, fmt.Errorf("安装用户名只能包含字母、数字和短横线")
		}
		if entry.AutoinstallMirror != "" {
			u, err := url.Parse(entry.AutoinstallMirror)
			if err != nil || u.Scheme != "http" && u.Scheme != "https" || u.Host == "" {
				return entry, fmt.Errorf("Ubuntu 软件源必须是有效的 http 或 https URL")
			}
			entry.AutoinstallMirror = strings.TrimRight(entry.AutoinstallMirror, "/") + "/"
		}
		if existing != nil {
			entry.AutoinstallToken = existing.AutoinstallToken
			entry.AutoinstallPasswordHash = existing.AutoinstallPasswordHash
		}
		if strings.TrimSpace(req.AutoinstallPassword) != "" {
			hash, err := auth.HashLinuxPassword(req.AutoinstallPassword)
			if err != nil {
				return entry, err
			}
			entry.AutoinstallPasswordHash = hash
		}
		if entry.AutoinstallPasswordHash == "" {
			return entry, fmt.Errorf("请设置自动安装密码")
		}
		if entry.AutoinstallToken == "" {
			token, err := auth.RandomHex(16)
			if err != nil {
				return entry, err
			}
			entry.AutoinstallToken = token
		}
	} else {
		entry.AutoinstallToken = ""
		entry.AutoinstallPasswordHash = ""
	}
	return entry, nil
}

func (s *Server) deleteEntry(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		return
	}
	if _, err := s.store.GetEntry(id); err != nil {
		fail(c, http.StatusNotFound, "not_found", "启动项不存在")
		return
	}
	if err := s.store.DeleteEntry(id); err != nil {
		s.logger.Error("删除启动项失败", "error", err)
		fail(c, http.StatusInternalServerError, "internal", "删除启动项失败")
		return
	}
	c.Status(http.StatusNoContent)
}

func (s *Server) previewScript(c *gin.Context) {
	settings, err := s.store.Settings()
	if err != nil || settings.ServerIP == "" {
		fail(c, http.StatusBadRequest, "not_configured", "请先完成装机网络设置")
		return
	}
	baseURL := fmt.Sprintf("http://%s:%d", settings.ServerIP, s.httpPort)
	script, err := pxe.RenderScript(s.store, baseURL, c.Query("arch"))
	if err != nil {
		s.logger.Error("生成启动脚本失败", "error", err)
		fail(c, http.StatusInternalServerError, "internal", "生成启动脚本失败")
		return
	}
	c.Data(http.StatusOK, "text/plain; charset=utf-8", []byte(script))
}
