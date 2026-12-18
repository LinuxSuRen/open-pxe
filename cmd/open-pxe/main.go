package main

import (
	"fmt"
	"os"
	"runtime"

	"github.com/linuxsuren/open-pxe/internal/app"
	"github.com/linuxsuren/open-pxe/internal/config"
)

var (
	version = "dev"
	commit  = "unknown"
	date    = "unknown"
)

func main() {
	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "version", "--version", "-version", "-v":
			fmt.Printf("open-pxe version %s (commit %s, built %s, %s/%s, %s)\n",
				version, commit, date, runtime.GOOS, runtime.GOARCH, runtime.Version())
			return
		case "help", "--help", "-h":
			fmt.Println("OpenPXE - 傻瓜式网络装机服务")
			fmt.Println("\n用法:")
			fmt.Println("  open-pxe            启动服务")
			fmt.Println("  open-pxe version    查看版本")
			fmt.Println("\n环境变量:")
			fmt.Println("  OPEN_PXE_ADDR            监听地址，默认 :8088")
			fmt.Println("  OPEN_PXE_DATA_DIR        数据目录，默认 /var/lib/open-pxe")
			fmt.Println("  OPEN_PXE_PORT_DRIFT      HTTP 端口占用时是否漂移，默认 on")
			fmt.Println("  OPEN_PXE_OPEN_BROWSER    启动后自动打开浏览器，默认 on")
			fmt.Println("  OPEN_PXE_LOG_LEVEL       日志级别 debug/info/warn/error")
			return
		}
	}
	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintln(os.Stderr, "open-pxe:", err)
		os.Exit(1)
	}
	application, err := app.New(cfg)
	if err != nil {
		fmt.Fprintln(os.Stderr, "open-pxe:", err)
		os.Exit(1)
	}
	if err := application.Run(version); err != nil {
		fmt.Fprintln(os.Stderr, "open-pxe:", err)
		os.Exit(1)
	}
}
