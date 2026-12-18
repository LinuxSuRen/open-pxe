package pxe

import (
	"bytes"
	"fmt"
	"io"
	"log/slog"
	"net"
	"path"
	"strings"
	"sync"
	"time"

	"github.com/pin/tftp/v3"
)

type TFTPServer struct {
	cfg    Config
	logger *slog.Logger
	conn   *net.UDPConn
	srv    *tftp.Server
	mu     sync.Mutex
	done   chan struct{}
}

func NewTFTPServer(cfg Config, logger *slog.Logger) *TFTPServer {
	return &TFTPServer{cfg: cfg, logger: logger, done: make(chan struct{})}
}

func (t *TFTPServer) Start() error {
	addr := &net.UDPAddr{IP: t.cfg.ServerIP, Port: 69}
	conn, err := net.ListenUDP("udp4", addr)
	if err != nil {
		return fmt.Errorf("监听 TFTP 端口失败: %w", err)
	}
	srv := tftp.NewServer(t.handle, nil)
	srv.SetTimeout(5 * time.Second)
	srv.SetRetries(8)
	t.mu.Lock()
	t.conn = conn
	t.srv = srv
	t.done = make(chan struct{})
	t.mu.Unlock()
	go func() {
		defer close(t.done)
		if err := srv.Serve(conn); err != nil && !strings.Contains(err.Error(), "closed") {
			t.logger.Warn("TFTP 服务退出", "error", err)
		}
	}()
	t.logger.Info("TFTP 服务已启动", "address", addr.String(), "files", BootFiles())
	return nil
}

func (t *TFTPServer) Stop() {
	t.mu.Lock()
	srv, conn, done := t.srv, t.conn, t.done
	t.srv, t.conn = nil, nil
	t.mu.Unlock()
	if srv != nil {
		srv.Shutdown()
	}
	if conn != nil {
		_ = conn.Close()
	}
	if done != nil {
		select {
		case <-done:
		case <-time.After(2 * time.Second):
		}
	}
}

func (t *TFTPServer) handle(filename string, rf io.ReaderFrom) error {
	name := strings.TrimPrefix(path.Clean("/"+filename), "/")
	if strings.Contains(name, "/") {
		t.logger.Warn("拒绝非法 TFTP 请求", "file", filename)
		return fmt.Errorf("file not found")
	}
	data, err := readBootAsset(name)
	if err != nil {
		t.logger.Debug("TFTP 请求的文件不存在", "file", filename)
		return fmt.Errorf("file not found")
	}
	n, err := rf.ReadFrom(bytes.NewReader(data))
	if err != nil {
		if !strings.Contains(err.Error(), "User aborted") {
			t.logger.Warn("TFTP 传输失败", "file", name, "error", err)
		}
		return err
	}
	t.logger.Info("TFTP 已发送引导文件", "file", name, "bytes", n)
	return nil
}
