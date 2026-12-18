#!/usr/bin/env bash
# 同时启动前后端：后端健康检查通过后再起前端；Ctrl-C 时清理全部子进程。
set -euo pipefail

root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
backend_port="${BACKEND_PORT:-8080}"
frontend_port="${FRONTEND_PORT:-5173}"
health_path="${HEALTH_PATH:-/healthz}"
backend_url="http://127.0.0.1:${backend_port}"
log_dir="$root/.dev"
mkdir -p "$log_dir/data"

if ! command -v go >/dev/null 2>&1; then
  echo "未找到 go，请先安装 Go 1.27 或更高版本" >&2
  exit 1
fi
if ! command -v pnpm >/dev/null 2>&1; then
  echo "未找到 pnpm，请先安装 pnpm 或运行 make install" >&2
  exit 1
fi
if [ ! -d "$root/web/node_modules" ]; then
  echo "前端依赖未安装：请先运行 make install" >&2
  exit 1
fi

pids=()
cleanup() {
  for pid in "${pids[@]:-}"; do
    kill "$pid" 2>/dev/null || true
  done
  wait 2>/dev/null || true
}
trap cleanup EXIT INT TERM

echo "启动后端 :${backend_port}（日志 $log_dir/backend.log）"
(
  cd "$root"
  exec env \
    OPEN_PXE_ADDR="127.0.0.1:${backend_port}" \
    OPEN_PXE_DATA_DIR="$log_dir/data" \
    OPEN_PXE_PORT_DRIFT=off \
    OPEN_PXE_OPEN_BROWSER=off \
    go run ./cmd/open-pxe
) >"$log_dir/backend.log" 2>&1 &
pids+=("$!")

ready=""
for _ in $(seq 1 120); do
  if curl -fsS "${backend_url}${health_path}" >/dev/null 2>&1; then
    ready=1
    break
  fi
  sleep 0.25
done
if [ -z "$ready" ]; then
  echo "后端在 30s 内未就绪，日志末尾：" >&2
  tail -n 60 "$log_dir/backend.log" >&2 || true
  exit 1
fi

echo "启动前端 :${frontend_port}（/api -> ${backend_url}）"
(
  cd "$root/web"
  exec env BACKEND_URL="$backend_url" FRONTEND_PORT="$frontend_port" pnpm dev --port "$frontend_port"
) >"$log_dir/frontend.log" 2>&1 &
pids+=("$!")

echo
echo "OpenPXE 开发环境已就绪：http://127.0.0.1:${frontend_port}"
echo "后端日志：$log_dir/backend.log"
echo "前端日志：$log_dir/frontend.log"
echo "按 Ctrl-C 停止前后端。"
echo

wait
