<p align="center"><img src="docs/logo.svg" width="112" alt="OpenPXE logo"></p>

<h1 align="center">OpenPXE</h1>

<p align="center">傻瓜式的 PXE 网络装机服务<br>
<sub>Go + Vue · 纯 Go DHCP/TFTP · iPXE · Ubuntu autoinstall</sub></p>

<p align="center">
  <a href="https://github.com/LinuxSuRen/open-pxe/actions/workflows/ci.yml"><img src="https://github.com/LinuxSuRen/open-pxe/actions/workflows/ci.yml/badge.svg" alt="CI"></a>
  <a href="https://github.com/LinuxSuRen/open-pxe/releases"><img src="https://img.shields.io/github/v/release/LinuxSuRen/open-pxe?display_name=tag" alt="Release"></a>
  <a href="LICENSE"><img src="https://img.shields.io/github/license/LinuxSuRen/open-pxe" alt="License"></a>
  <img src="https://img.shields.io/github/go-mod/go-version/LinuxSuRen/open-pxe" alt="Go version">
</p>

OpenPXE 把 DHCP、PXE Boot Server、TFTP、iPXE 启动菜单、HTTP 引导文件和
Ubuntu 自动安装配置收进一个单二进制和一个中文管理台。运维只需要：

1. 导入系统 ISO；
2. 选择装机网卡与 DHCP 模式；
3. 给客户端开机，剩下的交给网络。

不需要拼 dnsmasq 配置，不需要手工维护 pxelinux/GRUB 菜单，也不需要在
每台机器上插 U 盘。默认使用**代理 DHCP**，不改变现有网络的地址分配。

## 功能

- **镜像管理**：上传 ISO、URL 下载、读取服务器本地路径；自动识别发行版、
  版本与架构，提取内核和 initrd。
- **启动菜单**：按客户端架构生成 iPXE 菜单，支持默认项、菜单超时、自定义
  内核/initrd、内核参数与本地硬盘兜底。
- **Ubuntu 自动安装**：按启动项生成 NoCloud autoinstall（用户名、密码哈希、
  SSH 公钥、主机名、可选系统软件源），安装后自动启用 SSH。
- **主机绑定**：MAC 绑定启动项后跳过菜单，直接进入自动安装。
- **租约与启动记录**：查看独立 DHCP 租约、客户端请求时间线和服务端日志。
- **两种 DHCP 模式**：代理 DHCP（默认，安全共存）与独立 DHCP（隔离装机网）。
- **纯 Go 运行时**：DHCP、PXE Boot Server、TFTP 全部内置；iPXE 引导文件
  编译进二进制，离线可用。
- **安全默认值**：首次启动随机生成管理员密码，首次登录强制改密，绝不使用
  默认密码。

## 界面

> 截图来自真实部署（Ubuntu 22.04.5 arm64 UEFI 虚拟机完成 PXE 自动安装）。

| 总览 | 装机镜像 |
| --- | --- |
| ![总览](docs/screenshots/overview.png) | ![装机镜像](docs/screenshots/images.png) |

| 启动菜单 | 系统设置 |
| --- | --- |
| ![启动菜单](docs/screenshots/entries.png) | ![系统设置](docs/screenshots/settings.png) |

## PXE 链路

```mermaid
flowchart LR
  C[客户端固件] -->|DHCP 67 / PXE Boot Server 4011| S[OpenPXE]
  S -->|TFTP 69: iPXE| C
  C -->|HTTP: /boot.ipxe| S
  S -->|HTTP: kernel / initrd / ISO / autoinstall| C
  C -->|安装完成| D[(本地磁盘)]
  S --- DB[(SQLite)]
```

- DHCP 下发 iPXE 引导文件（UEFI arm64、UEFI x86_64、BIOS）。
- UEFI 固件在 4011 端口完成 PXE Boot Server 握手后，通过 TFTP 下载 iPXE。
- iPXE 再次 DHCP，拿到 `/boot.ipxe` 动态菜单，内核与 initrd 走 HTTP。
- Ubuntu live-server 镜像通过 HTTP 读取 ISO，自动安装配置由
  `/api/v1/boot/autoinstall/<token>/` 提供。

> PXE 客户端必须与服务器处在同一二层网络，且使用有线网卡。Wi-Fi 不能承载
> PXE 网络启动。

## 快速开始

### 方式一：Docker（推荐试用）

DHCP、TFTP 与 PXE Boot Server 必须使用宿主机网络：

```bash
docker run -d --name open-pxe \
  --network host \
  --cap-add NET_ADMIN --cap-add NET_RAW --cap-add NET_BIND_SERVICE \
  -v openpxe-data:/var/lib/open-pxe \
  -e OPEN_PXE_ADDR=:8088 \
  ghcr.io/linuxsuren/open-pxe:latest

# 查看初始管理员密码（容器内数据目录）
docker exec open-pxe cat /var/lib/open-pxe/initial-admin-password
```

或使用仓库内的 compose：

```bash
docker compose up -d
```

打开 `http://<服务器IP>:8088`，登录后按向导完成设置。

### 方式二：systemd

从源码构建并安装：

```bash
git clone https://github.com/LinuxSuRen/open-pxe.git
cd open-pxe
make build
sudo ./scripts/install.sh
```

ARM64 服务器使用 `make build-arm64`，再执行安装脚本；脚本会自动选择
`bin/open-pxe-arm64`。

安装后：

```bash
systemctl status open-pxe --no-pager
journalctl -u open-pxe -f
sudo cat /var/lib/open-pxe/initial-admin-password   # 仅首次启动后存在
```

也可以直接把 Release 二进制放到服务器，使用仓库内的
`deploy/open-pxe.service` 注册服务。服务需要 root 或
`CAP_NET_BIND_SERVICE`、`CAP_NET_RAW`、`CAP_NET_ADMIN` 权限。

### 方式三：直接运行

```bash
make build
sudo OPEN_PXE_DATA_DIR=/var/lib/open-pxe OPEN_PXE_ADDR=:8088 ./bin/open-pxe
./bin/open-pxe version
```

## 使用流程

1. **系统设置**：选择有线网卡/网桥与服务器 IP。
   - 办公网、实验网优先选择**代理 DHCP**：只响应 PXE 请求，不分配 IP。
   - 隔离装机网可选择**独立 DHCP**，填写地址池、网关与 DNS。
2. **导入镜像**：上传 ISO、粘贴 URL 或填写服务器绝对路径。解析完成后状态变为
   “可用”。
3. **新建启动项**：选择镜像、架构与默认项；Ubuntu 镜像可打开“自动安装”，
   设置安装用户、密码、主机名、SSH 公钥与安装完成后的系统软件源。
4. **绑定主机（可选）**：在租约或主机页绑定 MAC，目标机器下次启动将跳过菜单
   直接进入安装。
5. **客户端网络启动**：在 BIOS/UEFI 中启用 PXE IPv4，或把网卡调到启动顺序
   首位。未绑定主机会看到 iPXE 菜单。

> 自动安装阶段由 Ubuntu 安装器从软件包归档拉取 GRUB、内核等组件，因此安装
> 网络需要能访问 `archive.ubuntu.com` / `ports.ubuntu.com`，或在网关配置可用的
> 镜像代理。启动项的“系统软件源”会在安装完成后写入目标系统的 apt 源，不会
> 改变 22.04 安装器自身的取包源；纯离线 ISO 仓库模式仍在完善。

## 支持范围

| 系统 | 启动/安装方式 | 状态 |
| --- | --- | --- |
| Ubuntu 22.04 / 24.04 live-server（arm64、amd64） | iPXE + HTTP ISO + autoinstall | arm64 UEFI 已实测；amd64 逻辑一致 |
| 任意提供内核与 initrd 的系统 | “自定义内核”启动项 + 自定义参数 | 可用 |
| Debian / Rocky / AlmaLinux / CentOS | 可识别并提取内核，安装参数需按系统填写 | 识别能力已实现，安装模板在路线图中 |

首版自动安装聚焦 Ubuntu。其他发行版可以先用自定义内核参数接入，后续版本会
补充 Kickstart 与 preseed 模板。

### 已验证环境

- 服务器：Kunpeng-920 aarch64、Ubuntu 22.04、96 核 / 188GB 内存。
- 客户端：QEMU arm64 UEFI（AAVMF）虚拟机，8GB 内存、30GB virtio 磁盘。
- 链路：UEFI IPv4 PXE → DHCP + 4011 PXE Boot Server → TFTP iPXE →
  HTTP `boot.ipxe` → kernel/initrd → HTTP ISO → cloud-init autoinstall →
  GRUB 安装 → 重启进入硬盘系统 → SSH 登录。
- 完整安装使用 `ubuntu-server-22.04.5-arm64.iso`：自动分区为 1GB EFI +
  28.9GB ext4，安装 GRUB/内核并启用 SSH。
- 安装后验证：主机名 `openpxe-node`，DHCP 地址 `192.168.150.101`，
  Ubuntu 22.04.5 / kernel 5.15.0-119-generic，`vda1` EFI + `vda2` 根分区，
  `ssh` 服务 enabled/active。
- 说明：实验环境访问 Canonical 归档较慢，安装阶段使用本地 HTTP 代理加速取包；
  代理只影响实验网络，不属于产品必需组件。
- 代理 DHCP 验证：`br-pxe` 上另起 dnsmasq 作为现有 DHCP，OpenPXE 切到 proxy
  模式；测试机从 dnsmasq 获得 `192.168.150.52/53`，再经 4011、TFTP、iPXE
  菜单成功加载内核。

## 端口与权限

| 端口 | 协议 | 用途 |
| --- | --- | --- |
| 67 | UDP | DHCP / 代理 DHCP |
| 69 | UDP | TFTP，仅传输 iPXE 引导文件 |
| 4011 | UDP | PXE Boot Server，UEFI 固件必需 |
| 8088 | TCP | 管理台 API、iPXE 脚本、kernel/initrd、ISO、autoinstall |

服务需要监听特权端口并使用 `SO_BINDTODEVICE`，因此需要 root 运行或授予上述
能力。Docker 必须使用 `--network host`。

## 配置

管理台中的网络与启动参数保存到 SQLite（`<数据目录>/open-pxe.db`）。进程级
环境变量：

| 变量 | 默认值 | 说明 |
| --- | --- | --- |
| `OPEN_PXE_ADDR` | `:8088` | 管理台监听地址；端口占用时默认向后漂移 |
| `OPEN_PXE_DATA_DIR` | `/var/lib/open-pxe` | 数据库、ISO、内核与初始密码文件目录 |
| `OPEN_PXE_PORT_DRIFT` | `on` | 设为 `off` 时端口被占直接失败 |
| `OPEN_PXE_OPEN_BROWSER` | `on` | 有图形环境时启动后自动打开浏览器；headless 自动跳过 |
| `OPEN_PXE_LOG_LEVEL` | `info` | `debug` / `info` / `warn` / `error` |

服务重新启动后会读取保存的设置并恢复 DHCP/TFTP；如果网卡不存在或端口被占，
管理台仍可访问，状态页会显示具体错误。

## 安全

- 首次启动生成 20 位随机管理员密码，写入 `<数据目录>/initial-admin-password`
  （0600），并且只输出一次。
- systemd 部署时密码块写到 `/dev/console`，journal 只记录密码文件路径；
  Docker 部署请用 `docker exec` 读取文件，不要依赖容器日志。
- 首次登录强制修改密码；修改成功后自动删除初始密码文件。
- 管理台默认走 HTTP，只应部署在受控内网。公网暴露请自行加 TLS 反向代理并
  限制来源。
- 自动安装会清空目标磁盘；启用前请确认绑定的主机与启动项。

## 开发

要求 Go 1.27+、Node.js 24+、pnpm 12+。

```bash
make install
make dev        # 后端 :8080，前端 :5173，Ctrl-C 一起退出
make check      # gofmt、go vet、go test、vue-tsc、vite build
```

目录结构：

```
cmd/open-pxe/           进程入口、version 子命令
internal/
  api/                  Gin 路由与管理 API
  app/                  装配、端口漂移、优雅退出
  auth/                 管理员初始化、会话、密码哈希
  image/                ISO 导入、发行版识别、内核提取
  pxe/                  纯 Go DHCP/PXE Boot Server/TFTP、iPXE 脚本
  store/                SQLite 迁移与持久化
  system/               网卡与 ARP 邻居信息
  webui/                内嵌 Vue 构建产物
web/                    Vue 3 + Vite + TypeScript + Element Plus
deploy/                 systemd 单元
scripts/                开发与安装脚本
```

开发模式显式关闭了后端端口漂移，保证 Vite 代理指向固定端口；生产模式默认
开启漂移，实际地址会出现在启动日志与页面中。

## 发布

- 打 `v*` tag 触发 GitHub Actions：GoReleaser 产出 Linux amd64/arm64
  压缩包与 `checksums.txt`，同时构建多架构镜像推送到
  `ghcr.io/linuxsuren/open-pxe`。
- 所有二进制支持 `open-pxe version`，版本由构建时注入，与 tag 同源。
- 二进制与容器同 tag、同 commit 构建。

## 路线图

- Rocky/AlmaLinux/CentOS Kickstart 自动安装模板。
- Debian preseed 模板。
- 本地软件源/离线 autoinstall 模式，避免依赖公网 Ubuntu 归档。
- 多网卡/多装机网段与更细的角色权限。
- 可选 HTTPS 与反向代理部署示例。

欢迎通过 Issue 描述你的装机场景，或直接提交 PR。参与方式见
[CONTRIBUTING.md](CONTRIBUTING.md)。

## License

[Apache-2.0](LICENSE)。内嵌 iPXE 引导文件遵循 GPL-2.0，详见
[THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md)。
