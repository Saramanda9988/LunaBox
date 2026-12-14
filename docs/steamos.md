# SteamOS 游戏模式（实验性）

在 Steam 的游戏详情页点「开始」即可跟踪 LunaBox 中的游戏。只需在桌面模式配置一次；不需要 Decky、root 或常驻窗口。先用一款通过 LunaBox 导入 Steam 的 Proton 游戏验证。

## 首次启用

1. 把本版 AppImage 放在准备长期保留的位置，赋予执行权限，在桌面模式打开。用「扫描 Steam 库」添加本机游戏，或者在已有的 LunaBox 游戏记录上关联 Steam。
2. 打开本版 LunaBox，在游戏详情中手选该游戏的**存档目录**。需要本地副本就启用「自动备份游戏存档」；要跨设备读档，再配置云备份并启用「自动上传游戏存档」及「启动前自动恢复」。游玩记录走另一条通道，需要启用云同步和自动云同步。
3. 在 **设置 → 本地集成设置 → Steam 游戏模式计时** 点击 **为已入库的 Steam 游戏启用计时**。按钮启用用户级后台，并在当前 Steam 账号的游戏和已有快捷方式上加入计时命令。需要重启 Steam 时整批只确认一次；原有启动参数和 Proton 设置保留。查看面板上的启用、跳过及失败结果。新增入库游戏、升级或移动 AppImage 后可再次点击。
4. 完全退出 LunaBox，切回游戏模式，直接点 Steam 的「开始」。

deb/rpm 或希望手动配置时，仍可执行 `lunacli steamos enable`。原生 Steam 游戏用 `lunacli detail 游戏名` 查看完整 `ID`（桌面端需运行），再用 `lunacli steamos options 游戏ID '原启动选项'` 生成需要粘到 Steam 属性的命令。AppImage 可用 `./LunaBox-版本-linux-amd64.AppImage cli` 代替 `lunacli`。

## 计时与同步

- 用户级 systemd socket 按需启动 `LunaBox --headless`。已打开的桌面端可直接处理包装器请求；后台持有数据库时请在游戏结束、后台退出后再打开桌面端。
- 启动前先检查云端存档，完成恢复后才执行 Steam 原命令。无法查询云端时继续使用本地存档。识别到 Proton 游戏 `.exe` 才开始计时；如使用了不同名的启动器，在 LunaBox 中配置实际游戏进程名。未观测到目标进程时不猜测时长，仍执行退出备份。原生游戏从命令成功执行起算。
- 包装器等待启动器及其由 Linux 接管的后代进程退出。计时使用不含系统挂起时间的单调时钟，不依赖 Gamescope 焦点；在快捷菜单中没有休眠时仍计时。独立于整个启动树的外部进程和长期不退出的辅助进程需按游戏在 Deck 上确认。
- 退出时先结算本地记录并备份手选目录。少于 60 秒不保留时长，但仍按设置备份。网络上传在本地完成后进行。失败任务保存在 `~/.config/LunaBox/backups/.steamos-pending/`；用户级定时器每五分钟尝试一次，可用 `lunacli steamos retry` 立即重试。

## 在 Deck 上验收

1. 直接从 Steam 启动，确认读到预期存档；游玩超过一分钟，保存并退出，检查另一台设备的记录与存档。
2. 再启动一次，中途让 Deck 休眠几分钟。唤醒并退出，确认这几分钟没有计入，且没有重复记录。
3. 断网运行，**一分钟内**修改存档并退出。确认游戏能结束、有新的本地备份；联网后在另一台设备确认存档已更新，没有新增短游玩记录。

查看服务日志：`journalctl --user -u lunabox-game.service -u lunabox-game-retry.service`，详细业务日志在 LunaBox 数据目录的 `logs/`。停用时先退出游戏，再执行 `systemctl --user disable --now lunabox-game.socket lunabox-game-retry.timer`；在 Steam 中恢复原启动选项后即可移除用户目录下的 `lunabox-steamos` 辅助程序。
