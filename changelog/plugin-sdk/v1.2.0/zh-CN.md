> [!IMPORTANT]
> 本版本新增的组件、动画、拖拽与宿主 API 需要配合 **LunaBox Desktop 2.3.0** 及以上版本使用。如需在低版本宿主上运行，请在 `plugin.json` 中合理声明 `minHostVersion`。

## 破坏性变更

- 移除 `LayoutProps.onContextMenu` 右键菜单事件支持及宿主右键事件派发；如需上下文操作菜单，请改用 `DropdownMenu` 或 `Popover`

## 新增

- **布局与容器组件**：新增 `VirtualList`、`VirtualGrid`（视口追踪虚拟滚动）、`Split`（可调分栏）、`Popover`（浮层）、`Modal`（独立声明式弹窗）、`Marquee`（跑马灯）与 `ErrorBoundary`（错误边界）
- **展示与表单组件**：新增 `RichText`、`Link`、`Chart`、`SVG`、增强 `Table`；新增与 LunaBox 原生风格一致的表单控件 `Slider`、`RangeSlider`、`Segmented`、`RadioGroup`、`DateInput`、`ColorPicker`、`Combobox`
- **运行时 Hooks 与 Context**：新增 `useCallback`、`useReducer`、`createContext`、`useContext`，并新增布局与 Hooks 综合示例 `demos/layout-and-hooks.tsx`
- **布局、交互与动画系统**：
  - 升级 `Grid` 为原生轨道与放置语义（`colSpan` / `rowSpan` / `colStart` / `rowStart` / `justifySelf`），新增 `FlexItemProps` 并完善 Flex / Box 布局属性
  - 新增 `position: 'sticky'` 粘性定位、静态变换（`translateX` / `translateY` / `scale` / `rotate` / `transformOrigin`）、`hidden` / `invisible` 可见性、`ScrollArea` 吸附滚动与 `Image` `objectPosition`
  - 新增原生悬停与光标样式（`cursor`、`hover`、`groupHover`、`onHoverChange`）、声明式状态过渡（`transition`）、进入/退出动效（`enter` / `exit` / `childExit`）及跨节点共享 `layoutId` 动画
  - 新增外部文件拖入（`onDropFiles`、`onFileDragOver`、`fileDragOver`）与窗口内拖拽（`dragData`、`dropAccept`、`onDrop`、`onDragOverChange`、`dragOver`）
- **自定义启动方式与详情页工具栏插槽**：新增 `ctx.launchers.registerMode()` 注册顶层启动方式，新增 `game.detail.toolbar` 详情页插槽
- **宿主交互、文件与压缩包 API**：
  - 新增 `ctx.ui.prompt()`、`ctx.ui.openFile()`、`ctx.ui.openDirectory()`、`ctx.ui.saveFile()` 对话框，以及 `ctx.ui.getRoute()` / `ctx.ui.onNavigate()` 路由感知
  - 新增 `ctx.clipboard.readText()` / `writeText()` 剪贴板与 `ctx.notifications.send()` 系统通知
  - 新增 `ctx.theme.getMode()` / `setMode()` 主题模式切换（`onChange` 回调同步携带 `mode`）
  - 新增 `ctx.fs.readBytes()`、`writeBytes()`、`copy()`、`rename()`、`watch()` 文件监听与 `ctx.archive.extract()` / `zip()` 压缩包操作
- **站点账号授权与托管令牌**：新增 `ctx.accounts.list()`、`ctx.accounts.get()` 与 `ctx.accounts.getToken()`，统一暴露 Bangumi、Hikarinagi、鲲 Galgame 与 VNDB 的授权状态、账号信息与托管访问令牌（支持过期自动刷新、`forceRefresh` 强制刷新与现成的 `Authorization` 请求头值，不暴露客户端密钥与 refresh token）；`ctx.metadata.getAuthToken()` 同步补齐 `'bangumi'` 与 `'vndb'` 支持
- **配置表单、游戏查询与元数据扩展**：
  - `ConfigFieldSchema.type` 新增 `'file'`、`'directory'`、`'textarea'`、`'color'`、`'multi-enum'` 字段类型（支持 `filters`、`rows`、`presets`）
  - `GameListQuery` 新增 `search_summary`、`statuses`、`metadata_sources`、`source_id`、`company`、`category_id` / `category_ids`、`min_rating` / `max_rating`、`release_date_from` / `release_date_to` / `release_year`、`is_nsfw`、`has_path` / `has_save_path` / `has_cover`、`played`、`launch_mode`、`tag_match` 等筛选条件
  - 插件元数据搜索接口支持按单个或多个来源筛选查询
- **CLI 与文档工具**：`lunabox-plugin` 源码检查新增 `@deprecated` SDK API 与属性的弃用警告，支持检查 `fetch` 中 `FormData` / `Blob` 用法并提供更严格的类型校验

## 优化

- 将 `Stack`（建议改用 `Box`）、`Card`（建议改用 `Column` / `Box` 配合 `surface="card"`）和 `HeroBanner`（建议用基础布局组件自由组合）标记为 `@deprecated`，并更新 `demos/game.detail.hero.tsx` 示例
- 升级 `esbuild` 依赖至 `^0.28.2`

## 修复

- 配合宿主修复空分类、空标签、空游玩记录及元数据查询在序列化时可能返回 `null` 而非空数组的问题
