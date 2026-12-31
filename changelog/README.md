# 更新日志规范

自桌面端 `2.3.0` 起，LunaBox 的更新日志按产品与版本拆分存放，避免桌面端与插件 SDK 的变更混在同一个大文件中：

```text
changelog/
├── desktop/
│   └── v2.3.0/
│       └── zh-CN.md
└── plugin-sdk/
    └── v1.2.0/
        └── zh-CN.md
```

`<= 2.2.0` 的历史桌面端版本记录归档于仓库根目录的 [`CHANGELOG.md`](../CHANGELOG.md)。

## 文件格式

每个版本的 `zh-CN.md` 均不包含版本号一级标题，结构如下：

```markdown
> [!IMPORTANT]
> 可选的顶部提示块（支持 `NOTE`、`TIP`、`IMPORTANT`、`WARNING`、`CAUTION`），
> 会同时渲染在 GitHub Release 与桌面端应用内更新弹窗中。

## 破坏性变更

- 可选章节，仅在存在不兼容变更时保留

## 新增

- 新增功能说明

## 优化

- 优化项说明

## 修复

- 修复项说明
```

校验规则（由 `.github/scripts/changelog.mjs` 执行）：

- 顶部前言（首个 `## ` 标题之前）可选，支持普通段落与 GitHub Alert（`> [!IMPORTANT]` 等）。
- 二级标题仅允许按顺序使用：`破坏性变更` → `新增` → `优化` → `修复`。
- 允许省略没有内容的章节（例如补丁版本只写 `## 修复`），但至少包含一个非空章节。

## 常用命令

- 同步桌面端当前版本日志到 `sync/version.json`：

  ```bash
  pnpm changelog:sync
  # 如需同时更新发布日期：
  node .github/scripts/changelog.mjs sync-version-json --date 2026-12-31
  ```

- 校验 `sync/version.json` 与当前版本 `changelog/desktop/v<version>/zh-CN.md` 是否一致：

  ```bash
  pnpm changelog:check
  ```

- 预览 GitHub Release 渲染结果（桌面端或插件 SDK）：

  ```bash
  node .github/scripts/changelog.mjs render desktop 2.3.0
  node .github/scripts/changelog.mjs render plugin-sdk 1.2.0
  ```
