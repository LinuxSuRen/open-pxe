#!/usr/bin/env bash
# 安装 OpenPXE 为 systemd 服务。以 root 运行：sudo ./scripts/install.sh
set -euo pipefail

if [ "$(id -u)" -ne 0 ]; then
  echo "请使用 root 运行：sudo $0" >&2
  exit 1
fi

root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
binary="${OPEN_PXE_BINARY:-}"
if [ -z "$binary" ]; then
  case "$(uname -m)" in
    aarch64|arm64) binary="$root/bin/open-pxe-arm64" ;;
    x86_64|amd64) binary="$root/bin/open-pxe" ;;
    *) echo "不支持的架构：$(uname -m)" >&2; exit 1 ;;
  esac
fi
if [ ! -x "$binary" ]; then
  echo "找不到可执行文件：$binary" >&2
  echo "请先运行 make build（或 make build-arm64），或通过 OPEN_PXE_BINARY 指定二进制路径。" >&2
  exit 1
fi

install -d -m 0755 /opt/open-pxe
install -d -m 0700 /var/lib/open-pxe
install -m 0755 "$binary" /opt/open-pxe/open-pxe
install -d -m 0755 /etc/open-pxe
if [ ! -f /etc/open-pxe/open-pxe.env ]; then
  cat >/etc/open-pxe/open-pxe.env <<'EOF'
# OpenPXE 服务环境变量（可按需修改后 systemctl restart open-pxe）
OPEN_PXE_ADDR=:8088
OPEN_PXE_DATA_DIR=/var/lib/open-pxe
OPEN_PXE_OPEN_BROWSER=off
OPEN_PXE_LOG_LEVEL=info
EOF
  chmod 0644 /etc/open-pxe/open-pxe.env
fi
install -m 0644 "$root/deploy/open-pxe.service" /etc/systemd/system/open-pxe.service
systemctl daemon-reload
systemctl enable open-pxe
systemctl restart open-pxe

echo
echo "OpenPXE 已安装并启动。"
echo "  查看状态：systemctl status open-pxe --no-pager"
echo "  查看日志：journalctl -u open-pxe -f"
echo "  数据目录：/var/lib/open-pxe"
if [ -f /var/lib/open-pxe/initial-admin-password ]; then
  echo "  初始管理员密码：sudo cat /var/lib/open-pxe/initial-admin-password"
  echo "  首次登录后请立即修改密码；修改成功会删除该文件。"
fi
echo "  管理台默认监听：http://<服务器IP>:8088"
echo
