# SteamOS 游戏模式（实验性）

在 Steam 的游戏详情页点「开始」即可跟踪 LunaBox 中的游戏。只需在桌面模式配置一次；不需要 Decky、root 或常驻窗口。先用一款通过 LunaBox 导入 Steam 的 Proton 游戏验证。

## 首次启用

1. 把本版 AppImage 放在准备长期保留的位置，赋予执行权限。在桌面模式终端执行 `./LunaBox-版本-linux-amd64.AppImage cli steamos enable`。deb/rpm 版用 `lunacli steamos enable`。替换版本或移动 AppImage 后重新执行一次。
2. 打开本版 LunaBox，在游戏详情中手选该游戏的**存档目录**。需要本地副本就启用「自动备份游戏存档」；要跨设备读档，再配置云备份并启用「自动上传游戏存档」及「启动前自动恢复」。游玩记录走另一条通道，需要启用云同步和自动云同步。
3. 从 LunaBox 将这款游戏导入 Steam，按原方式选择 Proton。集成只在 Steam 启动选项中加入包装命令；目标 `.exe`、快捷方式 ID、Proton 前缀和已有启动参数不变。已导入的快捷方式，在 LunaBox 的 Steam 配置中重新保存启动参数即可刷新。
4. 完全退出 LunaBox，切回游戏模式，直接点 Steam 的「开始」。

原生 Steam 游戏：桌面端运行时用 `lunacli detail 游戏名` 查看完整 `ID`，再执行 `lunacli steamos options 游戏ID`，将输出粘到 Steam 属性的启动选项。已有参数时，将**完整的原启动选项**作为最后一个参数传入，例如 `lunacli steamos options 游戏ID 'MANGOHUD=1 %command% -fullscreen'`。AppImage 也可以用 `./LunaBox-版本-linux-amd64.AppImage cli` 代替 `lunacli`。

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
