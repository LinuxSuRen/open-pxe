package api

import (
	"errors"
	"io"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/linuxsuren/open-pxe/internal/auth"
)

const maxISOUpload = int64(32) << 30

func (s *Server) listImages(c *gin.Context) {
	images, err := s.store.ListImages()
	if err != nil {
		s.logger.Error("读取镜像列表失败", "error", err)
		fail(c, http.StatusInternalServerError, "internal", "读取镜像列表失败")
		return
	}
	c.JSON(http.StatusOK, listOf(images, len(images)))
}

func (s *Server) uploadImage(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxISOUpload)
	reader, err := c.Request.MultipartReader()
	if err != nil {
		fail(c, http.StatusBadRequest, "invalid_request", "请通过表单上传 ISO 文件")
		return
	}
	maxReached := false
	var savedPath, savedName string
	var savedSize int64
	for {
		part, err := reader.NextPart()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			if strings.Contains(err.Error(), "request body too large") {
				maxReached = true
			}
			break
		}
		if part.FormName() != "file" {
			part.Close()
			continue
		}
		name := path.Base(strings.ReplaceAll(part.FileName(), "\\", "/"))
		if name == "" || name == "." {
			name = "upload.iso"
		}
		random, err := auth.RandomHex(8)
		if err != nil {
			part.Close()
			fail(c, http.StatusInternalServerError, "internal", "服务内部错误")
			return
		}
		tmp := filepath.Join(s.cfg.DataDir, "isos", "upload-"+random+".tmp")
		out, err := os.OpenFile(tmp, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
		if err != nil {
			part.Close()
			s.logger.Error("创建上传临时文件失败", "error", err)
			fail(c, http.StatusInternalServerError, "internal", "无法保存上传文件")
			return
		}
		size, copyErr := io.Copy(out, part)
		closeErr := out.Close()
		part.Close()
		if copyErr != nil || closeErr != nil {
			_ = os.Remove(tmp)
			if strings.Contains(copyErr.Error(), "request body too large") {
				maxReached = true
				break
			}
			s.logger.Warn("接收上传文件失败", "error", copyErr)
			fail(c, http.StatusBadRequest, "upload_failed", "上传中断，请重试")
			return
		}
		savedPath, savedName, savedSize = tmp, name, size
		break
	}
	if maxReached {
		fail(c, http.StatusRequestEntityTooLarge, "too_large", "ISO 文件超过 32GB 限制")
		return
	}
	if savedPath == "" {
		fail(c, http.StatusBadRequest, "missing_file", "没有找到要上传的 ISO 文件")
		return
	}
	if savedSize == 0 {
		_ = os.Remove(savedPath)
		fail(c, http.StatusBadRequest, "empty_file", "上传的文件为空")
		return
	}
	img, err := s.images.ImportUploadedFile(savedPath, savedName, savedSize)
	if err != nil {
		s.logger.Error("导入上传镜像失败", "error", err)
		fail(c, http.StatusInternalServerError, "import_failed", "创建镜像记录失败")
		return
	}
	s.logger.Info("收到上传镜像", "image", img.Name, "bytes", savedSize)
	c.JSON(http.StatusAccepted, img)
}

type importURLRequest struct {
	URL string `json:"url"`
}

func (s *Server) importImageURL(c *gin.Context) {
	var req importURLRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, http.StatusBadRequest, "invalid_request", "请输入 ISO 下载地址")
		return
	}
	img, err := s.images.ImportURL(req.URL)
	if err != nil {
		fail(c, http.StatusBadRequest, "invalid_url", err.Error())
		return
	}
	s.logger.Info("开始下载镜像", "image", img.Name, "url", req.URL)
	c.JSON(http.StatusAccepted, img)
}

type importPathRequest struct {
	Path string `json:"path"`
}

func (s *Server) importImagePath(c *gin.Context) {
	var req importPathRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, http.StatusBadRequest, "invalid_request", "请输入服务器上的 ISO 路径")
		return
	}
	img, err := s.images.ImportPath(req.Path)
	if err != nil {
		fail(c, http.StatusBadRequest, "invalid_path", err.Error())
		return
	}
	c.JSON(http.StatusAccepted, img)
}

func (s *Server) reparseImage(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		return
	}
	img, err := s.images.Reparse(id)
	if err != nil {
		fail(c, http.StatusBadRequest, "reparse_failed", err.Error())
		return
	}
	c.JSON(http.StatusAccepted, img)
}

func (s *Server) deleteImage(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		return
	}
	if err := s.images.Delete(id); err != nil {
		fail(c, http.StatusConflict, "delete_failed", err.Error())
		return
	}
	c.Status(http.StatusNoContent)
}

func pathID(c *gin.Context) (int64, bool) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		fail(c, http.StatusBadRequest, "invalid_id", "无效的记录编号")
		return 0, false
	}
	return id, true
}
