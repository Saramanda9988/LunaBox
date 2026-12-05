# Windows 与 macOS 应用内更新

LunaBox 使用独立的更新器（Windows 为程序目录旁的 `LunaBoxUpdater.exe`，macOS 为 `LunaBox.app/Contents/Resources/bin/LunaBoxUpdater`）完成应用内增量更新，不依赖 Velopack 或 Sparkle 运行时 SDK。Windows 便携版/安装版与 macOS `.app` bundle 都保持现有目录布局，数据路径不迁移；下载、重建和 journal 放在系统临时目录，不在应用目录新增更新工作目录。

更新器与资产生成器位于独立 Go module `packages/updater/`（桌面应用通过 `apps/desktop/go.mod` 中的 `replace` 引用）。LunaBox 侧的清单获取、下载和任务调度位于 `packages/backend/updateclient/`，`UpdateService` 只负责接口适配、进度事件与退出调度。

## 更新模型

- LunaBox 继续负责版本检测、代理配置、下载进度和退出前同步。
- `LunaBoxUpdater prepare` 在 LunaBox 运行时重建并验证新文件，不修改应用目录。
- `LunaBoxUpdater commit` 等待 LunaBox 退出，再事务性替换发生变化的文件并重启应用（macOS 通过 `open -n <LunaBox.app>` 重启，并在替换后刷新 bundle 时间戳与清理 `com.apple.quarantine`）。
- 只为上一稳定版本的主二进制（Windows 的 `LunaBox.exe`、macOS 的 `Contents/MacOS/LunaBox`）生成 Zstandard dictionary patch（`.zsdiff`）。源版本或源 SHA-256 不完全匹配时直接选择完整 `.zst`（客户端在连续小版本之间也支持多跳 patch chain）。
- CLI、updater、7z、DuckDB 以及 macOS bundle 内的资源文件不做 patch；它们未变化时不下载，变化时使用各自的完整 `.zst`。
- patch 重建或验证失败时，LunaBox 保持运行并下载主二进制的完整 `.zst` 后重新 prepare。

发布清单包含六个独立 channel：

```text
windows-amd64-portable
windows-amd64-installer
windows-arm64-portable
windows-arm64-installer
darwin-amd64-installer
darwin-arm64-installer
```

## 安全与失败处理

- 清单和每个下载产物必须使用 HTTPS，并记录大小和 SHA-256。
- 清单支持 **Ed25519 签名**（`ReleaseManifest.signature`，覆盖 domain-separated canonical manifest）。正式构建通过 `LUNABOX_UPDATE_SIGNING_PUBLIC_KEY` 注入公钥；macOS 强制要求验签通过（Windows 在注入公钥时也会验签），防止更新源/R2 凭据泄露时被投毒。
- prepare 标记绑定完整 task；prepare 后修改路径、哈希、重启参数等都会使 commit 拒绝执行。
- Windows 的 `LunaBox.exe`、`LunaBoxUpdater.exe` 和 `lunacli.exe` 在替换前通过 Windows Authenticode 校验。
- macOS 在 `prepare` 阶段会将变更文件覆盖到临时克隆的 `LunaBox.app` 上，校验 `Info.plist` 的 `CFBundleIdentifier`（`io.github.saramanda9988.lunabox`）并通过 `codesign --verify --deep --strict` 整包校验，不通过则拒绝进入 `commit`。
- macOS 在开始下载前会检查应用是否位于可写的 `.app` bundle 中，拒绝从 DMG（`/Volumes/`）或 `AppTranslocation` 直接执行自动更新；失败时弹窗会露出 GitHub/Gitee 手动下载兜底按钮。
- updater 只允许修改代码内列出的受管路径（Windows 运行时文件与 macOS `Contents/` 下的已知受管文件），拒绝绝对路径、目录穿越和任意数据文件。
- 每次替换都有 journal 和备份（主二进制最后一个替换）。文件被占用时会在 10 秒内重试，仍无法替换则按逆序回滚，不会强杀用户进程；LunaBox 尚未退出时发生的验证/等待错误不会启动第二个实例，回滚本身失败时也不会冒险启动混合版本。
- Windows 安装版 commit 通过 UAC 提权，仅更新文件和卸载项中的 `DisplayVersion`，不会重建 NSIS uninstaller。
- `duckdb.dll` 和 `7z.dll` 本身没有 Authenticode 签名，其真实性由已签名清单的 SHA-256 约束。

## 发布流程

`apps/desktop/tools/release` 会把 updater 放入 Windows 便携包、NSIS 安装目录以及 macOS `LunaBox.app/Contents/Resources/bin/LunaBoxUpdater`（随后执行 `codesign --force --deep --sign -`）。SignPath 的 portable 和 installer-payload artifact configuration 必须同时签名：

```text
LunaBox.exe
lunacli.exe
LunaBoxUpdater.exe
```

release workflow 会验证 Windows 三者的 Authenticode 签名与 macOS `.app` 的 `codesign --verify --deep --strict`，收集各 channel 的实际运行时文件，生成完整 `.zst`、可选 `.zsdiff` 与 Ed25519 签名的 JSON 清单。若能从 S3 取得上一稳定版的 `LunaBox.exe.zst` 或 `Contents_MacOS_LunaBox.zst`，还会调用官方 `zstd --patch-from` 生成 patch，并用 updater 自己的解码器重建、校验后再发布。

### Ed25519 更新签名密钥配置

生成一对 Ed25519 更新签名密钥：

```bash
go -C packages/updater run ./cmd/lunabox-update-builder --keygen
```

将输出的两项配置到 GitHub Repository Settings → Secrets and variables → Actions：

- **Variable** `LUNABOX_UPDATE_SIGNING_PUBLIC_KEY`：编译期注入客户端 `packages/backend/version.UpdateSigningPublicKey`。
- **Secret** `UPDATE_SIGNING_PRIVATE_KEY`：仅在 `release.yml` 与 `update-test.yml` 生成 manifest 时用于签名。

签名后的便携包和安装包发布到 GitHub Release。完整 `.zst`、可用的 `.zsdiff`、manifest 与版本信息发布到 S3。版本资产先上传，manifest 随后上传，channel 版本信息最后上传。

第一次包含 updater 的版本是 bootstrap 版本：旧版本目录里没有 `LunaBoxUpdater.exe`，必须由用户手动下载或安装一次。从下一个版本开始才能使用应用内更新；第一次生成更新资产时没有旧 `.zst` 基线也属于正常情况，只会发布完整更新。

正式版本源沿用 `sync/version.json`，无需写入 `update_manifest_url`。正式构建会根据 `packages/backend/version.UpdateServiceURL` 与版本号生成清单地址：

```text
<UpdateServiceURL>/v1/releases/<version>/manifest
```

自定义版本源仍可在 `version.json` 中显式提供 `update_manifest_url`。自定义版本源省略该字段时，客户端仅提供 `downloads` 中的公开下载入口。

当前 patch 只覆盖紧邻的上一稳定版本，不做多版本 patch 链。跳版本用户以及任何不匹配官方源文件哈希的用户都会使用完整 `.zst`，不会尝试模糊匹配。

## 测试发布

在 GitHub Actions 中手动运行 `.github/workflows/update-test.yml` 定义的 `Test Update Release`：

1. 使用工作流自带的 branch 下拉框选择要构建的分支。
2. `version` 填不带 `v` 的 `X.Y.Z-test.N`，并确保它在 SemVer 顺序上高于待更新客户端，例如从 `1.10.0` 测试时使用 `1.10.1-test.1`。
3. `previous_tag` 留空时只生成 full 资产；填写已有 release tag 时，会从 S3 下载该版本的 `LunaBox.exe.zst` 并尝试生成 delta。

测试 tag 不会覆盖，成功后会创建 `vX.Y.Z-test.N` pre-release。要验证 delta，先发布并安装 A（例如 `1.10.1-test.1`），再发布 B（例如 `1.10.1-test.2`），且 B 的 `previous_tag` 填 A 的 tag。

每个测试版本的 version JSON 与更新资产保存在 S3，GitHub pre-release 只包含签名后的公开发行包。不要修改正式的 `sync/version.json`；关闭待测试客户端后，在其 `appconf.json` 中将 `update_check_url` 设置为 release notes 给出的测试地址：

- Windows 便携版：程序目录旁的 `appconf.json`
- Windows 安装版：`%APPDATA%\LunaBox\appconf.json`
- macOS：`~/Library/Application Support/LunaBox/appconf.json`

测试 JSON 已显式包含 `update_manifest_url`。测试结束后删除 `update_check_url` 或设为空字符串，即可恢复正式 Cloudflare/Netlify 更新源。

## 更新服务

`apps/update-server/` 是独立 Cloudflare Worker 项目。R2 保存版本资产，D1 保存下载请求和客户端更新事件。部署与对象布局见 `apps/update-server/README.md`。

发布任务需要配置以下 GitHub Variables：

| 名称 | 用途 |
|------|------|
| `UPDATE_PUBLIC_BASE_URL` | Worker 公网地址 |
| `UPDATE_S3_ENDPOINT` | S3 兼容 API 地址 |
| `UPDATE_S3_BUCKET` | 更新资产 bucket |
| `UPDATE_S3_REGION` | S3 region，R2 使用 `auto` |
| `LUNABOX_UPDATE_SIGNING_PUBLIC_KEY` | 更新清单 Ed25519 公钥（base64），注入客户端用于验签 |

发布任务还需要 `UPDATE_S3_ACCESS_KEY_ID`、`UPDATE_S3_SECRET_ACCESS_KEY` 与 `UPDATE_SIGNING_PRIVATE_KEY` 三项 GitHub Secrets。

Windows、macOS 与 Linux 正式包会把 `UPDATE_PUBLIC_BASE_URL` 注入 `packages/backend/version.UpdateServiceURL`。客户端会优先请求 Worker 的 `/version.json`，原有 Pages 与 Netlify 地址继续作为备用来源。Worker 的 `/version.json` 与 `/v1/channels/stable` 读取同一个 R2 对象。
