# LunaBox 移动端

LunaBox 使用 Flutter 为 Android 和 iOS 提供独立的本地游戏库。首版支持文件夹导入、VNDB 和 Bangumi 元数据检索、封面缓存和游玩统计。在 Android 13 及以上版本的 arm64 设备上，Umeshu 可以启动本地 Windows 游戏并记录游玩时长。iOS 共用游戏库与统计界面，详情页会显示启动功能的系统要求。未签名 IPA 的分发留待后续版本。

## 本地开发

使用 Flutter 3.50.1，在 `apps/mobile` 目录执行命令。移动端单独管理 Dart 依赖。默认从 Umeshu 的 Git 仓库获取插件。开发两个项目时，将 LunaBox 和 umeshu 放在同一父目录，复制本地依赖配置即可使用相邻仓库中的插件。

```sh
cp pubspec_overrides.yaml.example pubspec_overrides.yaml
flutter pub get
dart run build_runner build --delete-conflicting-outputs
flutter gen-l10n
flutter analyze
flutter test
find lib test -name '*.dart' ! -name '*.g.dart' ! -path 'lib/l10n/generated/*' -print0 | xargs -0 dart format
```

仓库根目录提供 `pnpm mobile:get` 和 `pnpm mobile:check`。依赖覆盖文件仅用于本机开发。提交数据库或翻译变更时，应包含 Drift 生成文件和 `lib/l10n/generated` 中对应的文件。CI 会重新生成并比较内容。

在 macOS 上运行测试时，Drift 使用系统 SQLite。Pub 缓存齐备后，可用 `pnpm mobile:get --offline` 安装依赖。如果测试环境限制本机端口监听，可执行 `pnpm mobile:check --experimental-faster-testing`，使用 Flutter 3.50.1 的轻量引擎运行同一套测试。

### Android 构建

安装 JDK 17、Android SDK 及 Flutter 指定的 NDK。构建 APK 时，Gradle 需要取得一体化 AAR `io.umeshu:umeshu-runtime`（已内置 Wine、FEX、DXVK、cnc-ddraw 与 Turnip 运行组件）。使用 Umeshu 的 Android CI 产物时，解压 `umeshu-maven-repo`，将环境变量指向其中包含 `io/umeshu` 的目录。

```sh
export UMESHU_MAVEN_REPO=/absolute/directory/umeshu-maven-repo
flutter build apk --target-platform android-arm64
```

也可在 Umeshu 的 `platforms/android` 工程准备好原生组件后，执行 `./gradlew :umeshu:publishToMavenLocal`。LunaBox 的 Gradle 工程会读取本机 Maven 仓库。应用首次启动会自动解压内置运行组件，设置页会展示各内置组件状态，并在高级选项中保留单组件文件/ZIP 覆盖入口（例如替换自定义 Turnip 驱动或 MIDI 音色库）。游戏详情页可配置单游戏的触控模式、快进方式、缩放、帧率上限、图形后端、文本编码与游戏内悬浮控制栏。Android 的所有文件访问权限用于读取游戏目录，面向 GitHub APK 分发。

## 代码结构

采用 Feature-first 分层组织，跨层和跨业务包仅通过公开入口文件（barrel）引用：

| 目录 | 职责 |
| --- | --- |
| `lib/app` | 应用根组件与 GoRouter 路由装配 |
| `lib/components/ui` | 全局共享且业务无关的原子 UI 组件 |
| `lib/theme` | 主题、强调色与动效时长配置 |
| `lib/db` | Drift 表定义与 SQLite 数据库连接 |
| `lib/stores` | 跨页面共享应用状态、偏好持久化与基础 DI |
| `lib/features/library` | 游戏库、目录导入、元数据检索、封面缓存与状态选择 |
| `lib/features/launcher` | Umeshu 启动计划、单游戏启动设置、游玩时长追踪与会话仓储 |
| `lib/features/game_detail` | 游戏详情页及其子区块组件 |
| `lib/features/statistics` | 游玩统计汇总、每日图表与排行榜 |
| `lib/features/settings` | 外观设置、运行环境状态、组件覆盖与权限设置 |
| `lib/l10n` | 中文、英文 ARB 资源、生成文件与本地化工具 |
| `test` | 内存数据库、启动与计时、元数据样本及界面测试 |

从游戏库导入时，可指定单款游戏目录，也可选择一个包含多个游戏目录的上级目录。扫描器检查游戏目录及其下两层子目录，以可执行文件为准，并按目录去重。启动时使用游戏 UUID 作为 Umeshu prefix 标识，每次游玩另行分配会话 UUID。

## 数据与后续同步

`games`、`play_sessions` 和 `game_metadata_sources` 分别对应桌面同步实体 `game`、`play_session` 和 `game_metadata_source`。沿用桌面的 UUID、状态值和来源值；别名采用 JSON 数组，评分采用十分制，时间戳保存为 UTC。元数据关联采用游戏 ID 与来源类型的组合主键。封面本地位置保存在 `cover_url`，原始地址保存在 `cover_source_url`。`path` 相对于 `game_directory`。

`game_launch_profiles` 保存设备专用的识别结果、启动设置和 prefix 标识。首版数据保存在本机。未来同步可复用前三张表的实体标识，导入到其他设备时应重新关联设备目录与封面缓存。

Umeshu 进入运行状态时创建记录，`end_time` 初值等于 `start_time`。运行中 `duration` 留空，每隔至少 30 秒更新一次活动时间。退出时计算秒数。如果进程中断，下次启动按最后一次活动时间结束该记录。统计图依照设备所在时区的日历日期划分跨日游玩时段。

## 依赖

| 依赖 | 用途 |
| --- | --- |
| `flutter`、`flutter_localizations`、`intl` | 界面、系统控件翻译、日期与时间格式 |
| `flutter_riverpod` | 管理数据库、启动器和页面订阅 |
| `go_router` | 底部导航及带游戏 ID 的详情页 |
| `drift`、`drift_flutter` | 类型化 SQLite 查询与移动端数据库连接 |
| `path_provider` | 定位封面缓存和本机设置目录 |
| `http` | 元数据与封面 HTTP 请求 |
| `file_picker`、`permission_handler` | 选择目录和组件文件、请求 Android 存储权限 |
| `package_info_plus` | 读取关于页与 HTTP User-Agent 使用的应用版本 |
| `uuid` | 生成游戏、会话和缓存文件的标识 |
| `fl_chart` | 展示近 7 天或 30 天的每日游玩时长 |
| `umeshu` | 在 Android 上识别游戏、管理运行组件并启动游戏 |
| `flutter_test`、`flutter_lints` | 自动化测试与静态检查 |
| `drift_dev`、`build_runner` | 从表定义生成数据库代码 |
