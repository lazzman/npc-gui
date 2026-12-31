# 技术说明

[English](technical.md) | 中文

## 技术栈

| 层面 | 技术 |
|---|---|
| 桌面框架 | Wails v2.12.0 |
| 后端 | Go 1.25.x，独立 Go module |
| 前端 | Vue 3、TypeScript、Vite、Pinia、Vue Router |
| 图标 | lucide-vue-next |
| 样式 | 原生 CSS 和 design tokens |
| 包管理 | pnpm 10.x |
| 测试 | Go testing、Vitest、Vue Test Utils |
| 发布 | GitHub Actions 和 GitHub Releases |

## 上游约束与架构决策

npc 来自 [djylb/nps](https://github.com/djylb/nps)，当前使用的版本为 0.34.10，core 版本为 0.34.0。

| 上游事实 | 技术决策 |
|---|---|
| npc 支持命令行与 -config 配置文件模式 | 应用统一使用配置文件模式启动 |
| 新版 npc `npc://` launch 链接可以编码自动传输协商与 HTTP 候选参数 | GUI 在本地解析 launch 链接，展示导入字段供核对，并将受支持的候选参数写入生成的配置 |
| 配置文件 [common] 只有一个 server_addr | 一个档案对应一个服务端 |
| 命令行模式支持多服务端逗号列表，但会把 vkey 放入 argv | 导入命令时拆分为多个档案，启动时使用配置文件 |
| 配置解析失败时 StartFromFile 调用 os.Exit(1)，日志器和状态是全局变量 | 应用前置校验，并使用独立子进程隔离 |
| npc 支持输出控制台日志 | 应用通过 `-log=stdout` 捕获标准输出 |
| C SDK 只覆盖基础连接、状态和日志快照 | 项目不采用嵌入 SDK 方案 |
| 上游 go.mod 要求 Go 1.27，项目使用 Go 1.25.x | GUI 不引入 nps 模块，保持独立构建 |
| 上游发布资产命名为 os_arch_client.tar.gz | 应用按平台映射资产并校验 GitHub asset digest |
| 上游许可证为 GPLv3 | 应用不随包再分发 npc，运行时从上游获取 |

架构采用 **sidecar 子进程**方案。GUI 负责配置、进程、日志和更新，npc 继续使用官方二进制和完整配置能力。

## 总体架构

~~~text
Vue 3 UI
  ↕ Wails bindings / events
Go App facade
  ├─ Store
  ├─ ConfigGen
  ├─ BinaryManager
  ├─ ProcessManager
  ├─ LogHub
  ├─ UpdateManager
  └─ System
~~~

| 组件 | 职责 |
|---|---|
| Store | 档案、设置、原子 JSON 持久化 |
| ConfigGen | 表单校验、npc.conf 生成、CLI 参数、NPS 命令解析 |
| BinaryManager | npc 探测、上游下载、SHA-256、版本校验 |
| ProcessManager | 进程生命周期、PID 登记、停止、重连 |
| LogHub | stdout/stderr 解析、环形缓冲、批量事件 |
| UpdateManager | 客户端 Release 检查、helper 替换、回滚 |
| System | 托盘、开机自启、通知 |

后端通过 Wails bindings 暴露档案、进程、日志、设置和更新方法，并通过 Wails events 推送运行时状态、日志、更新进度和通知事件。前端使用 Pinia 管理档案、运行状态、日志和更新状态。

## 启动流程

1. 用户保存档案后，App.SaveProfile 校验档案并写入 profiles.json。
2. 应用生成 profiles/<id>/npc.conf（0600），并计算配置哈希。
3. App.StartProfile 解析 npc 路径后，ProcessManager 使用 `npc -config=... -log=stdout -debug=false -log_color=false -log_level=... -disable_remote_update=true` 启动子进程。
4. LogHub 接收 stdout 和 stderr，剥离 ANSI 转义、解析时间和等级、更新状态机，并写入环形缓冲和日志文件。
5. 状态变化通过 runtime:state 事件推送，日志按批次通过 runtime:logs 推送。
6. 用户停止连接时，Unix 版本向进程组发送 SIGTERM，超时后发送 SIGKILL；Windows 使用 Process.Kill 或 taskkill 兜底。

## 状态机与日志

~~~text
stopped -> starting -> running -> online
                 |         |
                 |         +-> reconnecting -> online
                 |         |
                 +--------> error
online/reconnecting -> stopping -> stopped
~~~

- running 表示进程存活但尚未出现桥接成功日志，适用于 P2P 和 secret 等模式。
- logfmt 日志中的 `event=connected` 字段或旧版日志中的 `Successful connection with server` 消息会触发 `online` 状态。
- reconnecting 状态由 The connection server failed、Failed to connect、Reconnecting... 和 Client closed 等日志触发。
- 配置和认证类错误由 loading error、missing [common]、web_user may have been occupied 等日志识别。
- 进程非用户主动退出时，应用保留退出码和错误摘要。

日志链路采用环形缓冲和批量推送。缓冲区默认保留 5000 行，日志控制台支持按档案、等级和关键词过滤，并提供跟随滚动、自动换行、清空和导出。日志文件权限为 0600，并按大小轮转。

## 配置、数据与安全

### 数据目录

| 平台 | 目录 |
|---|---|
| macOS | ~/Library/Application Support/npc-gui/ |
| Windows | %AppData%/npc-gui/ |
| Linux | ~/.config/npc-gui/ |

数据目录包含以下内容：

- profiles.json、settings.json 和 binary.json 保存应用配置。
- profiles/<id>/npc.conf 保存档案配置，权限为 0600。
- logs/<id>/session-*.log 保存运行日志，权限为 0600。
- updates/ 保存客户端更新暂存与日志。
- runtime/<id>.json 保存 PID 登记，用于残留进程清理。

### 配置生成

- 表单字段经过校验后生成 npc.conf。
- 应用通过 -config 参数启动 npc。
- 高级配置支持额外 common 键值和额外 INI 段落。
- 命令导入支持旧版 `-server/-vkey/-type` 参数，以及 `npc -launch="npc://..."` 命令（包括 Docker 包装命令），但不会执行它们。launch 链接 `npc://vkey@host:port/path?type=auto&subprotocol=...&admit_key=...` 中的连接方式、WebSocket 子协议和准入密钥会保留在档案核对页和生成配置中。`-proxy` 和 `-proto_version` 等公共参数适用于每个候选档案。对于暂不支持的参数，应用只报告参数名，不会回显参数值。
- 自动传输协商和准入密钥需要 npc 二进制支持相应的链接类型，导入预览会明确提示此要求。

### 界面外观

- 设置保留三种外观：跟随操作系统、明色和暗色。
- 跟随系统模式会在应用打开时响应操作系统明暗变化。

### 安全边界

- 所有命令统一通过 exec.Command 传递，不经过 shell。
- vkey 只写入 0600 配置文件和档案 JSON，不进入启动 argv。
- 配置预览默认隐藏 vkey 和准入密钥。带查询参数的地址若无法解析，预览会隐藏整个地址。密钥应填写在独立字段中，不要写进服务端地址。选择不含密钥的档案导出时，应用会移除两项密钥，包括旧档案地址中的密钥参数。导出实际配置文件会包含凭据并显示安全提示。
- 进程管理器依据原始日志识别状态变化，在保存或发布日志和错误详情前遮罩连接密钥。
- npc 下载校验 GitHub asset digest；解压拒绝路径穿越和符号链接。
- 客户端更新只从编译期注入的仓库获取，发布构建不允许用户修改更新地址。
- 日志可能包含 npc 打印的 web 访问凭据，因此导出前需要确认分享范围。

## 系统集成

- 托盘使用 fyne.io/systray。macOS 和 Linux 使用 RunWithExternalLoop，macOS 在主线程创建 NSStatusItem；Windows 在单独锁定的系统线程上创建图标并运行消息循环。
- 单击托盘图标会在双击识别间隔后打开独立的 Wails 无边框面板；间隔内恰好点击两次会显示主窗口，快速点击三次及以上则按一次单击处理。只显示菜单的桌面环境也可从原生菜单进入“连接面板”。主程序用 `--tray-panel` 参数启动同一可执行文件，通过进程管道交换状态快照与操作。面板不初始化档案存储或进程管理器，只接收档案 ID、显示名、主机提示、协议、状态和运行标志，不接收保存的连接密钥。按 Esc 会先取消全部停止的确认或关闭错误提示；没有待处理的提示时，按 Esc 或失去焦点只关闭面板。由桌面环境控制窗口位置时，面板可能不在托盘旁显示。
- 在 macOS 上，托盘面板进程从启动时起保持 NSApplicationActivationPolicyAccessory，避免 Dock 图标短暂闪现。主窗口关闭收起到托盘或启用托盘并以 --hidden 启动时，主 NSApp 也会切换为 Accessory；通过托盘、macOS 重新打开事件或二次启动唤回主窗口时，会切回 NSApplicationActivationPolicyRegular 恢复 Dock 图标。显式退出应用（如 Dock 右键退出）会拦截 `applicationShouldTerminate:`，直接停止全部连接并退出，不会被关闭收起到托盘逻辑拦截。
- 托盘菜单读取在线数、运行数、档案数、各档案运行状态和开机自启状态，提供显示窗口、全部启动、全部停止、按档案单行勾选启停（8 个及以内平铺在一级菜单，超过 8 个自动收进子菜单）、开机自启切换和退出入口；状态变化时原地刷新，档案列表变更时重建菜单。
- 开机自启按平台注册：macOS 使用 LaunchAgent，Windows 使用 HKCU Run，Linux 使用 autostart desktop entry。
- 自启命令包含 --hidden，应用以隐藏窗口启动并由托盘接管。
- 系统通知使用 beeep，在连接异常、连接恢复和发现客户端新版本时发送。
- 托盘开关在下次启动时生效，避免运行中销毁 NSStatusItem 导致 Wails 事件循环停止。

## 客户端更新

### 版本来源

- 版本号来自 git tag，去掉前缀 v 后通过 ldflags 注入 buildinfo.Version。
- 仓库标识来自 CI 环境变量 github.repository，并注入 buildinfo.Repo。
- 本地开发构建的 Version 为 0.1.0-dev，Repo 为空，更新状态为 disabled，不访问 GitHub。
- 开发环境可以使用 NPC_GUI_UPDATE_REPO 和 NPC_GUI_UPDATE_API 指向测试 release 源，发布构建会忽略 API 覆盖。

### Release 资产

| 平台 | 资产 |
|---|---|
| macOS arm64 | npc-gui_<version>_darwin_arm64.app.zip |
| macOS amd64 | npc-gui_<version>_darwin_amd64.app.zip |
| Windows amd64 | npc-gui_<version>_windows_amd64.exe |
| Windows amd64 安装器 | npc-gui_<version>_windows_amd64_installer.exe |
| Linux amd64 | npc-gui_<version>_linux_amd64.tar.gz |
| 全部 | checksums.txt |

macOS 更新完整 .app，Windows 和 Linux 更新可执行文件。Windows 便携版 .exe 继续作为自动更新资产；NSIS 安装器把应用安装到 %LOCALAPPDATA%\Programs 并写入当前用户卸载项，因此更新器无需提权即可替换可执行文件。

### 检查、下载与校验

- 客户端通过 GET https://api.github.com/repos/<repo>/releases/latest 查询最新版本。
- latest 响应会缓存到 updates/latest.json，自动检查最多每 24 小时执行一次。
- 版本比较使用 semver，latest 接口排除 draft 和 prerelease。
- 资产按 runtime.GOOS 和 runtime.GOARCH 选择，资产缺失时界面展示 Release 页面。
- 下载阶段使用独立的传输 HTTP 客户端（不设短总耗时超时，但配置 60 秒无数据空闲读超时），实时向前端推送带单调序号的阶段、已下载/总字节、百分比与平滑下载速度，并将文件暂存到 updates/<version>/。
- 取消正在进行的下载会在旧任务完成清理前保持独占与“正在取消”态，退出后干净回退到 available 状态且不误报错误。
- SHA-256 来自 GitHub asset digest 与 checksums.txt；客户端强制校验 64 位十六进制摘要格式，缺失或畸形时均拒绝自动更新。
- zip 和 tar 解压过程限制路径穿越、符号链接和超大文件。
- 更新 helper 在重启新进程前先写入 updates/last-result.json，新进程在前端就绪后的 Bootstrap 中一次性投递更新成功或失败提示，并清理早于当前版本的暂存目录。

### 应用与回滚

1. 用户确认“重启并更新”后，应用先停止所有 npc 进程。
2. 应用使用 `helper --apply-update --target <exe/app> --staged <bin> --staged-app <app> --kind app|binary --old-pid <pid> --relaunch <path>` 启动 helper。
3. helper 等待旧 PID 退出，等待上限为 90 秒。
4. 在 macOS 上，helper 将当前 .app 重命名为 .app.old，把新 .app 复制到目标位置，失败时恢复旧版本。
5. 在 Windows 和 Linux 上，helper 将目标可执行文件重命名为 .old，写入新文件，失败时恢复旧版本。
6. helper 启动新版本，并把结果写入 updates/last-result.json，日志写入 updates/update.log。

macOS 应用位于 AppTranslocation 或只读目录时，客户端拒绝自动更新，并提示用户移动到“应用程序”目录或手动下载。目标目录不可写时，客户端提示手动下载，不尝试提权。

## 构建与发布

### 开发构建

本地开发构建使用 dev 版本号，默认不检查客户端更新。Windows 安装器构建需要 NSIS 提供的 makensis。构建命令如下：

~~~bash
./scripts/build-local.sh
~~~

构建产物包括 macOS 应用包 build/bin/npc-gui.app，以及 dist/npc-gui_<version>_darwin_arm64.app.zip。

发布构建由 CI 注入仓库标识与 tag 版本，命令示例如下：

~~~bash
VERSION=0.1.1 REPO=owner/npc-gui PLATFORM=darwin/arm64 ./scripts/build-local.sh
~~~

### 发布流程

- CI 从 github.repository 读取仓库标识，并注入 buildinfo.Repo。
- 推送到 main 分支、推送 v* 标签或手动触发 Release 工作流时，均会自动执行校验、跨平台构建与 GitHub Release 发布。
- 推送到 main 时，`scripts/resolve-release.mjs` 会跳过已打标签或包含 `[skip release]` 的提交；若 `wails.json` 中的 productVersion 高于最新标签则采用该版本，否则基于最高 semver 标签自动递增（默认 patch +1，支持 `[minor]` / `[major]` 提交标记）。显式版本要求严格 SemVer 且禁止复用指向其他提交的已有标签。
- 发布说明优先截取 `CHANGELOG.md` 中对应版本段落，缺失时自动汇总自上一可达祖先标签以来的 first-parent 提交记录。
- Release 工作流默认采用只读权限，仅在 `publish` 阶段授予写权限；先运行前后端与解析脚本测试，再在 macOS、Windows amd64 和 Linux amd64 runner 上执行构建，并在发布前原子校验或创建指向本次构建提交的标签。
- 发布资产包括 .app.zip、.exe、_installer.exe、.tar.gz 和 checksums.txt，仅当版本号不低于现有最高稳定版本时设为 latest。

## 项目结构

~~~text
npc-gui/
├── app.go
├── main.go
├── internal/
│   ├── model/
│   ├── store/
│   ├── configgen/
│   ├── npcbin/
│   ├── npcrun/
│   ├── update/
│   ├── tray/
│   ├── autostart/
│   ├── notify/
│   ├── buildinfo/
│   └── platform/
├── frontend/
├── build/
├── scripts/
├── docs/
└── .github/workflows/
~~~

## 卸载与清理

- 应用没有独立卸载器，卸载前可以在设置页关闭“开机自启”，以移除对应的 LaunchAgent、Run 项或 autostart 文件。
- 应用数据位于用户数据目录；卸载后可以手动删除该目录，配置、密钥、日志和更新缓存会随之移除。
- 托盘、通知和受管 npc 进程由应用进程管理；应用退出后托盘和通知消失，残留 npc 会在下次启动时清理。
- 如果应用被直接删除且没有关闭开机自启，操作系统登录项会保留，需要手动删除对应文件或注册表项。

## 测试与验收

Go 单测覆盖 store、configgen、ghrelease、npcbin、npcrun、tray、update、autostart 和 helper。前端检查包括 vue-tsc、Vitest 和 Vite 生产构建。发布前的手工验收由 [manual-test.zh.md](manual-test.zh.md) 负责。

## 相关文档

- [business.zh.md](business.zh.md) 记录产品定位、目标用户、业务场景和业务边界。
- [manual-test.zh.md](manual-test.zh.md) 记录发布前的手工验收清单。
- [README.zh.md](../README.zh.md) 记录项目入口、功能和快速开始。
