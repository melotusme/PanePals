# PanePals

可以拖动、散步、打盹的桌面伙伴。macOS 版能把 Claude Code CLI、Claude Magpie、Rex 和 Herdr 的任务状态显示成可点击的气泡。形象从本地文件夹载入，支持同时显示多个角色。没有有效形象包时，程序会显示内置的「芽芽」。

## 安装

从 [最新版本](https://github.com/melotusme/PanePals/releases/latest) 下载适合你的文件。建议安装在当前用户有写入权限的目录，便于自动更新。

| 平台 | 下载和运行 | 提醒支持 |
| --- | --- | --- |
| macOS 13+，Apple 芯片或 Intel | [通用 ZIP](https://github.com/melotusme/PanePals/releases/latest/download/PanePals-macOS.zip) 解压后将 PanePals.app 拖到个人应用程序文件夹，双击启动。通过菜单栏爱心或右键进入设置 | Claude Code CLI、Claude Magpie、Rex、Herdr |
| Windows x64 | 下载 [EXE](https://github.com/melotusme/PanePals/releases/latest/download/PanePals-windows-x64.exe) 到独立文件夹并双击，右键打开菜单 | 独立桌宠 |
| Linux Wayland，支持 layer-shell 的桌面 | 下载 [压缩包](https://github.com/melotusme/PanePals/releases/latest/download/PanePals-linux.tar.gz)，解压到空目录并运行 `bash install-linux.sh`。在应用菜单启动 PanePals。需要 Python 3、PyGObject、GTK4、gtk4-layer-shell 及 OpenSSL 3 | Herdr |

macOS 包采用本地临时签名，未经过 Apple 公证。Windows 包未做 Authenticode 签名。首次打开可能出现系统提示。请确认来源并对照 Release 的 SHA256SUMS 校验下载，保留系统的安全防护。macOS 如遇未识别开发者提示，可在确认可信后通过「系统设置 → 隐私与安全性」单独允许打开。

## 大小与游乐场（Windows 和 macOS）

右键单个角色打开菜单。Windows 的「大小」默认跟随屏幕分辨率，按窗口所在显示器自动选择像素高度。3840 × 2160 默认 448 px，2560 × 1600 默认 320 px，1920 × 1080 默认 182 px。拖至其他屏幕后松手重新计算。另有 14 个固定高度（124 至 1024 px），选择后会记住并在当前屏幕右下方重新排列，受可用屏幕尺寸限制。macOS 爱心菜单的「大小」提供 96 至 768 pt 共 15 档。图片放大后的细节取决于原始 PNG 分辨率。

用「显示」勾选参与的角色。进入「游乐场」子菜单，只显示一个时可以单独玩，显示两个时共用同一套器材。右键点谁，谁先滑或坐秋千。超过两个时，搭档为目录顺序中第一个其他可见角色，想指定一对时只显示这两个。点击游乐场可提前结束，播放结束后恢复原来的桌面位置。

| 场景 | 单人玩法 | 双人玩法 |
| --- | --- | --- |
| 荡秋千 | 坐在摆动的秋千上 | 搭档在秋千回摆时上前推 |
| 滑滑梯 | 登梯、滑下、挥手 | 排队登梯，先滑下的角色让开出口 |
| 跳蹦床 | 落地压低蹦床，再弹起 | 两人牵手试跳，逐渐跳高再轻落地 |
| 挖沙 | 铲沙堆起小丘 | 轮流挖沙，小螃蟹从沙堆上探头 |
| 堆沙堡 | 建城门、塔楼、插旗 | 合作垒起沙堡，完工后一起挥手 |
| 放风筝 | 助跑、放线 | 一人托起风筝，一人拉线跑，风筝随风升降 |
| 丢沙包 | 向上抛起再接住 | 两人交替蓄力、抛出和接住沙包 |

## 双人搭档（Codex 和 Orca）

显示两位角色后，选择「安装双人组合到 Codex」，在支持本地形象的客户端刷新或重启并选择「双人搭档 · 默契版」。也可点「导出双人组合给 Orca」，从 Orca 宠物菜单导入导出目录下 `duo-*.codex-pet` 中的 `pet.json`。已有单人形象和旧组合保留。内容相同的重复导出会复用组合，同名文件发生冲突时保留原文件。

组合由本机的两套 24 帧 PNG 合成，作为单个可选项占用一个桌宠位置，使用 1536 × 1872 WebP 的九行标准动作表，支持双人走动、击掌、牵手跳跃等。两个角色共享客户端给单个桌宠分配的尺寸与动画状态。带器材的游乐场由 PanePals 独立窗口播放。Linux 版当前保留原有独立动作。

## 提醒和跳转

**显示终端层级** 默认关闭，新装和从旧版升级均生效。macOS 在菜单栏爱心或桌宠右键菜单中设置，Linux 在桌宠右键菜单中设置。关闭后，气泡、悬浮提示、跳转错误和菜单隐藏终端工具名，Rex 和 Herdr 的提醒开关分别显示为「终端窗口」和「终端面板」。开启后恢复工具名。切换立即更新当前气泡，不改变提醒来源、排队和跳转。点击打开的应用窗口及其他应用自己的通知仍可能显示工具名。

终端集成默认关闭。在 Mac 菜单中分别开启。Rex 需要本机客户端、CLI 和服务器，在 Rex 的 Settings → General 中自行决定是否允许 Remote Control。此选项允许客户端接收控制命令。保持关闭时可接收事件，无法通过客户端指令切换会话。应用不会修改这项权限。

- Rex 监听程序状态、响铃和桌面通知。点击正文会重新查询当前分屏所属会话和窗口，向本机客户端发送 session.select，聚焦分屏并回读结果。目标已关闭时可点叉清除。没有上报状态的普通命令可能没有完成提醒。
- Mac 气泡保留至成功跳转、关闭或清空。相同目标更新原气泡，多个目标可点右上角的数量轮换。提醒仅保存在运行内存中，退出程序会清空。
- Herdr 每三秒轮询默认会话，可能漏掉短暂状态。点击后请求 agent focus，承载它的终端可能需要手动前置。

### Claude Code CLI 和 Claude Magpie（macOS）

在菜单栏爱心中分别开启「Claude CLI 桌宠提醒」和「Claude Magpie 桌宠提醒」。打开后从当前状态开始，已有空闲会话不补发历史提醒。气泡显示会话标识末四位，实际跳转使用完整标识。多条提醒可轮换，同一会话的新状态会更新原气泡。

- **Claude Code CLI** 读取本机交互会话的状态。推荐使用 Rex，开启其 Remote Control 后可跨会话、窗口和分屏返回原进程。点击时重新核对进程、启动时间和会话 ID，旧进程结束后不自动重开。Terminal 和 iTerm2 直接运行的本地会话会尝试按 tty 选择标签页，可能需要允许自动化。其他终端、SSH 和未适配的复用器无法保证定位。CLI 从忙碌回到空闲表示本轮结束，不代表每个工具调用都成功。
- **Rex → Herdr → Claude** 在 macOS 上开启「Claude CLI 桌宠提醒」即可。支持本机 Herdr 默认会话与命名会话，要求 Herdr 能识别前台 Claude、只有一个连接该会话的本地客户端、Rex 已开启 Remote Control。点击时核对 Claude 进程、Herdr 前台进程和本机 Unix 套接字连接，切换 Rex 窗口及分屏，再聚焦并回读 Herdr 面板。连接不唯一、进程结束或无法验证时保留气泡。已用 Herdr 0.9.5 测试。
- **项目与去重** 默认气泡显示「Claude · example · ABCD ↗」，开启「显示终端层级」后可见「Claude · Rex › Herdr · example · ABCD ↗」。项目名取自 CLI 工作目录的最后一级，可单独取消「Claude CLI 提醒显示项目名」以仅显示「Claude · ABCD ↗」。隐藏层级时，含有独立 Rex 或 Herdr 字样的项目名也会省略。同一项目的不同 Claude 会话分别排队。识别到对应目标时合并 Rex 和默认 Herdr 的重复提醒，后到的普通通知抑制 4 秒。共享分屏的 Rex 错误单独保留。
- **Claude Magpie** 支持由 Magpie 创建的独立 Claude Desktop 启动器中的本地 Code 会话。点击后向启动器内的客户端发送精确的本地会话链接，回读该会话的聚焦时间。已归档、标识冲突或未确认聚焦时保留提醒供重试。普通 Claude 聊天、Cowork、云端会话不在支持范围。
- **本地数据** 每约 0.7 秒检查会话状态文件。CLI 默认使用 `~/.claude/sessions`，也支持启动 PanePals 时指定 `CLAUDE_CONFIG_DIR`。Magpie 使用 `~/.claude-magpie-desktop/sessions` 和 `~/Library/Application Support/Claude-Magpie-3p/claude-code-sessions`。仅在本机处理项目目录、定位所需的标识、进程、连接、状态和时间字段，不修改 Claude 配置、Hooks、API 地址或会话文件。关闭相应开关即可停止监听。
- **兼容性** 依赖客户端提供的本地状态字段和深链。短暂的中间状态可能漏过。已在 Claude Code 2.1.353 和 Claude Magpie 内置 Claude Desktop 18.57950.2 上验证，其他版本可能有差异。

## 添加形象

Mac 在爱心菜单选择「添加本地形象…」，可多选已解压的文件夹。同名但内容不同的包会保留原文件。也可直接将新文件夹放入以下目录，Mac 选择「重新载入形象」，其他平台重启程序。

| 平台 | 形象目录 |
| --- | --- |
| macOS | `~/Library/Application Support/PanePals/Packs/` |
| Windows | `%LOCALAPPDATA%\PanePals\Packs` |
| Linux | `~/.local/share/panepals/Packs/` |

每个目录代表一个角色。目录名和 pet.json 的 id 一致，以小写字母或数字开头，可含下划线和短横线，总长不超过 64。displayName 为 1 至 40 个字符的可读名称。例如在 mint 目录中放入如下 pet.json 和 24 张透明 PNG。

```json
{"id":"mint","displayName":"薄荷"}
```

图片文件名为 0.png 到 23.png，建议尺寸 384 × 416，每张不超过 4 MiB，宽高不超过 1024 像素。按下表安排动作。完整示例由 [生成脚本](tools/sprout.py) 绘制，输出在 `.build/sprout`。

| 帧编号 | 动作 |
| --- | --- |
| 0–2 | 待机、眨眼、微笑 |
| 3–5 | 挥手两帧、打招呼 |
| 6–8 | 打哈欠、睡觉、送心 |
| 9–14 | 向右走六帧 |
| 15–17 | 跳跃 |
| 18–20 | 躲藏 |
| 21–23 | 工作 |

可选的配套包需要符合目标应用的 pet.json 和 spritesheet.webp。Mac 和 Windows 菜单支持将兼容文件导出到 Codex 本地 pets 目录或 Orca 导入文件夹。目标应用须支持本地宠物，具体功能取决于版本。仅有 24 帧 PNG 与基础 pet.json 也能参加游乐场并导出双人组合。自定义形象请将第 16 帧画成站立举起双手、两手分别在画面两侧靠上的姿势，以便牵手时对齐。

## 隐私和更新

没有账号、遥测或云端形象同步。程序只在本机解析终端事件，气泡使用通用状态文案。请只导入可信形象包。形象、设置、窗口位置和终端消息不会发往更新服务器。向其他应用导出形象后，该应用自行管理数据。

后台更新默认开启，可从菜单关闭。程序启动约 30 秒后检查一次，此后运行期间每 6 小时检查。请求 GitHub Releases 的 update.json 及对应平台文件，无需登录。GitHub 及其下载服务会收到常规网络请求信息，包括 IP 地址。应用使用内置 Ed25519 公钥校验文件名、版本和 SHA-256 摘要，仅安装校验通过的更高版本。Mac 有未处理提醒时推迟安装。Windows 替换 EXE，Linux 更新 panepals.py，Mac 替换整个应用包。网络、空间或写入权限不足会影响自动更新。首次安装和不含更新器的旧版本需要手动安装。

## 构建与发布

在装有 macOS 命令行工具、Go 1.24+、Python 3 与 Pillow 的 Mac 上运行 `bash tools/build.sh`。产物位于 dist，包含 macOS 双架构包、Windows x64 应用和 Linux 脚本与安装包。构建只使用源码和程序绘制的默认形象。游乐场和组合生成器使用 Go 模块，首次编译需要获取 go.sum 中锁定的依赖。第三方许可见 [THIRD_PARTY.md](THIRD_PARTY.md)。Mac 程序的 `--verify` 检查事件解析、聚焦回读和形象包加载。

维护者在 VERSION 中填写三段式版本号。使用 OpenSSL 3 及保存在仓库外的 Ed25519 私钥运行 `python3 tools/sign.py /path/to/key.pem`，按允许列表签署发布文件。签名消息依次为文件名、版本号和小写十六进制 SHA-256，以单个 LF 分隔，末尾无换行。发布前验证签名和摘要，连同 update.json 和 SHA256SUMS 一起上传。独立分发的衍生版本需同步更换三端的更新地址、公钥和签名脚本的公钥校验值。
