package api

import (
	"errors"
	"io/fs"
	"log/slog"
	"net/http"
	"path"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/linuxsuren/open-pxe/internal/auth"
	"github.com/linuxsuren/open-pxe/internal/config"
	"github.com/linuxsuren/open-pxe/internal/image"
	"github.com/linuxsuren/open-pxe/internal/logbuf"
	"github.com/linuxsuren/open-pxe/internal/pxe"
	"github.com/linuxsuren/open-pxe/internal/store"
	"github.com/linuxsuren/open-pxe/internal/webui"
)

const sessionCookie = "open_pxe_session"

type Server struct {
	cfg       config.Config
	store     *store.Store
	images    *image.Service
	pxe       *pxe.Manager
	logger    *slog.Logger
	logs      *logbuf.Buffer
	httpPort  int
	version   string
	startedAt time.Time
	limiter   *auth.Limiter
	web       fs.FS
}

func New(cfg config.Config, st *store.Store, images *image.Service, manager *pxe.Manager,
	logger *slog.Logger, logs *logbuf.Buffer, httpPort int, version string) *Server {
	web, _ := webui.FS()
	return &Server{
		cfg: cfg, store: st, images: images, pxe: manager, logger: logger, logs: logs,
		httpPort: httpPort, version: version, startedAt: time.Now(),
		limiter: auth.NewLimiter(8, 5*time.Minute), web: web,
	}
}

func (s *Server) Router() *gin.Engine {
	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	r.Use(gin.Recovery())
	r.Use(func(c *gin.Context) {
		c.Header("X-Content-Type-Options", "nosniff")
		c.Header("X-Frame-Options", "DENY")
		c.Header("Referrer-Policy", "same-origin")
		c.Next()
	})
	_ = r.SetTrustedProxies(nil)

	r.GET("/healthz", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	// Public PXE endpoints.
	r.GET("/boot.ipxe", s.bootScript)
	r.GET("/boot/images/:id/kernel", s.bootImageFile("kernel"))
	r.GET("/boot/images/:id/initrd", s.bootImageFile("initrd"))
	r.GET("/files/isos/:id", s.isoFile)
	r.GET("/files/isos/:id/:name", s.isoFile)
	r.HEAD("/files/isos/:id", s.isoFile)
	r.HEAD("/files/isos/:id/:name", s.isoFile)
	r.GET("/repo/:id/*path", s.isoRepoFile)
	r.HEAD("/repo/:id/*path", s.isoRepoFile)
	r.HEAD("/boot/images/:id/kernel", s.bootImageFile("kernel"))
	r.HEAD("/boot/images/:id/initrd", s.bootImageFile("initrd"))
	r.HEAD("/boot.ipxe", s.bootScript)
	r.GET("/api/v1/boot/autoinstall/:token/user-data", s.autoinstallUserData)
	r.GET("/api/v1/boot/autoinstall/:token/meta-data", s.autoinstallMetaData)
	r.GET("/api/v1/boot/autoinstall/:token/vendor-data", s.autoinstallEmptyData)
	r.GET("/api/v1/boot/autoinstall/:token/network-config", s.autoinstallEmptyData)

	api := r.Group("/api/v1")
	api.POST("/auth/login", s.login)
	authed := api.Group("")
	authed.Use(s.requireAuth)
	{
		authed.GET("/auth/me", s.me)
		authed.POST("/auth/logout", s.logout)
		authed.POST("/auth/change-password", s.changePassword)

		authed.GET("/overview", s.overview)
		authed.GET("/status", s.status)
		authed.GET("/system/interfaces", s.interfaces)
		authed.GET("/settings", s.getSettings)
		authed.PUT("/settings", s.updateSettings)
		authed.GET("/logs", s.serviceLogs)

		authed.GET("/images", s.listImages)
		authed.POST("/images/upload", s.uploadImage)
		authed.POST("/images/import-url", s.importImageURL)
		authed.POST("/images/import-path", s.importImagePath)
		authed.POST("/images/:id/reparse", s.reparseImage)
		authed.DELETE("/images/:id", s.deleteImage)

		authed.GET("/entries", s.listEntries)
		authed.POST("/entries", s.createEntry)
		authed.PUT("/entries/:id", s.updateEntry)
		authed.DELETE("/entries/:id", s.deleteEntry)
		authed.GET("/boot/preview", s.previewScript)

		authed.GET("/hosts", s.listHosts)
		authed.POST("/hosts", s.createHost)
		authed.PUT("/hosts/:id", s.updateHost)
		authed.DELETE("/hosts/:id", s.deleteHost)
		authed.GET("/leases", s.listLeases)

		authed.GET("/events", s.listEvents)
	}

	r.NoRoute(s.serveSPA)
	return r
}

func (s *Server) requireAuth(c *gin.Context) {
	token, err := c.Cookie(sessionCookie)
	if err != nil || token == "" {
		fail(c, http.StatusUnauthorized, "unauthorized", "请先登录")
		return
	}
	user, err := s.store.SessionUser(auth.HashToken(token))
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			fail(c, http.StatusUnauthorized, "unauthorized", "登录已过期，请重新登录")
		} else {
			s.logger.Error("读取会话失败", "error", err)
			fail(c, http.StatusInternalServerError, "internal", "服务内部错误，请稍后重试")
		}
		return
	}
	if user.MustChangePassword {
		switch c.Request.URL.Path {
		case "/api/v1/auth/me", "/api/v1/auth/logout", "/api/v1/auth/change-password":
		default:
			fail(c, http.StatusForbidden, "password_change_required", "请先修改初始管理员密码")
			return
		}
	}
	c.Set("user", user)
	c.Set("session_token", token)
	c.Next()
}

func (s *Server) serveSPA(c *gin.Context) {
	p := c.Request.URL.Path
	if strings.HasPrefix(p, "/api/") || p == "/api" || strings.HasPrefix(p, "/boot/") ||
		p == "/boot.ipxe" || strings.HasPrefix(p, "/files/") {
		fail(c, http.StatusNotFound, "not_found", "资源不存在")
		return
	}
	if s.web == nil {
		c.Data(http.StatusOK, "text/html; charset=utf-8", []byte("OpenPXE 前端尚未构建，请运行 make build"))
		return
	}
	name := strings.TrimPrefix(path.Clean(p), "/")
	if name == "" || name == "." {
		name = "index.html"
	}
	data, err := fs.ReadFile(s.web, name)
	if err != nil || strings.HasSuffix(name, "/") {
		name = "index.html"
		data, err = fs.ReadFile(s.web, name)
		if err != nil {
			c.Data(http.StatusOK, "text/html; charset=utf-8", []byte("OpenPXE 前端尚未构建，请运行 make build"))
			return
		}
	}
	ctype := mimeType(name)
	if strings.HasPrefix(name, "assets/") {
		c.Header("Cache-Control", "public, max-age=31536000, immutable")
	} else {
		c.Header("Cache-Control", "no-store")
	}
	c.Data(http.StatusOK, ctype, data)
}

func mimeType(name string) string {
	switch path.Ext(name) {
	case ".html":
		return "text/html; charset=utf-8"
	case ".js":
		return "text/javascript; charset=utf-8"
	case ".css":
		return "text/css; charset=utf-8"
	case ".svg":
		return "image/svg+xml"
	case ".png":
		return "image/png"
	case ".ico":
		return "image/x-icon"
	case ".json":
		return "application/json"
	case ".woff2":
		return "font/woff2"
	default:
		return "application/octet-stream"
	}
}

func fail(c *gin.Context, status int, code, message string) {
	c.AbortWithStatusJSON(status, gin.H{"error": message, "code": code})
}
