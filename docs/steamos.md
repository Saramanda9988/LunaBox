# SteamOS 游戏模式（实验性）

在 Steam 的游戏详情页点「开始」即可跟踪 LunaBox 中的游戏。只需在桌面模式配置一次；不需要 Decky、root 或常驻窗口。先用一款通过 LunaBox 导入 Steam 的 Proton 游戏验证。

## 首次启用

1. 把本版 AppImage 放在准备长期保留的位置，赋予执行权限，在桌面模式打开。用「扫描 Steam 库」添加本机游戏，或者在已有的 LunaBox 游戏记录上关联 Steam。
2. 打开本版 LunaBox，在游戏详情中手选该游戏的**存档目录**。需要本地副本就启用「自动备份游戏存档」；要跨设备读档，再配置云备份并启用「自动上传游戏存档」及「启动前自动恢复」。游玩记录走另一条通道，需要启用云同步和自动云同步。
3. 在 **设置 → 本地集成设置 → Steam 游戏模式计时** 点击 **为已入库的 Steam 游戏启用计时**。按钮启用用户级后台，并在当前 Steam 账号的游戏和已有快捷方式上加入计时命令。需要重启 Steam 时整批只确认一次；原有启动参数和 Proton 设置保留。以后新加游戏可再次点击，已配置的游戏会跳过。
4. 完全退出 LunaBox，切回游戏模式，直接点 Steam 的「开始」。

## 重建游戏库、云同步或从旧版升级

等游戏库同步完成后，打开新版 AppImage，在同一分区点 **重新导入计时配置**。这会刷新后台，把旧版带 UUID 和直接调用 `lunacli` 的命令升级为带卸载保护的格式，并移除已删除游戏的 LunaBox 计时命令。它不会重新导入游戏、清空库或改写存档。Steam 正在运行时，确认一次重启即可。**仅替换 AppImage 文件不会更新 Steam 已保存的启动选项。**

程序读取 Steam 中最新的参数，保留前后命令、引号和选项，无法安全识别的命令会原样保留并报告。变更前备份到当前 Steam 用户目录 `config` 下的 `localconfig.vdf.lunabox.bak` 和 `shortcuts.vdf.lunabox.bak`，只备份有改动的文件。

deb/rpm 或手动配置时，可用 `lunacli steamos enable` 安装后台（不会修改游戏的启动选项）。用 `lunacli steamos options 游戏ID '原启动选项'` 生成带保护的启动命令并粘到 Steam 属性中。AppImage 可用 `./LunaBox-版本-linux-amd64.AppImage cli` 代替 `lunacli`。

## 停用或卸载

先退出游戏，打开 **设置 → 本地集成设置 → Steam 游戏模式计时 → 移除 Steam 游戏计时**。即使 LunaBox 游戏库已清空，也会扫描当前 Steam 账号的游戏和快捷方式，只移除可确认属于 LunaBox 的命令。例如原来的 `LANG=C gamemoderun %command% -fullscreen` 会保留。其他账号仍有依赖或有无法处理的启动项时会保留共享组件；否则停用用户级后台和补传定时器，移除对应服务文件、辅助 CLI 和链接。AppImage、游戏存档及待补传的备份不会被删除。

新版启动项包含 `lunabox-steamos-v1` 标记。启动时由 `/bin/sh` 检查 `lunacli` 和指向 LunaBox 的链接；如果任一文件缺失或不可执行，直接执行 Steam 原命令，不计时或同步。游戏或计时后台返回错误不会导致游戏被重复启动。尚未迁移的旧版启动项仍依赖 `lunacli`，请在卸载前重新导入或移除计时。

## 计时与同步

- 包装器从 Steam 环境变量（`SteamAppId`、`SteamGameId`、`STEAM_COMPAT_APP_ID`、`STEAM_COMPAT_DATA_PATH`）获取身份，后台按当前库的 Steam 关联或元数据匹配，必要时参考可执行文件路径。旧版 `--game` 仍可用。未找到唯一记录时直接运行 Steam 原命令，跳过本次计时与存档操作。已经进入存档恢复流程后出现的错误仍会中止启动。
- 用户级 systemd socket 按需启动 `LunaBox --headless`。已打开的桌面端可直接处理包装器请求；后台持有数据库时请在游戏结束、后台退出后再打开桌面端。
- 启动前先检查云端存档，完成恢复后才执行 Steam 原命令。无法查询云端时继续使用本地存档。识别到 Proton 游戏 `.exe` 才开始计时；如使用了不同名的启动器，在 LunaBox 中配置实际游戏进程名。未观测到目标进程时不猜测时长，仍执行退出备份。原生游戏从命令成功执行起算。
- 包装器等待启动器及其由 Linux 接管的后代进程退出。计时使用不含系统挂起时间的单调时钟，不依赖 Gamescope 焦点；在快捷菜单中没有休眠时仍计时。独立于整个启动树的外部进程和长期不退出的辅助进程需按游戏在 Deck 上确认。
- 退出时先结算本地记录并备份手选目录。少于 60 秒不保留时长，但仍按设置备份。网络上传在本地完成后进行。失败任务保存在 `~/.config/LunaBox/backups/.steamos-pending/`；用户级定时器每五分钟尝试一次，可用 `lunacli steamos retry` 立即重试。

## 在 Deck 上验收

1. 直接从 Steam 启动，确认读到预期存档；游玩超过一分钟，保存并退出，检查另一台设备的记录与存档。
2. 再启动一次，中途让 Deck 休眠几分钟。唤醒并退出，确认这几分钟没有计入，且没有重复记录。
3. 断网运行，**一分钟内**修改存档并退出。确认游戏能结束、有新的本地备份；联网后在另一台设备确认存档已更新，没有新增短游玩记录。

查看服务日志：`journalctl --user -u lunabox-game.service -u lunabox-game-retry.service`，详细业务日志在 LunaBox 数据目录的 `logs/`。仅临时停用服务可执行 `systemctl --user disable --now lunabox-game.socket lunabox-game-retry.timer`，它不会清除 Steam 的启动选项。
