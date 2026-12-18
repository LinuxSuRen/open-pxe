package api

import (
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"path"
	"strings"

	"github.com/diskfs/go-diskfs"
	"github.com/gin-gonic/gin"
)

// isoRepoFile exposes the apt repository embedded in an imported ISO. Ubuntu
// live-server ISOs contain dists/ and pool/, so autoinstall can use the ISO as
// its package source and work without internet access.
func (s *Server) isoRepoFile(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		return
	}
	img, err := s.store.GetImage(id)
	if err != nil {
		c.Status(http.StatusNotFound)
		return
	}
	name := strings.TrimPrefix(path.Clean("/"+c.Param("path")), "/")
	if name == "" || name == "." {
		c.Status(http.StatusNotFound)
		return
	}
	disk, err := diskfs.Open(img.ISOPath, diskfs.WithOpenMode(diskfs.ReadOnly))
	if err != nil {
		s.logger.Warn("打开 ISO 仓库失败", "image", img.Name, "error", err)
		c.Status(http.StatusNotFound)
		return
	}
	defer disk.Close()
	fsys, err := disk.GetFilesystem(0)
	if err != nil {
		s.logger.Warn("读取 ISO 仓库失败", "image", img.Name, "error", err)
		c.Status(http.StatusNotFound)
		return
	}
	defer fsys.Close()
	info, err := fs.Stat(fsys, name)
	if err != nil || info.IsDir() {
		c.Status(http.StatusNotFound)
		return
	}
	file, err := fsys.OpenFile(name, 0)
	if err != nil {
		c.Status(http.StatusNotFound)
		return
	}
	defer file.Close()
	c.Header("Content-Type", repoContentType(name))
	c.Header("Content-Length", fmt.Sprintf("%d", info.Size()))
	if strings.Contains(name, "/dists/") {
		c.Header("Cache-Control", "public, max-age=300")
	}
	if c.Request.Method == http.MethodHead {
		c.Status(http.StatusOK)
		return
	}
	c.Status(http.StatusOK)
	if _, err := io.Copy(c.Writer, file); err != nil {
		s.logger.Debug("发送 ISO 仓库文件中断", "file", name, "error", err)
	}
}

func repoContentType(name string) string {
	switch {
	case strings.HasSuffix(name, ".gz"):
		return "application/gzip"
	case strings.HasSuffix(name, ".xz"):
		return "application/x-xz"
	case strings.HasSuffix(name, ".deb"):
		return "application/vnd.debian.binary-package"
	case strings.HasSuffix(name, "Release") || strings.HasSuffix(name, ".gpg"):
		return "text/plain; charset=utf-8"
	default:
		return "application/octet-stream"
	}
}
