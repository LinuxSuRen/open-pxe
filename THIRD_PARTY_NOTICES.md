# Third-party notices

OpenPXE 内嵌了以下未修改的 iPXE 引导二进制：

- `ipxe-arm64.efi`、`ipxe-x86_64.efi`、`undionly.kpxe`
- 来源：<https://boot.ipxe.org>
- 项目：<https://github.com/ipxe/ipxe>
- 许可证：GNU General Public License v2.0（GPL-2.0）

这些文件仅作为 PXE 链式引导的第一阶段加载器分发，相关源码可从上游项目获取。

前端依赖 Vue、Element Plus、Vue Router 等分别遵循 MIT 许可证，具体见对应
npm 包；后端依赖的 Go 模块许可证见 `go.sum` 中对应模块。项目自身代码以
Apache-2.0 发布。
