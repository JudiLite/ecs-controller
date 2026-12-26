# ECS 控制台

本次版本：`v1.1.4`（同步上游 [Kori1c/ecs-controller](https://github.com/Kori1c/ecs-controller) `v2.0.7`，提交 `e8578ae`）

在保留轮转分组、DDNS、托管 EIP、加密备份、一键部署和在线更新流程的基础上，合并上游 v2 的新界面与运维能力。GitHub Releases 提供 Linux 与 Windows 的 AMD64、ARM64 安装包，可通过部署脚本安装或网页在线更新。

## v1.1.4 更新（上游 v2.0.7 同步）

- **无损换 IP 自动继承共享带宽包**：读取旧 EIP 的线路、带宽、计费方式、资源组和共享带宽包；新 EIP 自动加入旧 EIP 所在的共享带宽包，不再需要手动选择带宽包。共享带宽场景先以 5 Mbps 合法基线申请，加入成功后再解绑旧 EIP。网页端与 Telegram Bot 的换 IP 流程均使用这一规则，并兼容 fork 原有的手动绑定/非托管 EIP；替换成功后新 EIP 纳入本程序托管，保留旧 EIP 后回退时恢复其原有托管属性。
- **旧 EIP 默认释放**：替换成功后默认释放旧 EIP，同时保留失败重试队列；需要先确认再释放时，可在弹窗中显式勾选“保留旧 EIP”。加入共享带宽包、解绑或绑定失败时会清理新 EIP 或恢复旧 EIP。
- **MNS 只读消息转发**：账号组 AK 授予 `AliyunMNSReadOnlyAccess` 后，自动发现该账号组所在地域的 MNS 队列并读取新消息，通过现有 Telegram、邮件、Bark 或 Webhook 通知通道转发。无需配置 MNS 参数，不提供额外 MNS 设置页；消息只读，不删除、不发送，使用 MessageId 去重。
- **上游 v2 运维能力**：多级流量预警、高水位二次采样复核、不断电软熔断、`StopCharging` 自动降级、实例运行时间窗、Bark 通知、只读 API Key 与 `/api/v1/widget/summary`、WebDAV / S3 定时异地备份、显式多域名 DNS 绑定与华为云 DNS、实例清单核对、初始化 token 与可信代理支持。
- **新界面与弹窗层级修复**：采用上游新版仪表盘与视觉样式；保留分组管理、运行状态、操作审计和费用分析入口。费用分析、流量趋势、无损换 IP、运行时间窗等嵌套弹窗固定显示在详情弹窗之上。
- **保留原有能力**：Telegram 双向控制、管理员用户名与密码、初始化 token、本地密码重置、加密备份恢复、费用分析、操作审计、后台任务重试、签名更新与部署脚本继续可用。
- **创建与定时能力补齐**：恢复 fork 的实例创建流程，包括普通按量/抢占式计费、内置与自定义镜像、可用区选择、系统盘容量自适应、停机模式以及创建时定时开关机；恢复实例级定时设置入口；删除云账号时，如果其下实例仍被轮转分组引用，会拒绝删除并提示先移出分组。

## v1.1.3 更新

- 增加服务器本地管理员密码重置，保留业务数据和 Passkey。
- 精确核对云端实例，处理账号或区域调整后留下的实例记录，并保留未完成的释放任务。
- 系统设置、云账号和轮转分组独立保存，支持清空通知密钥。
- 费用刷新独立于实例监控，区分未知金额与零费用。流量保护区分凭据和权限故障，并在 CDT 可接替时避免误报。

一个阿里云 ECS 管理面板，可以查看实例状态和流量，并在流量达到阈值时自动关机，避免产生额外费用。支持精选公共镜像与自定义镜像、多实例轮转与 DDNS 自动切换、Telegram Bot 双向交互控制、费用分析、MNS 消息转发和加密备份。

> 阿里云流量数据可能存在延迟，自动关机不能保证绝对不会产生费用。

## v1.1.2 新增与优化

- **账号权限检查**：导入或检查账号时展示权限状态，便于定位无法读取实例、流量或费用的原因；同时检查可选的 MNS 队列只读权限。
- **实例清单同步**：接入上游的云端存在状态与资源信息同步；保留两次后台确认、托管 EIP 清理重试、定时策略和轮转关系，避免云端已删除实例继续出现在可操作列表中。
- **日志查询**：支持搜索、筛选、分页和新日志提示；保留独立的操作审计页签。
- **加密备份恢复**：在“系统设置 → 备份恢复”下载或恢复 `.ecsbkp` 文件，密码至少 8 个字符。备份包含账号、凭据、配置、流量历史、审计记录、轮转状态、Passkey 和 Logo；恢复会覆盖现有数据并退出登录，后台任务与临时会话会清空。跨安装恢复后仍使用本机密钥保存凭据，重启后也能读取。
- **DDNS 保留并优化**：Cloudflare、DNSPod 和 AliDNS 均可继续使用。同一天 IP / EIP 发生变化也会同步；重叠轮转时按计划选取接班实例。已成功且未变化的记录会复用结果，每 6 小时重新确认；失败后间隔至少 60 秒重试。轮转分组提供“立即同步 DDNS”和最近结果，手动同步可立即重试。只发布正在运行实例的有效公网 IPv4 地址。
- **全局品牌与费用显示**：支持自定义页面名称，完善费用格式显示，保留原有管理员名称、Logo、通知与库存同步配置。

原有实例创建、镜像选择、价格预估、公网 IP / EIP 更换、共享带宽、流量保护、每日统计、Telegram 双向操作、后台任务、签名更新与部署脚本继续保留。

## 部署

准备一台 Linux 服务器。使用域名和 HTTPS 时，请先把域名解析到服务器 IP，并确保 80/443 端口可以访问。当前支持 AMD64 和 ARM64。

在服务器上运行：

```bash
curl -fsSL https://raw.githubusercontent.com/JudiLite/ecs-controller/main/setup.sh \
  | sudo bash
```

脚本会进入部署菜单，直接回车选择第 1 项“安装 / 重新部署”；首次安装的安装方式也默认选择第 1 项 Docker Compose。没有域名时只需填写应用端口，其余保留默认即可。设置域名并启用 HTTPS 后，Docker 模式会使用 Caddy 自动申请和续期证书。也可选择原生 systemd/OpenRC 安装。

安装脚本只负责部署环境，不会询问应用账号、阿里云 AccessKey 或其他业务配置。服务启动后，用浏览器打开安装完成时显示的地址，在首次登录页面完成应用配置。

部署完成后可以直接使用短命令进入服务菜单：

```bash
sudo ecs
```

也可以直接执行操作：

```bash
sudo ecs start
sudo ecs stop
sudo ecs restart
sudo ecs status
sudo ecs logs
```

部署向导完成时会同时在终端打印访问地址、部署目录、容器名称和服务管理命令，方便直接复制；完整信息也会保存到 `/opt/ecs-controller/DEPLOY_INFO.txt`。

```bash
sudo /opt/ecs-controller/setup.sh
```

开始安装前会显示配置摘要，直接回车确认，输入 `2` 可重新修改，输入 `0` 取消。输入选项、端口或域名有误时会提示重新输入。

部署向导会把本次选择保存到 `/opt/ecs-controller/.setup_state`；已有配置时，选择安装会先显示原配置，回车即可沿用，无需重复填写。安装完成后直接结束向导，之后运行 `sudo ecs` 可进入服务菜单，回车默认选择第 1 项“启动服务”。Docker 部署文件、数据和访问信息位于 `/opt/ecs-controller/`。

如需直接使用底层原生安装器：

```bash
curl -fsSL https://raw.githubusercontent.com/JudiLite/ecs-controller/main/install.sh \
  | sudo sh
```

原生安装器支持 `ECS_HTTP_ADDR`、`ECS_COOKIE_SECURE` 和 `ECS_DATA_DIR` 等环境变量；使用 HTTPS 访问时请设置 `ECS_COOKIE_SECURE=1`。

### 运行配置与环境变量

配置文件位于 `/etc/ecs-controller/ecs-controller.env`，支持以下常用环境变量：

- `ECS_HTTP_ADDR`：服务监听地址与端口（默认 `127.0.0.1:43211`）。服务默认仅监听本机回环地址，建议通过反向代理（如 Nginx、Caddy）配置 HTTPS 访问，请勿直接向公网暴露此端口。
- `ECS_COOKIE_SECURE`：是否仅允许通过 HTTPS 传输 Cookie（`1` 开启，`0` 关闭，默认 `0`）。
- `ECS_DATA_DIR`：数据文件存储目录（默认 `/var/lib/ecs-controller`）。
- `ECS_MONITOR_INTERVAL`：流量与实例状态监控轮询周期，单位为秒（默认 `60`）。
- `TZ`：服务时区（默认 `Asia/Shanghai`）。

### 安装目录

- 稳定的程序入口：`/opt/ecs-controller/current/ecs-controller`
- 实际版本文件：`/opt/ecs-controller/releases/<提交 SHA>/`
- 后台更新程序：`/opt/ecs-controller/updater.sh`
- SQLite 数据库：`/var/lib/ecs-controller/data.sqlite`
- 凭据加密密钥：`/var/lib/ecs-controller/.secret_encryption.key`
- 在线更新状态：`/var/lib/ecs-controller/update/`
- 运行配置：`/etc/ecs-controller/ecs-controller.env`

备份时必须同时备份 `data.sqlite` 和 `.secret_encryption.key`，否则数据库中的 AccessKey Secret 等加密内容可能无法恢复。

### 服务管理

推荐使用统一服务菜单：

```bash
sudo ecs
```

Docker 部署也支持直接使用参数：

```bash
sudo ecs restart
sudo ecs status
sudo ecs logs
```

底层 systemd/OpenRC 命令仍然可用。原生安装修改 `/etc/ecs-controller/ecs-controller.env` 后，需要重启 `ecs-controller` 服务才能生效。Docker 部署会额外运行更新容器，网页在线更新时自动下载、校验 Release、重建应用容器并进行健康检查，失败会自动回滚。

原生安装默认仅监听服务器本机的应用端口，需要通过已有的反向代理访问。Docker 安装不使用域名时，会开放向导中设置的应用端口；使用域名时由 Caddy 提供访问入口。

公网使用 Passkey 时必须使用 HTTPS。

### GitHub Release

本项目通过 GitHub Actions 验证 `main` 分支更新，再构建并发布 Linux AMD64、Linux ARM64、Windows AMD64 和 Windows ARM64 安装包。提交信息含 `[skip release]` 时仅验证，不发布；维护者也可手动触发流程并指定版本号，自动递增以最新公开稳定发行版为准，忽略草稿标签。部署脚本默认从本项目的 [GitHub Releases](https://github.com/JudiLite/ecs-controller/releases) 下载，不依赖上游仓库的 Release。

发布版本采用 GitHub Release 管理。稳定版本保留经过完整验证的里程碑版本；日常小修复会合并到下一次正式版本中，避免更新列表出现大量碎片化版本。

### 卸载服务

在服务器上运行：

```bash
curl -fsSL https://raw.githubusercontent.com/JudiLite/ecs-controller/main/uninstall.sh \
  | sudo sh
```

卸载脚本会自动停止并移除后台服务、清理安装目录与运行用户。默认**保留**数据目录（`/var/lib/ecs-controller`）与配置目录（`/etc/ecs-controller`），避免误删数据库和密钥。

若需彻底清除（包括数据和配置）：

```bash
curl -fsSL https://raw.githubusercontent.com/JudiLite/ecs-controller/main/uninstall.sh \
  | sudo env ECS_PURGE=1 sh
```

### 从源码本地运行

在自己的电脑上测试时，需要安装 Go 1.26 或允许 Go 自动下载对应工具链。在项目根目录执行：

```bash
./run.sh
```

脚本会先检查并停止当前端口上由本项目启动的旧进程，再运行当前检出的源码。启动后访问 `http://127.0.0.1:43211`。本地数据保存在 `.local/data`，本地源码模式不启用后台在线更新。日常部署使用上面的一键安装命令即可。

## 第一次使用

1. 打开网页，输入服务启动日志或部署信息中的初始化 Token，再设置管理员用户名和密码（密码至少 6 位）。
2. 进入“账号管理”，添加阿里云账号。
3. 在“系统设置”中设置流量阈值、自动关机和通知方式。

### 忘记管理员密码

在服务器 Bash 终端输入新密码，再执行与部署方式对应的命令。新密码通过标准输入读取。重置后，旧会话失效，密码登录重新启用，业务数据与 Passkey 保留。

```bash
read -rs -p '请输入新管理员密码：' ECS_NEW_PASSWORD; printf '\n'
# Docker 部署。若向导中修改了容器名称，请替换 ecs-controller。
printf '%s' "$ECS_NEW_PASSWORD" | sudo docker exec -i ecs-controller /app/ecs-controller reset-password
# 原生部署。修改过数据目录时请替换默认路径。
printf '%s' "$ECS_NEW_PASSWORD" | sudo -u ecs-controller env ECS_DATA_DIR=/var/lib/ecs-controller /opt/ecs-controller/current/ecs-controller reset-password
unset ECS_NEW_PASSWORD
```

输入时不会显示密码，密码也不会写进命令参数或历史。重置会开启密码登录，使旧登录会话失效；账号、配置、历史数据和 Passkey 均会保留。此命令必须有服务器或容器操作权限，网页没有公开重置入口。若提示不支持该命令，请先更新程序，不要删除数据卷。

重复部署默认复用同一部署项目现有容器的初始化 token；显式设置 `ECS_SETUP_TOKEN` 时以指定值为准。系统已经初始化后，应使用管理员密码或 Passkey 登录，而不是再填 token。

## 阿里云权限

请在阿里云 RAM 中创建一个用于本项目的用户，开启“OpenAPI 调用访问”，然后把 AccessKey ID 和 AccessKey Secret 填入账号管理。

项目会根据功能使用以下 RAM 权限策略：

- **实例管理与自定义镜像**：`AliyunECSFullAccess`（ECS 完整管理权限，包含实例查询与启停、镜像列表查询 `DescribeImages`、系统盘及规格预检等）
- **实例流量**：`AliyunCloudMonitorReadOnlyAccess`（CloudMonitor 只读权限，用于获取实例网络流出量）
- **账号流量**：`AliyunCDTReadOnlyAccess`（CDT 只读权限，用于获取公网流出流量）
- **创建实例与网络管理**：`AliyunVPCFullAccess`（VPC 完整权限）和 `AliyunECSFullAccess`（ECS 完整权限，用于创建 VPC、交换机、安全组和实例）
- **公网 IP 与共享带宽**：`AliyunEIPFullAccess` 和 `AliyunCommonBandwidthPackageFullAccess`（用于申请、绑定、解绑、移出共享带宽及释放 EIP）
- **消费情况与费用分析**：`AliyunBSSReadOnlyAccess`（BSS 账单服务只读权限，用于查询账户余额、账单明细和分项费用）
- **MNS 消息转发（可选）**：`AliyunMNSReadOnlyAccess`（只读发现队列和接收消息；程序不会删除、发送或修改 MNS 消息。未授予时自动跳过，不影响其他功能；账号权限检查会显示该项是否通过）

如果出现“CloudMonitor 不可用”或“CDT 不可用”，通常是对应的 RAM 权限没有开启。只查看和管理已有实例时，可以不授予创建实例和 VPC 的权限；使用更换公网 IP 或共享带宽时，需要保留 EIP 和共享带宽权限。阿里云 DNS 仅在选择 AliDNS 作为 DDNS 服务商时需要额外授权。

## 主要功能

### 实例与镜像管理
- 查看 ECS 运行状态、配置规格、公网/私网 IP、流量等详细信息。
- **实例创建预检**：输入实例规格后自动预检 CPU 架构（x86_64 / arm64），动态过滤匹配的系统与自定义镜像。
- **精选系统镜像**：内置 Debian 12、Ubuntu 22.04/24.04、CentOS Stream 9、Alibaba Cloud Linux 3、Windows Server 2022 等官方镜像。
- **支持自定义镜像**：
  - 自动读取当前账号在对应地域、同 CPU 架构下的所有自定义镜像并展示镜像体积；
  - **系统盘容量自适应**：针对轻量自定义镜像（如小型 Alpine 镜像等），系统盘最小容量自适应放宽至镜像自身大小（支持 5GB 等轻量容量，无需强制限死 20GB/40GB）；
  - **Cloud-Init 智能适配**：对 Debian、Alpine 等自定义镜像自动注入初始化脚本，自动开启并配置 root 密码认证与 sshd 服务。
- **实例计费与成本优化**：
  - 支持普通按量付费与**抢占式实例（Spot，市场价自动竞价）**，抢占式实例被回收后支持自动重新购买/拉起恢复；
  - 支持普通停机（KeepCharging）与**节省停机模式（StopCharging，停机不收计算资源费用）**。
- **网络与安全自动化**：创建时自动按需规划专属 VPC、VSwitch（自动规划不重叠网段）及安全组（限制客户端 IP 白名单），支持分配普通公网 IP 或**系统托管 EIP**。
- **一键更换公网 IP**：针对使用 EIP 的实例（包括手动绑定的非托管 EIP），自动继承旧 EIP 的线路、带宽、计费方式和共享带宽包；新 EIP 绑定成功后默认释放旧 EIP，失败时自动清理新 EIP 或恢复旧 EIP。
- **价格预估与配置预览**：创建前提供实时价格估算与配置汇总预览，支持防重提交，创建后可查看初始登录凭据。
- **实例控制**：支持启动、关机以及二次确认安全释放实例。

### 流量保护与运维自动化
- **双重流量监控**：同时监控 CloudMonitor 实例级流量与 CDT 账号级计费流量。
- **灵活保护动作**：任一流量达到设定阈值时执行保护（支持“停机并发送通知”或“仅发送告警”）。
- **超额自动防复跳**：因超额停机后自动阻塞定时开机，防止刚停机又被定时任务拉起造成扣费。
- **定时开关机日程**：支持为实例设置每日定时开机与关机时间（精确到分钟）。
- **自动保活与月度恢复**：支持实例异常停机自动保活（KeepAlive），以及每月 1 号重置流量周期后自动开机恢复。

### 多实例轮转与 DDNS 联动
- **多机轮转分组**：支持将多个账号或实例组成轮转池，按设定的计划周期轮流开机与关机。
- **平滑交接过渡**：支持设置提前开机预热与延迟关机，保障业务在实例切换时平滑不中断。
- **DDNS 自动切换**：集成 **Cloudflare、腾讯云 DNSPod、阿里云 AliDNS**，开机后自动将共享域名动态解析（DDNS）切换到当前运行实例的 IP / EIP。

### 通知中心与 Telegram Bot 交互
- **多渠道告警**：支持 Telegram、邮件（SMTP）、Bark 和通用 Webhook 通知。
- **MNS 消息转发**：账号 AK 具备 `AliyunMNSReadOnlyAccess` 时，自动读取账号组所在地域的 MNS 队列新消息并转发到已配置的通知渠道；不删除原消息，按 MessageId 去重；可在“系统设置 → 运行与费用”中调整 MNS 消息同步频率（10 分钟、30 分钟、1 小时或 6 小时）。
- **Telegram Bot 双向交互控制**：
  - 发送 `/traffic` 查看全账号流量总览与实例流量；
  - 发送 `/instances` 查看实例列表与分页详情；
  - 通过内联按钮交互进行刷新数据、远程开机、关机，以及带倒计时二次确认的安全释放；
  - 在实例详情中使用真实 ECS 实例 ID 识别实例，避免与自定义账号备注混淆；
  - 支持通过 Telegram 更换托管 EIP，选择是否加入共享带宽，并在更换后自动清理旧 EIP；
  - 支持配置 SOCKS5 / HTTP 代理，保障网络连通。
- **每日定时日报摘要**：支持每天在指定时刻自动向已配置的通知渠道推送前一天的流量统计与消费日报。

### 费用分析与告警
- **费用总览与分项统计**：查看本月累计支出、实例/云盘/EIP/网络分项占比。
- **趋势预测与余额预估**：根据使用趋势提供月底预测费用以及账户余额预计可用天数。
- **阈值告警**：支持设置费用与余额阈值告警（费用告警仅发送通知，不会触发停机）。

### 安全、审计与个性化
- **Passkey 免密登录**：支持通过指纹、面容、系统 PIN 或安全密钥（WebAuthn）登录。
- **全方位操作审计**：记录网页、Telegram、定时任务、轮转、流量保护和后台任务的执行结果，且严格过滤密码与云凭据。
- **凭据加密存储**：数据库中的 AccessKey Secret 等敏感数据通过本地独立密钥 `.secret_encryption.key` 进行 AES-GCM 加密。
- **个性化定制**：支持在全局配置中上传自定义页面 Logo。

## 在线更新

进入“关于 → 版本中心”，点击检查更新即可。

`v1.1.1` 保留 Telegram 公网 IP 管理、共享带宽选择、旧 EIP 自动清理与后台重试，以及实例标识显示优化。

只有 GitHub Release 的对应平台安装包、SHA256 校验文件和 Ed25519 签名全部准备好时才会更新。当前已安装程序使用内置公钥验证发布签名，再校验安装包 SHA256；任一校验失败都不会切换版本。原生部署由后台更新服务下载、校验、切换版本并重启控制台；Docker 部署由更新容器下载、校验、替换应用文件并重建容器。两种方式都会进行健康检查，失败时恢复更新前版本。更新不会删除账号、配置和流量数据。GitHub API 返回限流或 403 时，会改用 Releases 页面和发布资源直链完成检查与更新。

Docker 部署完成后无需登录服务器手动重建镜像，在“关于 → 在线更新”点击检查更新并确认即可。服务菜单中的“更新服务”也会读取当前 Docker 配置直接更新，不会重新询问安装方式、域名、HTTPS 或容器名称。旧版本 Docker 部署如果页面仍显示不支持在线更新，重新运行一次部署向导以创建更新容器：

```bash
sudo /opt/ecs-controller/setup.sh
```

页面仍停在同一版本或提示 GitHub API 403 时，用最新部署脚本完成一次更新（会自动识别 Docker/原生部署）：

```bash
curl -fsSL https://raw.githubusercontent.com/JudiLite/ecs-controller/main/setup.sh | sudo bash -s -- --update
```

仓库发布者需要在 GitHub Actions 中配置名为 `ECS_RELEASE_SIGNING_KEY` 的 Ed25519 PEM 私钥。私钥只能保存在 GitHub Actions Secret 中；仓库和程序只保存对应公钥。

如果旧版本没有在线更新功能，重新运行一次安装命令即可。更新菜单不会改变现有部署方式和配置。

## 卸载

安装完成后会提供全局卸载命令。它会先停止并删除 Docker 容器或原生服务，再删除程序目录；默认保留数据和配置：

```bash
sudo ecs-uninstall
```

彻底删除数据和配置：

```bash
sudo ecs-uninstall --purge
```

服务菜单中的“卸载服务”也会调用同一个卸载命令。

## 安全提醒

- 不要把 AccessKey 或 AccessKey Secret 发给别人。
- 公网访问请使用 HTTPS，不要直接暴露 `43211` 端口。
- 建议使用 RAM 子账号，不要直接使用阿里云主账号密钥。

## Passkey

登录后进入“系统设置 → 全局设置”，点击“设置 Passkey”。以后可以使用指纹、面容、系统 PIN 或安全密钥登录。

公网使用 Passkey 时必须配置 HTTPS；本地测试可以使用 `http://localhost`。

## 相关链接

- 二次开发项目：https://github.com/JudiLite/ecs-controller
- 问题反馈：https://github.com/JudiLite/ecs-controller/issues
- 上游项目（功能基础与部分代码来源）：https://github.com/Kori1c/ecs-controller
- 许可证：[MIT](./LICENSE)
