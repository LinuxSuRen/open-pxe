package image

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/linuxsuren/open-pxe/internal/auth"
	"github.com/linuxsuren/open-pxe/internal/model"
	"github.com/linuxsuren/open-pxe/internal/store"
)

type Service struct {
	st      *store.Store
	dataDir string
	logger  *slog.Logger
	sem     chan struct{}
	client  *http.Client
	mu      sync.Mutex
}

func NewService(st *store.Store, dataDir string, logger *slog.Logger) *Service {
	return &Service{
		st: st, dataDir: dataDir, logger: logger,
		sem:    make(chan struct{}, 2),
		client: &http.Client{Transport: http.DefaultTransport},
	}
}

func (s *Service) ImportURL(rawURL string) (model.Image, error) {
	u, err := url.Parse(strings.TrimSpace(rawURL))
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return model.Image{}, fmt.Errorf("镜像下载地址必须是有效的 http 或 https URL")
	}
	name := isoBasename(u.Path)
	if name == "" || name == "." || name == "/" {
		name = "download.iso"
	}
	random, err := auth.RandomHex(8)
	if err != nil {
		return model.Image{}, err
	}
	path := filepath.Join(s.dataDir, "isos", random+".iso")
	img, err := s.st.CreateImage(model.Image{
		Name: name, ISOName: name, ISOPath: path, Status: model.ImageStatusImporting,
	})
	if err != nil {
		return model.Image{}, err
	}
	go s.download(img, rawURL)
	return img, nil
}

func (s *Service) ImportPath(rawPath string) (model.Image, error) {
	p := strings.TrimSpace(rawPath)
	if p == "" {
		return model.Image{}, fmt.Errorf("请输入服务器上的 ISO 文件路径")
	}
	info, err := os.Stat(p)
	if err != nil || info.IsDir() {
		return model.Image{}, fmt.Errorf("ISO 文件不存在或不可读")
	}
	player := model.Image{
		Name: isoBasename(p), ISOName: isoBasename(p), ISOPath: p,
		ISOSize: info.Size(), Status: model.ImageStatusParsing,
	}
	img, err := s.st.CreateImage(player)
	if err != nil {
		return model.Image{}, err
	}
	go s.parse(img.ID)
	return img, nil
}

func (s *Service) ImportUploadedFile(tempPath, filename string, size int64) (model.Image, error) {
	if filename == "" {
		filename = "upload.iso"
	}
	random, err := auth.RandomHex(8)
	if err != nil {
		return model.Image{}, err
	}
	dst := filepath.Join(s.dataDir, "isos", random+".iso")
	if err := os.Rename(tempPath, dst); err != nil {
		// The temporary file may be on another filesystem.
		if err := copyFile(tempPath, dst); err != nil {
			return model.Image{}, fmt.Errorf("保存上传文件失败")
		}
		_ = os.Remove(tempPath)
	}
	img, err := s.st.CreateImage(model.Image{
		Name: filename, ISOName: filename, ISOPath: dst, ISOSize: size,
		Status: model.ImageStatusParsing,
	})
	if err != nil {
		_ = os.Remove(dst)
		return model.Image{}, err
	}
	go s.parse(img.ID)
	return img, nil
}

func (s *Service) Recover() {
	images, err := s.st.ListImages()
	if err != nil {
		return
	}
	for _, img := range images {
		_ = os.Remove(img.ISOPath + ".part")
		if img.Status == model.ImageStatusImporting || img.Status == model.ImageStatusParsing {
			img.Status = model.ImageStatusFailed
			img.Error = "服务重启导致导入中断，请重新导入或重新解析"
			_ = s.st.UpdateImage(img)
		}
	}
}

func (s *Service) Reparse(id int64) (model.Image, error) {
	img, err := s.st.GetImage(id)
	if err != nil {
		return img, err
	}
	if _, err := os.Stat(img.ISOPath); err != nil {
		return img, fmt.Errorf("ISO 文件已不存在")
	}
	img.Status = model.ImageStatusParsing
	img.Error = ""
	if err := s.st.UpdateImage(img); err != nil {
		return img, err
	}
	go s.parse(id)
	return img, nil
}

func (s *Service) Delete(id int64) error {
	img, err := s.st.GetImage(id)
	if err != nil {
		return err
	}
	n, err := s.st.CountEntriesByImage(id)
	if err != nil {
		return err
	}
	if n > 0 {
		return fmt.Errorf("仍有启动项使用该镜像，请先删除相关启动项")
	}
	if err := s.st.DeleteImage(id); err != nil {
		return err
	}
	_ = os.RemoveAll(filepath.Join(s.dataDir, "images", fmt.Sprintf("%d", id)))
	if strings.HasPrefix(img.ISOPath, filepath.Join(s.dataDir, "isos")+string(os.PathSeparator)) {
		for _, file := range []string{img.ISOPath, img.ISOPath + ".part"} {
			if err := os.Remove(file); err != nil && !os.IsNotExist(err) {
				s.logger.Warn("删除 ISO 文件失败", "path", file, "error", err)
			}
		}
	}
	return nil
}

func (s *Service) download(img model.Image, rawURL string) {
	s.sem <- struct{}{}
	defer func() { <-s.sem }()
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Hour)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		s.fail(img.ID, "下载地址无效")
		return
	}
	req.Header.Set("User-Agent", "open-pxe/0.x")
	resp, err := s.client.Do(req)
	if err != nil {
		s.logger.Warn("镜像下载失败", "url", rawURL, "error", err)
		s.fail(img.ID, "下载镜像失败，请检查地址或服务器网络")
		return
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		s.logger.Warn("镜像下载响应异常", "url", rawURL, "status", resp.StatusCode)
		s.fail(img.ID, fmt.Sprintf("下载镜像失败，远端返回状态码 %d", resp.StatusCode))
		return
	}
	tmp := img.ISOPath + ".part"
	out, err := os.OpenFile(tmp, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o644)
	if err != nil {
		s.fail(img.ID, "无法写入镜像文件")
		return
	}
	size, err := io.Copy(out, resp.Body)
	closeErr := out.Close()
	if err != nil || closeErr != nil {
		_ = os.Remove(tmp)
		s.logger.Warn("镜像下载写入失败", "url", rawURL, "error", err)
		s.fail(img.ID, "下载镜像中断，请重试")
		return
	}
	if err := os.Rename(tmp, img.ISOPath); err != nil {
		_ = os.Remove(tmp)
		s.fail(img.ID, "保存镜像文件失败")
		return
	}
	current, err := s.st.GetImage(img.ID)
	if err != nil {
		return
	}
	current.ISOSize = size
	current.Status = model.ImageStatusParsing
	if err := s.st.UpdateImage(current); err != nil {
		return
	}
	s.logger.Info("镜像下载完成", "image", current.Name, "bytes", size)
	s.parse(img.ID)
}

func (s *Service) fail(id int64, message string) {
	img, err := s.st.GetImage(id)
	if err != nil {
		return
	}
	img.Status = model.ImageStatusFailed
	img.Error = message
	_ = s.st.UpdateImage(img)
}

func (s *Service) parse(id int64) {
	s.sem <- struct{}{}
	defer func() { <-s.sem }()
	img, err := s.st.GetImage(id)
	if err != nil {
		return
	}
	dest := filepath.Join(s.dataDir, "images", fmt.Sprintf("%d", id))
	details, err := extractISO(img.ISOPath, dest)
	if err != nil {
		s.logger.Warn("解析镜像失败", "image", img.Name, "error", err)
		img.Status = model.ImageStatusFailed
		img.Error = "解析镜像失败，请确认文件完整且包含可 PXE 安装的内核"
		_ = s.st.UpdateImage(img)
		return
	}
	if details.Version != "" {
		img.Version = details.Version
	}
	img.Distro = details.Distro
	img.Arch = details.Arch
	img.Status = model.ImageStatusReady
	img.Error = ""
	img.KernelPath = filepath.Join(dest, "kernel")
	img.InitrdPath = filepath.Join(dest, "initrd")
	if info, err := os.Stat(img.ISOPath); err == nil {
		img.ISOSize = info.Size()
	}
	if err := s.st.UpdateImage(img); err != nil {
		s.logger.Warn("保存镜像信息失败", "image", img.Name, "error", err)
		return
	}
	s.logger.Info("镜像解析完成", "image", img.Name, "distro", img.Distro, "version", img.Version, "arch", img.Arch)
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		_ = os.Remove(dst)
		return err
	}
	return out.Close()
}
