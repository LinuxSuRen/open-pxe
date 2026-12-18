package app

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"strconv"
	"syscall"
	"time"

	"github.com/linuxsuren/open-pxe/internal/api"
	"github.com/linuxsuren/open-pxe/internal/auth"
	"github.com/linuxsuren/open-pxe/internal/config"
	"github.com/linuxsuren/open-pxe/internal/image"
	"github.com/linuxsuren/open-pxe/internal/logbuf"
	"github.com/linuxsuren/open-pxe/internal/pxe"
	"github.com/linuxsuren/open-pxe/internal/store"
)

type App struct {
	cfg    config.Config
	logger *slog.Logger
	logs   *logbuf.Buffer
	store  *store.Store
	images *image.Service
	pxe    *pxe.Manager
	http   *http.Server
	port   int
}

func New(cfg config.Config) (*App, error) {
	if err := cfg.EnsureDirs(); err != nil {
		return nil, err
	}
	ring := logbuf.New(600)
	var level slog.Level
	switch cfg.LogLevel {
	case "debug":
		level = slog.LevelDebug
	case "warn":
		level = slog.LevelWarn
	case "error":
		level = slog.LevelError
	default:
		level = slog.LevelInfo
	}
	logger := slog.New(slog.NewTextHandler(io.MultiWriter(os.Stdout, ring), &slog.HandlerOptions{Level: level}))
	st, err := store.Open(filepath.Join(cfg.DataDir, "open-pxe.db"))
	if err != nil {
		return nil, fmt.Errorf("打开数据库失败: %w", err)
	}
	app := &App{cfg: cfg, logger: logger, logs: ring, store: st}
	app.images = image.NewService(st, cfg.DataDir, logger)
	app.images.Recover()
	return app, nil
}

func (a *App) Run(version string) error {
	defer a.store.Close()
	password, created, err := auth.Bootstrap(a.store, a.cfg.DataDir)
	if err != nil {
		a.logger.Warn("初始化管理员失败", "error", err)
	}
	if created {
		block := fmt.Sprintf("\n====================================================\n"+
			" 初始管理员已创建\n"+
			" 账号：admin\n"+
			" 密码：%s\n"+
			" 请立即登录并修改密码；修改后密码文件将自动删除\n"+
			" 密码文件：%s\n"+
			"====================================================\n\n", password, auth.PasswordFilePath(a.cfg.DataDir))
		// Long-running supervisors persist stdout. Never put the credential in
		// journald/container logs: systemd gets it on /dev/console, containers
		// only get a pointer to the 0600 password file.
		switch {
		case isContainer():
			a.logger.Info("初始管理员已创建，请从数据目录读取初始密码", "file", auth.PasswordFilePath(a.cfg.DataDir))
		case os.Getenv("INVOCATION_ID") != "" || os.Getenv("JOURNAL_STREAM") != "":
			console, err := os.OpenFile("/dev/console", os.O_WRONLY, 0)
			if err == nil {
				_, _ = console.WriteString(block)
				_ = console.Close()
			}
			a.logger.Info("初始管理员已创建，密码已写入初始密码文件", "file", auth.PasswordFilePath(a.cfg.DataDir))
		case !stdoutIsTerminal():
			a.logger.Info("初始管理员已创建，请从数据目录读取初始密码", "file", auth.PasswordFilePath(a.cfg.DataDir))
		default:
			fmt.Print(block)
		}
	}

	ln, port, drifted, err := listenWithDrift(a.cfg.Addr, 20)
	if err != nil {
		return err
	}
	a.port = port
	if drifted {
		a.logger.Warn("HTTP 端口被占用，已自动漂移", "from", a.cfg.Addr, "to", ln.Addr().String())
	}
	a.pxe = pxe.NewManager(a.store, a.logger, port)
	settings, err := a.store.Settings()
	if err != nil {
		a.logger.Warn("读取 PXE 设置失败", "error", err)
	} else if settings.Enabled {
		if err := a.pxe.Apply(settings); err != nil {
			a.logger.Error("启动 PXE 服务失败", "error", err)
		}
	}

	handlerServer := api.New(a.cfg, a.store, a.images, a.pxe, a.logger, a.logs, port, version)
	a.http = &http.Server{
		Handler:           handlerServer.Router(),
		ReadHeaderTimeout: 15 * time.Second,
		IdleTimeout:       120 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	go a.periodic(ctx)

	errCh := make(chan error, 1)
	go func() {
		a.logger.Info("HTTP 服务已启动", "address", ln.Addr().String(), "version", version, "data_dir", a.cfg.DataDir)
		if err := a.http.Serve(ln); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
	}()
	a.printURLs(ln.Addr().String())
	if a.cfg.OpenBrowser {
		go a.openBrowser(port)
	}

	select {
	case <-ctx.Done():
	case err := <-errCh:
		a.logger.Error("HTTP 服务异常退出", "error", err)
	}
	a.logger.Info("正在停止服务")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = a.http.Shutdown(shutdownCtx)
	a.pxe.Stop()
	return nil
}

func stdoutIsTerminal() bool {
	info, err := os.Stdout.Stat()
	if err != nil {
		return false
	}
	return info.Mode()&os.ModeCharDevice != 0
}

func isContainer() bool {
	if _, err := os.Stat("/.dockerenv"); err == nil {
		return true
	}
	if _, err := os.Stat("/run/.containerenv"); err == nil {
		return true
	}
	return os.Getenv("KUBERNETES_SERVICE_HOST") != ""
}

func (a *App) periodic(ctx context.Context) {
	ticker := time.NewTicker(5 * time.Minute)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			_ = a.store.CleanupSessions()
			_ = a.store.CleanupLeases()
			_ = a.store.PruneEvents(1000)
		}
	}
}

func (a *App) printURLs(listenAddr string) {
	_, port, _ := net.SplitHostPort(listenAddr)
	fmt.Printf("\nOpenPXE 管理台已就绪：http://127.0.0.1:%s\n", port)
	if settings, err := a.store.Settings(); err == nil && settings.ServerIP != "" {
		fmt.Printf("装机服务地址：http://%s:%s（客户端 PXE 引导使用）\n", settings.ServerIP, port)
	}
	fmt.Println()
}

func (a *App) openBrowser(port int) {
	if os.Getenv("DISPLAY") == "" && os.Getenv("WAYLAND_DISPLAY") == "" {
		return
	}
	url := fmt.Sprintf("http://127.0.0.1:%d", port)
	cmd := exec.Command("xdg-open", url)
	if runtime.GOOS == "darwin" {
		cmd = exec.Command("open", url)
	}
	if err := cmd.Start(); err != nil {
		a.logger.Warn("打开浏览器失败", "error", err)
	}
}

func listenWithDrift(addr string, maxDrift int) (net.Listener, int, bool, error) {
	host, portRaw, err := net.SplitHostPort(addr)
	if err != nil {
		return nil, 0, false, err
	}
	base, err := strconv.Atoi(portRaw)
	if err != nil {
		return nil, 0, false, fmt.Errorf("端口号无效: %w", err)
	}
	for i := 0; i <= maxDrift; i++ {
		port := base + i
		ln, err := net.Listen("tcp", net.JoinHostPort(host, strconv.Itoa(port)))
		if err == nil {
			return ln, port, i > 0, nil
		}
		if !errors.Is(err, syscall.EADDRINUSE) {
			return nil, 0, false, fmt.Errorf("监听 %s 失败: %w", addr, err)
		}
	}
	return nil, 0, false, fmt.Errorf("端口 %d-%d 均被占用，请使用 OPEN_PXE_ADDR 指定其他端口", base, base+maxDrift)
}
