# Contributing to OpenPXE

感谢参与 OpenPXE。提交改动前请先确认：

1. 本地 `make install` 后，`make dev` 能启动前后端；
2. `make check` 通过（gofmt、go vet、go test、前端类型检查与构建）；
3. 涉及 PXE、DHCP、TFTP 或引导脚本的改动，附一次真实网络启动验证结果；
4. 涉及 UI 的 PR，附修改后的真实页面截图，并覆盖窄屏视口。

## 提交流程

- 一个 PR 只做一类修改；从最新 `master` 创建功能分支。
- 提交信息使用 Conventional Commits，例如
  `feat(dhcp): add pxe boot server on 4011`。
- PR 描述写清背景、改动、验证方式与风险；关联 issue 使用 `close #123`。
- 合并由维护者执行；作者不自行合并自己的 PR。

## 开发约定

- 后端错误对用户只返回稳定错误码和中文可读信息，技术根因写日志。
- 前端文案、标签、权限与接口字段双端保持一致；不要透传底层网络错误。
- 不提交生成的 `web/dist`、`internal/webui/dist` 产物、数据目录或密钥。

安全问题请按 [SECURITY.md](SECURITY.md) 私下报告。
