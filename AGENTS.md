# AGENTS.md

OpenPXE 是一个傻瓜式的 PXE 网络装机服务：Go 后端 + Vue 3 管理台，纯 Go
DHCP/TFTP，iPXE 负责菜单与内核加载。

## 工作约定

- 开发入口：`make dev`；完整验证：`make check`。
- 后端在根目录（`cmd/`、`internal/`），前端在 `web/`；不要在前端写裸
  `fetch`，所有请求走 `src/api/request.ts`。
- 前端内部使用 camelCase，后端 JSON 使用 snake_case；转换只在
  `src/api/normalize.ts` 一处完成。
- 不硬编码管理员密码、默认密码或测试凭据。首次启动的随机密码只允许
  输出到控制台并写入数据目录的 `initial-admin-password`（0600）。
- PXE 相关改动必须关注 DHCP 67、PXE Boot Server 4011、TFTP 69 与 HTTP
  的完整链路；改完至少用隔离网桥 + 虚拟机做一次真实 PXE 启动验证。
- 不在生产网段随意启动独立 DHCP。代理 DHCP 是默认和安全的选择。
