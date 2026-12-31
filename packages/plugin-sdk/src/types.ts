export type Disposer = () => void;

export type LocalizedString = string | Record<string, string>;

/**
 * 独占类别：同一类别的插件同时只能启用一个，启用其中一个时宿主自动停用同类的其他插件。
 *
 * - `theme`：完整主题（重新配色整个宿主）。只微调几项颜色、注册字体或装饰的插件不要声明，可以和完整主题叠加。
 * - 其余类别以宿主路由命名，插件会改写该页面的大部分内容时必须声明：
 *   `home`（/）、`library`（/library）、`stats`（/stats）、`categories`（/categories）、
 *   `downloads`（/downloads）、`settings`（/settings）、`game`（/game/{id}）。
 *
 * `page.*` 整页接管需要对应的独占类别，`page.category` 和 `page.categories` 共用 `categories`。
 * 注册 `game.detail.hero` 需要声明 `game`。
 */
export type ExclusiveCategory =
  | 'theme'
  | 'home'
  | 'library'
  | 'stats'
  | 'categories'
  | 'downloads'
  | 'settings'
  | 'game';

/**
 * 插件版本支持的操作系统与 CPU 架构。
 */
export type PluginPlatform = `${'darwin' | 'linux' | 'windows'}-${'amd64' | 'arm64'}`;

/**
 * 插件清单（plugin.json）类型定义。
 */
export interface PluginManifest {
  /** 唯一插件 ID（小写字母开头，仅含小写字母、数字与连字符） */
  id: string;
  /** SemVer 版本号，例如 "1.0.0" */
  version: string;
  /** 插件 API 主版本（当前为 1） */
  apiVersion: number;
  /** 省略表示全平台。声明时至少提供一个平台。 */
  platforms?: PluginPlatform[];
  /** 兼容的 LunaBox 宿主版本范围 */
  engines?: {
    lunabox?: string;
  };
  /** 插件入口文件（相对插件根目录，默认 "main.js"） */
  main?: string;
  /** 多语言插件名称（如 { "zh-CN": "...", "en-US": "..." }） */
  name: Record<string, string>;
  /** 多语言插件简介 */
  description?: Record<string, string>;
  /** 作者名称 */
  author?: string;
  /** 插件主页链接 */
  homepage?: string;
  /** 源码仓库链接 */
  repository?: string;
  /** 开源许可证标识（如 "MIT"） */
  license?: string;
  /**
   * 插件图标：支持相对插件目录的图片路径（如 "assets/icon.svg" / "icon.png"）
   * 或内置 MDI 图标名（如 "timer-outline"、"robot-happy"）。
   */
  icon?: string;
  /** 可选图标背景色（如 "#fef2f2"），为空时使用主题默认底色 */
  iconBg?: string;
  /** 插件关键词标签 */
  keywords?: string[];
  /** 独占类别（见 {@link ExclusiveCategory}）：同类插件同时只能启用一个 */
  exclusive?: ExclusiveCategory[];
}

export type SpacingToken = 'none' | 'xs' | 'sm' | 'md' | 'lg' | 'xl' | number;
export type MarginToken = SpacingToken | 'auto';
export type BorderWidthToken = boolean | number;
export type BorderStyleToken = 'solid' | 'dashed';
export type RadiusToken = 'sm' | 'md' | 'lg' | 'full' | number;
export type RadiusValue = RadiusToken | [RadiusToken, RadiusToken, RadiusToken, RadiusToken];
export type SurfaceToken = 'glass' | 'glass-card' | 'panel' | 'card' | 'chip' | 'subtle';
export type AlignToken = 'start' | 'center' | 'end' | 'stretch' | 'baseline';
export type GridAlignToken = 'start' | 'center' | 'end' | 'stretch';
export type GridFrValue = `${number}fr`;
export type GridTrackSpec =
  | number
  | 'auto'
  | 'fit-content'
  | GridFrValue
  | { fixed?: number; fr?: number; fitContent?: boolean; min?: number; minContent?: boolean };
export type JustifyToken = 'start' | 'center' | 'end' | 'between' | 'space-between' | 'around' | 'space-around' | 'evenly' | 'space-evenly';
export type AlignContentToken = JustifyToken | 'stretch';
export type OverflowToken = 'visible' | 'hidden' | 'clip' | 'clip-x' | 'clip-y';
export type ScrollDirection = 'vertical' | 'horizontal' | 'both';
export type PercentValue = `${number}%`;
export type SizeValue = number | 'full' | PercentValue;
export type PositionToken = 'relative' | 'absolute' | 'sticky';
export type OffsetValue = number | PercentValue;
export type EasingToken = 'linear' | 'ease-in' | 'ease-out' | 'ease-in-out';
export type SpringPresetToken = 'smooth' | 'snappy' | 'bouncy';
export type TransitionPropertyToken = 'all' | 'position' | 'size' | 'width' | 'height' | 'colors' | 'shadows';
export type TransformOriginValue = [number, number] | { x?: number; y?: number };
export type ScrollSnapToken = 'none' | 'mandatory' | 'proximity';
export type SnapAlignToken = 'start' | 'center' | 'end';
export type ImageFitToken = 'cover' | 'contain' | 'fill' | 'scale-down' | 'none';
export type ObjectPositionKeyword =
  | 'center'
  | 'top'
  | 'bottom'
  | 'left'
  | 'right'
  | 'top-left'
  | 'top-right'
  | 'bottom-left'
  | 'bottom-right';
export type ObjectPositionValue = ObjectPositionKeyword | [number, number] | { x?: number; y?: number };
export type TextSizeToken = 'xs' | 'sm' | 'base' | 'lg' | 'xl' | '2xl' | '3xl' | '4xl' | number;
export type FontWeightToken = 'normal' | 'medium' | 'semibold' | 'bold';
export type ToneToken =
  | 'default'
  | 'muted'
  | 'faint'
  | 'strong'
  | 'brand'
  | 'accent'
  | 'success'
  | 'warning'
  | 'danger'
  | 'light'
  | 'light-muted';
export type ButtonVariant = 'secondary' | 'primary' | 'danger' | 'ghost';
export type ButtonSize = 'sm' | 'md' | 'lg';

/** 宿主主题支持的语义色板令牌（亦可附加 "@0.5" 透明度后缀或传入十六进制色值） */
export type ColorToken =
  | 'transparent'
  | 'white'
  | 'black'
  | 'appBg'
  | 'fadeBg'
  | 'scrim'
  | 'panelBg'
  | 'panelBorder'
  | 'cardBg'
  | 'cardBorder'
  | 'chipBg'
  | 'divider'
  | 'text'
  | 'textStrong'
  | 'textMuted'
  | 'textFaint'
  /** 实心强调色（跟随主题插件的 accent；默认是宿主紫色） */
  | 'primary'
  | 'brand'
  /** 浅底上的强调文字 / 图标（跟随 accentText） */
  | 'accent'
  | 'accentText'
  /** 柔和强调底（选中、标签）与其上的文字 */
  | 'accentSoft'
  | 'accentSoftText'
  | 'success'
  | 'warning'
  | 'warning400'
  | 'danger'
  | 'brand700'
  | 'brand800'
  | 'brand900';

/**
 * 通用颜色值：
 * - 语义色板令牌（如 "appBg"、"fadeBg"、"scrim"、"white"、"warning400"）
 * - 带透明度后缀（如 "black@0.42"、"white@0.86"、"#1a1b26@0.8"）
 * - 十六进制色值（"#rgb" / "#rgba" / "#rrggbb" / "#rrggbbaa"）
 * - 明暗主题自适应对象 `{ light, dark }`
 * - 显式透明度对象 `{ color | token, alpha }`
 */
export type ColorValue =
  | ColorToken
  | (string & {})
  | { light?: ColorValue; dark?: ColorValue }
  | { color?: ColorValue; token?: ColorValue; alpha?: number };

export interface GradientStop {
  color: ColorValue;
  /** 停靠位置 0..1，省略时按序号等分 */
  at?: number;
}

export interface LinearGradientSpec {
  /** 渐变角度（度，0=自下而上，90=自左而右，180=自上而下；默认 180） */
  angle?: number;
  stops: GradientStop[];
}

export type ShadowSpec =
  | 'sm'
  | 'md'
  | 'lg'
  | {
      x?: number;
      y?: number;
      blur: number;
      spread?: number;
      color?: ColorValue;
    };

export type CursorToken =
  | 'default'
  | 'pointer'
  | 'text'
  | 'move'
  | 'grab'
  | 'grabbing'
  | 'not-allowed'
  | 'crosshair'
  | 'ew-resize'
  | 'ns-resize'
  | 'nwse-resize'
  | 'nesw-resize';

/** 弹簧可按时长和回弹量配置。指定物理参数时，优先使用物理参数。 */
export type SpringSpec = SpringPresetToken | {
  /** 预计到达目标的时间，单位为毫秒，默认 500。 */
  duration?: number;
  /** 回弹量介于 -1 与 1 之间，默认 0，负值使运动减缓。 */
  bounce?: number;
  mass?: number;
  stiffness?: number;
  damping?: number;
};

/** 元素入场时的起始状态或离场时的结束状态。 */
export interface MotionSpec {
  /** 水平偏移量，以 DIP 或自身宽度的百分比表示。 */
  x?: OffsetValue;
  /** 垂直偏移量，以 DIP 或自身高度的百分比表示。 */
  y?: OffsetValue;
  /** 透明度范围为 0 至 1，默认 0 表示完全透明，1 表示完全可见。 */
  opacity?: number;
  /** 沿父容器主轴折叠，列中高度归零，行中宽度归零。 */
  collapse?: boolean;
  /** 等比缩放倍数，0 和 1 均保持原尺寸。 */
  scale?: number;
  /** 顺时针旋转角度。 */
  rotate?: number;
  /** 模糊半径，单位为 DIP。 */
  blur?: number;
  /** 当附着元素因空间限制翻转时，镜像对应方向的偏移量。 */
  flip?: boolean;
}

export interface TransitionConfig {
  /** 时长以毫秒计，省略或传 0 时为 200，负值关闭过渡。 */
  duration?: number;
  /** 默认 ease-out。 */
  ease?: EasingToken;
  /** 弹簧动画取代 duration 和 ease。 */
  spring?: SpringSpec;
  /** 开始前的延迟，单位为毫秒。 */
  delay?: number;
  /** 省略或包含 all 时，位置、尺寸、颜色和阴影均参与过渡。 */
  properties?: TransitionPropertyToken[];
  enter?: MotionSpec;
  exit?: MotionSpec;
  /** 离场时长以毫秒计，负值表示立即移除。 */
  exitDuration?: number;
  exitEase?: EasingToken;
  /** 离场延迟以毫秒计，默认沿用 delay，负值取消延迟。 */
  exitDelay?: number;
  /** 等待同级元素离场后再入场。 */
  afterExits?: boolean;
  /** 同一插件实例中，共享此标识的元素可跨父容器过渡。 */
  layoutId?: string;
  /** 配合 layoutId 在父容器裁剪区域之外绘制过渡。 */
  fly?: boolean;
  /** 尺寸过渡时按比例缩放内容，保持原有排版。 */
  scaleContent?: boolean;
  /** 在 Oklab 色彩空间中插值。 */
  oklab?: boolean;
}

/** true 使用默认的 200 毫秒过渡，false 关闭状态过渡。 */
export type TransitionSpec = boolean | TransitionConfig;

/**
 * 原生悬停样式：由 MyGo 界面线程直接按 el.Hovered() 渲染并自动过渡，不经过 JS 往返。
 */
export interface HoverStyle {
  background?: ColorValue;
  gradient?: LinearGradientSpec;
  border?: boolean | number;
  borderColor?: ColorValue;
  shadow?: ShadowSpec;
  opacity?: number;
  /** 悬停缩放比例（数字表示等比缩放，如 1.03；或 { x, y } 分别指定） */
  scale?: number | { x?: number; y?: number };
  /** 悬停水平位移（DIP） */
  translateX?: number;
  /** 悬停垂直位移（DIP，例如 -2 实现轻盈上浮效果） */
  translateY?: number;
  /** 悬停旋转角度（度，-360..360） */
  rotate?: number;
  /** 悬停时的鼠标指针形状 */
  cursor?: CursorToken;
  /** 过渡时长（毫秒，默认 150；传 0 关闭过渡） */
  duration?: number;
}

/** 容器布局盒变化事件（对齐 React Native onLayout；使用变换前布局盒，仅在整数宽高变化时触发） */
export interface LayoutEvent {
  /** 容器相对窗口的左偏移（DIP） */
  x: number;
  /** 容器相对窗口的上偏移（DIP） */
  y: number;
  /** 容器实际布局宽度（DIP） */
  width: number;
  /** 容器实际布局高度（DIP） */
  height: number;
}

/** 窗口内拖拽的数据负载（携带类型标识与自定义数据） */
export interface DragPayload {
  /** 拖拽类型标识，与目标容器的 dropAccept 匹配 */
  type: string;
  /** 随拖拽传递的任意可序列化数据 */
  data?: unknown;
}

/** 窗口内拖拽项悬停状态变化事件 */
export interface DragOverEvent {
  /** 匹配的拖拽项是否正位于当前容器上方 */
  over: boolean;
  /** 当前悬停的拖拽项类型（离开时省略） */
  type?: string;
  /** 当前悬停的拖拽项数据（离开时省略） */
  data?: unknown;
}

export interface FlexItemProps {
  width?: SizeValue;
  height?: SizeValue;
  minWidth?: number | PercentValue;
  maxWidth?: number | PercentValue;
  minHeight?: number | PercentValue;
  maxHeight?: number | PercentValue;
  aspectRatio?: number;
  grow?: number;
  shrink?: number;
  basis?: number | PercentValue;
  alignSelf?: AlignToken;
  /** 在父 Grid 中占用的列数，负值表示延伸至最后一列 */
  colSpan?: number;
  /** 在父 Grid 中占用的行数，负值表示延伸至最后一条显式行轨道 */
  rowSpan?: number;
  /** 在父 Grid 中的起始列，从 1 开始计数 */
  colStart?: number;
  /** 在父 Grid 中的起始行，从 1 开始计数 */
  rowStart?: number;
  justifySelf?: GridAlignToken;
  margin?: MarginToken;
  marginX?: MarginToken;
  marginY?: MarginToken;
  marginTop?: MarginToken;
  marginRight?: MarginToken;
  marginBottom?: MarginToken;
  marginLeft?: MarginToken;
  /** 水平居中，等同于 marginX: 'auto'。 */
  centerX?: boolean;
}

interface PaddingProps {
  padding?: SpacingToken;
  paddingX?: SpacingToken;
  paddingY?: SpacingToken;
  paddingTop?: SpacingToken;
  paddingRight?: SpacingToken;
  paddingBottom?: SpacingToken;
  paddingLeft?: SpacingToken;
}

/** 容器通用的布局、定位、背景、边框与交互属性。 */
export interface LayoutProps extends FlexItemProps, PaddingProps {
  gap?: SpacingToken;
  gapX?: SpacingToken;
  gapY?: SpacingToken;
  surface?: SurfaceToken;
  background?: ColorValue;
  hoverBackground?: ColorValue;
  hoverBorderColor?: ColorValue;
  transition?: TransitionSpec;
  /** 子元素声明了 transition.exit 时，父容器可在移除当帧覆盖其离场状态。 */
  childExit?: MotionSpec;
  /** 原生悬停样式（由 MyGo 原生层直接响应 el.Hovered() 与平滑过渡） */
  hover?: HoverStyle;
  /** 父容器悬停时触发的原生样式（类似 CSS group-hover） */
  groupHover?: HoverStyle;
  /** 外部系统文件拖经此容器时应用的原生样式（不经过 JS 往返） */
  fileDragOver?: HoverStyle;
  /** 匹配的窗口内拖拽项悬停于此容器时应用的原生样式（不经过 JS 往返） */
  dragOver?: HoverStyle;
  /** 使此容器可作为窗口内拖拽源，携带指定类型与数据 */
  dragData?: DragPayload;
  /** 接受的窗口内拖拽类型（单个类型、类型列表或 '*' 表示任意类型；省略时接受当前实例内的任意拖拽类型） */
  dropAccept?: string | string[];
  gradient?: LinearGradientSpec;
  border?: BorderWidthToken;
  borderTop?: BorderWidthToken;
  borderRight?: BorderWidthToken;
  borderBottom?: BorderWidthToken;
  borderLeft?: BorderWidthToken;
  borderColor?: ColorValue;
  borderStyle?: BorderStyleToken;
  dividers?: BorderWidthToken;
  dividerColor?: ColorValue;
  shadow?: ShadowSpec;
  opacity?: number;
  /** 平移量以 DIP 或元素自身宽度的百分比表示。 */
  translateX?: OffsetValue;
  /** 平移量以 DIP 或元素自身高度的百分比表示。 */
  translateY?: OffsetValue;
  scale?: number | { x?: number; y?: number };
  /** 缩放与旋转的原点，以元素宽高的比例表示，默认值为 [0.5, 0.5]。 */
  transformOrigin?: TransformOriginValue;
  /** 顺时针旋转角度（度，-360..360） */
  rotate?: number;
  /** 四个值按左上、右上、右下、左下排列。 */
  radius?: RadiusValue;
  radiusTop?: RadiusToken;
  radiusBottom?: RadiusToken;
  radiusLeft?: RadiusToken;
  radiusRight?: RadiusToken;
  clip?: boolean;
  /** 溢出裁剪方式（对齐 Tailwind overflow-visible / overflow-hidden / overflow-x-hidden / overflow-y-hidden；设置后优先于 clip） */
  overflow?: OverflowToken;
  /** sticky 使元素滚动至指定边距时停留在滚动容器边缘。 */
  position?: PositionToken;
  inset?: OffsetValue;
  top?: OffsetValue;
  right?: OffsetValue;
  bottom?: OffsetValue;
  left?: OffsetValue;
  /** 隐藏元素并释放布局空间，保留滚动位置和输入内容。 */
  hidden?: boolean;
  /** 隐藏元素并停用交互，保留布局空间。 */
  invisible?: boolean;
  snapAlign?: SnapAlignToken;
  snapAlignX?: SnapAlignToken;
  snapAlignY?: SnapAlignToken;
  zIndex?: number;
  pointerEvents?: 'none' | 'auto';
  /** 鼠标指针形状 */
  cursor?: CursorToken;
  align?: AlignToken;
  alignContent?: AlignContentToken;
  justify?: JustifyToken;
  reverse?: boolean;
  wrap?: boolean | 'reverse';
  /** 独立悬浮窗中拖动窗口区域 */
  dragWindow?: boolean;
  /** 仅在父容器悬停（或子菜单展开）时显示 */
  showOnHover?: boolean;
  /** 在父容器悬停（或子菜单展开）时隐藏 */
  hideOnHover?: boolean;
  /** 无障碍标签 */
  label?: string;
  disabled?: boolean;
  /** 首次显示时获取键盘焦点，保留滚动位置。 */
  autoFocus?: boolean;
  /** 容器布局盒首次测量完成或整数宽高变化时触发（对齐 React Native onLayout） */
  onLayout?: (ev: LayoutEvent) => void;
  /** 快捷键仅在容器及其子元素具有焦点时生效。 */
  onEnter?: () => void;
  onEscape?: () => void;
  onPress?: () => void;
  /** 悬停状态变化回调（仅在进入/离开时触发一次，不逐帧派发） */
  onHoverChange?: (hovered: boolean) => void;
  /** 滚轮与触控板捏合缩放事件（消费后阻止外层滚动容器跟随滚动） */
  onWheel?: (ev: { dx: number; dy: number; precise?: boolean; scale?: number }) => void;
  /** 左键按住拖拽平移增量（DIP） */
  onPan?: (ev: { dx: number; dy: number }) => void;
  /** 外部系统文件或文件夹拖放到此容器时触发，返回本地路径列表 */
  onDropFiles?: (paths: string[]) => void;
  /** 外部系统文件进入或离开此容器时触发（边沿触发） */
  onFileDragOver?: (over: boolean) => void;
  /** 匹配的窗口内拖拽项放置到此容器时触发 */
  onDrop?: (payload: DragPayload) => void;
  /** 匹配的窗口内拖拽项进入、离开或切换类型时触发（边沿触发） */
  onDragOverChange?: (ev: DragOverEvent) => void;
}

export type ColumnProps = LayoutProps;
export type RowProps = LayoutProps;
/** @deprecated Identical to Box. Use Box directly. */
export type StackProps = LayoutProps;

/** 前两个子元素分别占据两个窗格，拖动分隔条调整大小。 */
export interface SplitProps extends LayoutProps {
  direction?: 'horizontal' | 'vertical';
  /** 初始尺寸，默认 240 DIP。百分比以 "30%" 这样的字符串表示。 */
  defaultSize?: number | PercentValue;
  /** 仅在属性值或单位变化时覆盖用户拖动后的尺寸。 */
  size?: number | PercentValue;
  /** 为 true 时，尺寸指第二个窗格。 */
  second?: boolean;
  minFirst?: number;
  maxFirst?: number;
  minSecond?: number;
  maxSecond?: number;
  /** 双击分隔条时恢复的尺寸。 */
  resetSize?: number | PercentValue;
  dividerGap?: number;
  /** 返回 DIP 数值或 0 到 100 的百分比数值。 */
  onResize?: (size: number) => void;
}

export type PopoverPlacement = 'bottom-start' | 'bottom' | 'bottom-end' | 'top-start' | 'top' | 'top-end' | 'left' | 'right';

export interface PopoverProps {
  /** 受控开关。省略时点击触发元素切换面板。 */
  open?: boolean;
  defaultOpen?: boolean;
  placement?: PopoverPlacement;
  offset?: number;
  width?: number;
  minWidth?: number;
  maxWidth?: number;
  maxHeight?: number;
  padding?: SpacingToken;
  surface?: SurfaceToken;
  radius?: RadiusValue;
  /** 省略时以首个子元素作为锚点，其余子元素作为面板内容。 */
  trigger?: VNode;
  onOpenChange?: (open: boolean) => void;
  onClose?: () => void;
}

export interface ModalProps extends LayoutProps {
  /** 是否显示弹窗（默认 true）；为 false 时不渲染。 */
  open?: boolean;
  /** 面板最大宽度（DIP，默认 448）。 */
  maxWidth?: number;
  /** 遮罩层的无障碍标签。 */
  label?: string;
  /** 点击遮罩或按 Esc 时触发关闭回调。 */
  onClose?: () => void;
}

export interface BoxProps extends LayoutProps {
  /**
   * 与 onClose 一起使用，将子元素放入居中的原生弹窗。maxWidth 限制面板宽度。
   * @deprecated Use the standalone Modal component instead.
   */
  modal?: boolean;
  /**
   * 点击遮罩或按 Esc 时关闭弹窗。
   * @deprecated Use the standalone Modal component instead.
   */
  onClose?: () => void;
  /** 开启原生帧率弹簧按压形变动画 */
  springPress?: boolean;
  /** springPress 按下时的横向缩放比例（默认 1.05） */
  squishX?: number;
  /** springPress 按下时的纵向缩放比例（默认 0.88） */
  squishY?: number;
  /** springPress 内容水平镜像翻转 */
  flipX?: boolean;
  onPressIn?: () => void;
  onPressOut?: () => void;
}

export interface ScrollViewportEvent {
  /** 当前纵向滚动偏移（DIP） */
  scrollTop: number;
  /** 当前横向滚动偏移（DIP） */
  scrollLeft: number;
  /** 可见视口高度（DIP） */
  viewportHeight: number;
  /** 可见视口宽度（DIP） */
  viewportWidth: number;
  /** 内容总宽度（DIP，viewportWidth + maxScrollX） */
  contentWidth: number;
  /** 内容总高度（DIP，viewportHeight + maxScrollY） */
  contentHeight: number;
  /** 纵向最大可滚动距离（DIP，兼容旧字段，等价于 maxScrollY） */
  maxScroll: number;
  /** 横向最大可滚动距离（DIP） */
  maxScrollX: number;
  /** 纵向最大可滚动距离（DIP） */
  maxScrollY: number;
  /** 内容是否横向溢出视口（maxScrollX > 1） */
  overflowX: boolean;
  /** 内容是否纵向溢出视口（maxScrollY > 1） */
  overflowY: boolean;
}

export interface ScrollAreaProps extends FlexItemProps, PaddingProps {
  surface?: SurfaceToken;
  background?: ColorValue;
  gradient?: LinearGradientSpec;
  border?: BorderWidthToken;
  borderTop?: BorderWidthToken;
  borderRight?: BorderWidthToken;
  borderBottom?: BorderWidthToken;
  borderLeft?: BorderWidthToken;
  borderColor?: ColorValue;
  borderStyle?: BorderStyleToken;
  shadow?: ShadowSpec;
  radius?: RadiusValue;
  radiusTop?: RadiusToken;
  radiusBottom?: RadiusToken;
  radiusLeft?: RadiusToken;
  radiusRight?: RadiusToken;
  clip?: boolean;
  overflow?: OverflowToken;
  opacity?: number;
  /** 滚动结束时根据子元素的 snapAlign 选择停靠位置。 */
  scrollSnap?: ScrollSnapToken;
  /** 滚动方向：vertical（默认）、horizontal（横向 Row）、both（双向） */
  direction?: ScrollDirection;
  /** React Native 风格简写：true 等价于 direction="horizontal" */
  horizontal?: boolean;
  /** 是否显示滚动条（默认 true；false 时仍可通过滚轮/触控板滚动） */
  showScrollbars?: boolean;
  gap?: SpacingToken;
  /** 内容区交叉轴对齐 */
  align?: AlignToken;
  /** 内容区主轴对齐（horizontal 模式下设为 'center' 可在未溢出时居中、溢出时自然横滑） */
  justify?: JustifyToken;
  autoScrollBottom?: boolean;
  /** onViewportChange 的滚动步长节流阈值（DIP，默认 48；视口尺寸、溢出状态变化或到达边界时始终立即触发） */
  viewportStep?: number;
  onViewportChange?: (ev: ScrollViewportEvent) => void;
  onLayout?: (ev: LayoutEvent) => void;
  onReachBottom?: () => void;
  /** 横向滚动接近右端时触发（horizontal / both 模式） */
  onReachEnd?: () => void;
}

export interface MarqueeOverflowEvent {
  /** 内容宽度是否超出容器宽度 */
  overflow: boolean;
  /** 容器可用内容宽度（DIP） */
  containerWidth: number;
  /** 单份内容自然宽度（DIP） */
  contentWidth: number;
}

/**
 * 原生 60fps 溢出感知无缝循环滚动容器：
 * 默认 auto=true，内容未超出容器宽度时按 idleJustify 静态排布，超出后自动无缝循环滚动；
 * 默认 pauseOnHover=true，悬停时原地平滑暂停，移开继续滚动，无需 JS 定时器。
 */
export interface MarqueeProps extends LayoutProps {
  /** 滚动速度（DIP / 秒，默认 48）；与 duration 二选一，未设 duration 时按此等速滚动 */
  speed?: number;
  /** 完整滚动一轮的固定时长（毫秒）；设置后优先于 speed */
  duration?: number;
  /** 滚动方向：left（默认，向左滚）或 right（向右滚） */
  direction?: 'left' | 'right';
  /** 首尾衔接两份副本之间的间距（默认取 gap，未设时为 24） */
  repeatGap?: SpacingToken;
  /** 仅在内容超出容器宽度时自动循环滚动（默认 true）；设为 false 时始终滚动 */
  auto?: boolean;
  /** 鼠标悬停时平滑暂停滚动（默认 true） */
  pauseOnHover?: boolean;
  /** 手动暂停滚动（默认 false） */
  paused?: boolean;
  /** 未溢出（静态展示）时的水平对齐方式（默认 'start'，如 'center' 可实现放得下时居中） */
  idleJustify?: JustifyToken;
  /** 溢出状态或测量宽度变化时触发 */
  onOverflowChange?: (ev: MarqueeOverflowEvent) => void;
}

export interface VirtualListProps<T = any> extends FlexItemProps, PaddingProps {
  /** 完整数据数组（仅视口附近项目会被渲染并序列化进描述树，视口外自动卸载） */
  items: readonly T[];
  /** 每项固定高度（DIP，不含 gap） */
  itemHeight: number;
  /** 项间距（DIP，默认 0） */
  gap?: number;
  /** 视口上下额外预渲染项数（默认 3） */
  overscan?: number;
  /** 首帧尚未测量到真实高度时的预估视口高度（默认 600） */
  initialViewportHeight?: number;
  keyExtractor?: (item: T, index: number) => string;
  renderItem: (item: T, index: number) => VNode;
  empty?: VNode;
  header?: VNode;
  /** header 的预估高度（DIP），用于准确计算滚动偏移 */
  headerHeight?: number;
  onReachBottom?: () => void;
  onRangeChange?: (range: { start: number; end: number }) => void;
}

export interface VirtualGridProps<T = any> extends FlexItemProps, PaddingProps {
  /** 完整数据数组（仅视口附近行会被渲染并序列化进描述树，视口外自动卸载） */
  items: readonly T[];
  /** 每张卡片高度（DIP，不含 gap）；支持传入 `(colWidth) => number` 按列宽动态计算 */
  itemHeight: number | ((colWidth: number) => number);
  /** 固定列数；省略或 <= 0 时按视口宽度与 minColWidth 自动计算列数 */
  cols?: number;
  /** 自动列数模式下每列最小宽度（DIP，默认 220） */
  minColWidth?: number;
  /** 行列间距（DIP，默认 12） */
  gap?: SpacingToken;
  gapX?: SpacingToken;
  gapY?: SpacingToken;
  /** 视口上下额外预渲染行数（默认 2） */
  overscan?: number;
  initialViewportWidth?: number;
  initialViewportHeight?: number;
  keyExtractor?: (item: T, index: number) => string;
  renderItem: (item: T, index: number, meta: { colWidth: number; cols: number }) => VNode;
  empty?: VNode;
  header?: VNode;
  /** header 的预估高度（DIP），用于准确计算滚动偏移 */
  headerHeight?: number;
  onReachBottom?: () => void;
  onRangeChange?: (range: { start: number; end: number }) => void;
}

/** 原生网格。省略 gap、gapX 和 gapY 时，行列间距均为 12 DIP。 */
export interface GridProps extends LayoutProps {
  /** 等宽列数 */
  cols?: number;
  /** 等高行数 */
  rows?: number;
  /** 列轨道优先于 cols，支持数组或 "minmax(180px, 1fr) 2fr" 等字符串 */
  columns?: GridTrackSpec[] | string;
  /** 行轨道优先于 rows，语法与 columns 相同 */
  rowTracks?: GridTrackSpec[] | string;
  /** 省略 columns 和 cols 时，按网格内容区宽度和最小列宽计算列数，默认最小列宽为 220 DIP */
  minColWidth?: number;
  justifyItems?: GridAlignToken;
}

export interface TextProps extends FlexItemProps {
  text?: string;
  size?: TextSizeToken;
  lineHeight?: number;
  weight?: FontWeightToken;
  tone?: ToneToken;
  color?: ColorValue;
  hoverTone?: ToneToken;
  hoverColor?: ColorValue;
  groupHoverTone?: ToneToken;
  groupHoverColor?: ColorValue;
  cursor?: CursorToken;
  onHoverChange?: (hovered: boolean) => void;
  wrap?: boolean;
  maxLines?: number;
  align?: 'start' | 'center' | 'end';
  truncate?: 'end' | 'middle' | 'start';
  selectable?: boolean;
  label?: string;
}

export interface RichTextSpan {
  text: string;
  color?: ColorValue;
  tone?: ToneToken;
  size?: TextSizeToken;
  weight?: FontWeightToken;
  italic?: boolean;
  underline?: boolean;
  strikethrough?: boolean;
  background?: ColorValue;
  radius?: number;
  paddingX?: number;
  paddingY?: number;
  href?: string;
}

export interface RichTextProps extends FlexItemProps {
  spans?: RichTextSpan[];
  size?: TextSizeToken;
  lineHeight?: number;
  weight?: FontWeightToken;
  tone?: ToneToken;
  color?: ColorValue;
  align?: 'start' | 'center' | 'end';
  maxLines?: number;
  wrap?: boolean;
  selectable?: boolean;
  label?: string;
  onLinkPress?: (href: string) => void;
}

export interface LinkProps extends FlexItemProps {
  label?: string;
  href?: string;
  size?: TextSizeToken;
  weight?: FontWeightToken;
  color?: ColorValue;
  underline?: 'always' | 'hover' | 'none';
  disabled?: boolean;
  onPress?: (href?: string) => void;
}

export type ChartType = 'line' | 'area' | 'bar' | 'horizontal-bar' | 'pie' | 'donut';

export interface ChartSeries {
  name?: string;
  data: number[];
  color?: ColorValue;
}

export interface ChartProps extends FlexItemProps {
  type: ChartType;
  labels?: string[];
  series: ChartSeries[];
  title?: string;
  height?: number;
  showLegend?: boolean;
  showGrid?: boolean;
  showTooltip?: boolean;
  yUnit?: string;
}

export interface SVGProps extends FlexItemProps {
  content: string;
  color?: ColorValue;
  tone?: ToneToken;
  fit?: ImageFitToken;
  label?: string;
}

export interface MarkdownProps extends FlexItemProps {
  /** CommonMark + GitHub 扩展（表格、任务列表、删除线、自动链接）、代码高亮 */
  content: string;
  /**
   * 内容仍在流式追加（如 AI 回复）：只解析新增部分，未写完的语法（`**加粗`、未闭合的代码块）先按最终样子显示，
   * 文字逐词淡入。回复结束后改回 false，同一个 k 下的视图会接着显示。
   */
  streaming?: boolean;
  /** 传入时由插件处理链接点击；否则宿主直接打开 http / https / mailto 链接 */
  onLinkPress?: (href: string) => void;
}

export interface CodeBlockProps extends FlexItemProps {
  code: string;
  language?: string;
  copyable?: boolean;
}

export interface ButtonProps extends FlexItemProps {
  label?: string;
  icon?: string;
  variant?: ButtonVariant;
  size?: ButtonSize;
  disabled?: boolean;
  loading?: boolean;
  /** 点击时按 k 获取当前实例内 Input 和 Textarea 的最新值，包含尚在防抖期的输入。 */
  inputKeys?: string[];
  onPress?: (values?: Record<string, string>) => void;
  onClick?: () => void;
}

export interface IconButtonProps extends FlexItemProps {
  icon: string;
  label?: string;
  size?: 'sm' | 'md';
  active?: boolean;
  disabled?: boolean;
  showOnHover?: boolean;
  hideOnHover?: boolean;
  onPress?: () => void;
  onClick?: () => void;
}

export interface DropdownMenuItem {
  key: string;
  label: string;
  description?: string;
  icon?: string;
  danger?: boolean;
  dividerBefore?: boolean;
  disabled?: boolean;
}

export interface DropdownMenuProps extends FlexItemProps {
  items: DropdownMenuItem[];
  icon?: string;
  label?: string;
  size?: 'sm' | 'md';
  align?: 'start' | 'end';
  disabled?: boolean;
  showOnHover?: boolean;
  hideOnHover?: boolean;
  onSelect?: (key: string) => void;
}

export interface InputProps extends FlexItemProps {
  value?: string;
  placeholder?: string;
  disabled?: boolean;
  password?: boolean;
  onChange?: (value: string) => void;
  onSubmit?: (value: string) => void;
}

export interface TextareaProps extends FlexItemProps {
  value?: string;
  placeholder?: string;
  rows?: number;
  autoResize?: boolean;
  disabled?: boolean;
  /** 透明无边框模式：融入外层自定义卡片容器（如对话悬浮输入卡片） */
  borderless?: boolean;
  onChange?: (value: string) => void;
  onSubmit?: (value: string) => void;
}

export interface SwitchProps extends FlexItemProps {
  checked?: boolean;
  disabled?: boolean;
  onChange?: (checked: boolean) => void;
}

export interface CheckboxProps extends FlexItemProps {
  checked?: boolean;
  label?: string;
  disabled?: boolean;
  onChange?: (checked: boolean) => void;
}

export interface SelectOption {
  value: string;
  label: string;
}

export interface SelectProps extends FlexItemProps {
  value?: string;
  options: SelectOption[];
  placeholder?: string;
  disabled?: boolean;
  onChange?: (value: string) => void;
}

export interface NumberInputProps extends FlexItemProps {
  value?: number;
  min?: number;
  max?: number;
  step?: number;
  disabled?: boolean;
  onChange?: (value: number) => void;
}

export interface SliderProps extends FlexItemProps {
  value?: number;
  /** 最小值（默认 0） */
  min?: number;
  /** 最大值（默认 100） */
  max?: number;
  step?: number;
  label?: string;
  showValue?: boolean;
  disabled?: boolean;
  onChange?: (value: number) => void;
}

export interface RangeSliderProps extends FlexItemProps {
  value?: [number, number];
  low?: number;
  high?: number;
  /** 最小值（默认 0） */
  min?: number;
  /** 最大值（默认 100） */
  max?: number;
  step?: number;
  label?: string;
  showValue?: boolean;
  disabled?: boolean;
  onChange?: (range: [number, number]) => void;
}

export interface SegmentedOption {
  value: string;
  label: string;
  icon?: string;
}

export interface SegmentedProps extends FlexItemProps {
  value?: string;
  options: SegmentedOption[];
  disabled?: boolean;
  onChange?: (value: string) => void;
}

export interface RadioGroupOption {
  value: string;
  label: string;
  description?: string;
  disabled?: boolean;
}

export interface RadioGroupProps extends FlexItemProps {
  value?: string;
  options: RadioGroupOption[];
  direction?: 'vertical' | 'horizontal';
  gap?: SpacingToken;
  disabled?: boolean;
  onChange?: (value: string) => void;
}

export interface DateInputProps extends FlexItemProps {
  /** YYYY-MM-DD 格式日期字符串 */
  value?: string;
  placeholder?: string;
  /** 是否显示清除按钮（默认 true） */
  clearable?: boolean;
  disabled?: boolean;
  onChange?: (value: string) => void;
}

export interface ColorPickerProps extends FlexItemProps {
  /** 十六进制颜色值，如 "#6366f1" */
  value?: string;
  presets?: string[];
  placeholder?: string;
  disabled?: boolean;
  onChange?: (hex: string) => void;
}

export interface ComboboxOption {
  value: string;
  label: string;
  description?: string;
  icon?: string;
  disabled?: boolean;
}

export interface ComboboxProps extends FlexItemProps {
  value?: string | string[];
  options: ComboboxOption[];
  multiple?: boolean;
  /** 是否展示搜索输入框（默认 true） */
  searchable?: boolean;
  placeholder?: string;
  searchPlaceholder?: string;
  emptyText?: string;
  clearable?: boolean;
  disabled?: boolean;
  onChange?: (value: string | string[]) => void;
}

export interface TabItem {
  key: string;
  label: string;
  badge?: string;
}

export interface TabsProps extends FlexItemProps {
  value?: string;
  items: TabItem[];
  onChange?: (key: string) => void;
}

export interface BadgeProps extends FlexItemProps {
  label: string;
  transition?: TransitionSpec;
  tone?: 'default' | 'brand' | 'success' | 'warning' | 'danger';
  icon?: string;
  closable?: boolean;
  cursor?: CursorToken;
  hover?: HoverStyle;
  groupHover?: HoverStyle;
  onPress?: () => void;
  onClose?: () => void;
  onHoverChange?: (hovered: boolean) => void;
}

/** @deprecated Use Column or Box with surface="card" instead. */
export interface CardProps extends FlexItemProps, PaddingProps {
  title?: string;
  transition?: TransitionSpec;
  cover?: string;
  gap?: SpacingToken;
  hoverable?: boolean;
  hover?: HoverStyle;
  groupHover?: HoverStyle;
  cursor?: CursorToken;
  dragWindow?: boolean;
  onPress?: () => void;
  onHoverChange?: (hovered: boolean) => void;
}

export interface CollapsibleProps extends FlexItemProps {
  title: string;
  icon?: string;
  defaultOpen?: boolean;
  status?: 'running' | 'done' | 'error';
}

export interface ProgressProps extends FlexItemProps {
  /** 0..1 或 0..100（>1 自动按百分比除以 100） */
  value?: number;
  label?: string;
  indeterminate?: boolean;
  tone?: 'default' | 'success' | 'warning' | 'danger';
}

export interface ImageProps extends Omit<LayoutProps, 'onPress'> {
  /**
   * 图片来源（本地路径、/local/... 或 http(s) URL）。
   * 同一 src 会命中内存缓存；原地覆盖本地文件后可追加 `?v=${version}` 触发刷新，无需改名。
   */
  src?: string;
  /** 主图加载中或加载失败时的回退图（避免切换闪烁） */
  fallbackSrc?: string;
  fit?: ImageFitToken;
  /** 图片在留白或裁剪区域中的位置，默认居中。坐标 0 表示起点，1 表示终点。 */
  objectPosition?: ObjectPositionValue;
  /** 顺时针旋转的角度，范围为 -360 至 360。布局尺寸保持原值。 */
  rotate?: number;
  blur?: boolean | number;
  previewable?: boolean;
  /** 透明背景，不绘制默认封面占位底色 */
  transparent?: boolean;
  /** 可交互时绘制浅色悬停描边 */
  hoverBorder?: boolean;
  /** 图片尚未加载或加载失败时不占布局空间 */
  hideWhenEmpty?: boolean;
  /** 在 ScrollArea 内时禁用视口懒加载，立即触发加载 */
  eager?: boolean;
  onPress?: (src: string) => void;
  onLoad?: (info: { src: string; width: number; height: number }) => void;
  onError?: (info: { src: string }) => void;
}

export interface AvatarProps extends FlexItemProps {
  src?: string;
  fallback?: string;
  size?: number;
}

export interface EmptyProps extends FlexItemProps {
  icon?: string;
  title?: string;
  description?: string;
}

export interface SkeletonProps extends FlexItemProps {
  lines?: number;
}

export interface TooltipProps {
  content: string;
}

export interface TableColumn {
  key: string;
  label: string;
  width?: number;
  fixedWidth?: number;
  align?: 'start' | 'center' | 'end';
  sortable?: boolean;
  render?: (value: unknown, row: Record<string, unknown>, index: number) => VNode;
}

export interface TableProps extends FlexItemProps {
  columns: Array<TableColumn | string>;
  rows: Array<Record<string, unknown>>;
  maxHeight?: number;
  sortBy?: string;
  sortOrder?: 'asc' | 'desc';
  onSort?: (ev: { key: string; order: 'asc' | 'desc' }) => void;
  striped?: boolean;
  emptyText?: string;
  onRowPress?: (ev: { index: number; row: Record<string, unknown> }) => void;
}

export interface DividerProps extends FlexItemProps {
  subtle?: boolean;
  direction?: 'horizontal' | 'vertical';
  vertical?: boolean;
  color?: ColorValue;
}

export interface SpacerProps extends FlexItemProps {
  size?: SpacingToken;
}

export interface IconProps extends FlexItemProps {
  name: string;
  /** 图标不存在时的回退名称，传空字符串可跳过渲染 */
  fallback?: string;
  size?: number;
  tone?: ToneToken;
  color?: ColorValue;
  hoverTone?: ToneToken;
  hoverColor?: ColorValue;
  groupHoverTone?: ToneToken;
  groupHoverColor?: ColorValue;
}

export interface NativeSlotProps {
  /** 宿主页面暴露的原生插槽名（如游戏详情页的 "back" / "cover" / "toolbar" / "tags" / "summary"） */
  name: string;
  [prop: string]: unknown;
}

/** @deprecated Used only by the deprecated HeroBanner template. Compose hero sections with layout primitives instead. */
export interface HeroBannerMetaItem {
  icon?: string;
  text: string;
}

/** @deprecated Used only by the deprecated HeroBanner template. Compose hero sections with layout primitives instead. */
export interface HeroBannerRating {
  score: number;
  total?: number;
  played?: number;
}

/** @deprecated Used only by the deprecated HeroBanner template. Compose hero sections with layout primitives instead. */
export interface HeroBannerPager {
  current: number;
  total: number;
}

/** @deprecated Rigid page template with fixed height and layout limits. Compose custom hero sections with Box, Column, Row, Image, Text, Icon, and NativeSlot instead. */
export interface HeroBannerProps {
  height?: number;
  contentMaxWidth?: number;
  /** 顶部安全区（DIP），通常直接透传 game.detail.hero 槽位属性里的 safeTop：宿主隐藏顶栏时返回胶囊据此下移 */
  safeTop?: number;
  coverWidth?: number;
  toolbarMaxWidth?: number;
  banner?: string;
  fallbackBanner?: string;
  logo?: string;
  title?: string;
  subtitle?: string;
  meta?: Array<HeroBannerMetaItem | string> | string;
  rating?: HeroBannerRating;
  blur?: boolean | number;
  backSlot?: string;
  coverSlot?: string;
  toolbarSlot?: string;
  pager?: HeroBannerPager;
  onPrev?: () => void;
  onNext?: () => void;
  label?: string;
}

export type GameStatus = 'not_started' | 'want_to_play' | 'playing' | 'completed' | 'on_hold' | 'dropped';
export type GameListSortBy = 'name' | 'company' | 'last_played_at' | 'created_at' | 'rating' | 'release_date';
export interface GameListQuery extends Record<string, unknown> {
  limit?: number;
  offset?: number;
  /** Alias used when search_query is empty. */
  query?: string;
  search_query?: string;
  /** When true, search_query / query also matches game summary. */
  search_summary?: boolean;
  status?: GameStatus;
  /** Matches games with any of the given statuses (negated by exclude_status). */
  statuses?: readonly GameStatus[];
  exclude_status?: boolean;
  /** Built-in or custom plugin metadata source ID (e.g. 'bangumi', 'vndb', 'hikarinagi', 'plugin:foo/bar'). */
  metadata_source?: string;
  /** Matches games linked to any of the given metadata sources (negated by exclude_metadata_source). */
  metadata_sources?: readonly string[];
  exclude_metadata_source?: boolean;
  /** Exact case-insensitive match against game_metadata_sources.source_id or game.source_id (scoped to metadata_source/metadata_sources when provided). */
  source_id?: string;
  /** Case-insensitive substring match on developer / company. */
  company?: string;
  /** Matches games belonging to the given category ID. */
  category_id?: string;
  /** Matches games belonging to any of the given category IDs. */
  category_ids?: readonly string[];
  /** Minimum rating (inclusive, 10-point scale). */
  min_rating?: number;
  /** Maximum rating (inclusive, 10-point scale). */
  max_rating?: number;
  /** Release date lower bound (inclusive, e.g. '2020-01-01'). */
  release_date_from?: string;
  /** Release date upper bound (inclusive, e.g. '2024-12-31'). */
  release_date_to?: string;
  /** Release year (e.g. 2024). */
  release_year?: number;
  is_nsfw?: boolean;
  has_path?: boolean;
  has_save_path?: boolean;
  has_cover?: boolean;
  /** Whether the game has at least one recorded play session. */
  played?: boolean;
  launch_mode?: LaunchMode;
  tags?: readonly string[];
  exclude_tags?: boolean;
  /** Tag matching mode: 'all' (default) requires all listed tags; 'any' matches at least one. */
  tag_match?: 'all' | 'any';
  sort_by?: GameListSortBy;
  sort_order?: 'asc' | 'desc';
  secondary_sort_by?: GameListSortBy;
  secondary_sort_order?: 'asc' | 'desc';
  ids?: readonly string[];
}

/** Additions and updates carry a game. Deletions carry only its ID. */
export type GameChangedEvent = Game | { id: string };

export type LaunchMode = 'normal' | 'admin' | 'steam' | 'compatibility' | (string & {});

export interface GameMetadataSource {
  game_id: string;
  source_type: string;
  source_id: string;
  cached_at?: string;
  created_at?: string;
  updated_at?: string;
}

export interface Game {
  id: string;
  name: string;
  aliases?: string[];
  cover_url?: string;
  /** 刮削封面的远程源地址（系统维护，只读） */
  cover_source_url?: string;
  company?: string;
  summary?: string;
  /** 评分，统一按 10 分制 */
  rating?: number;
  release_date?: string;
  /** 启动路径 */
  path?: string;
  /** 游戏根目录 */
  game_directory?: string;
  /** 存档目录 */
  save_path?: string;
  /** 实际监控的进程名（启动器与游戏进程不同时使用） */
  process_name?: string;
  /** macOS / Linux：兼容层类型、追加参数与 prefix */
  wine_runner?: string;
  wine_args?: string;
  wine_prefix?: string;
  launch_mode?: LaunchMode;
  /** Steam 关联（由 Steam 集成维护，只读） */
  steam_launch_id?: string;
  steam_launch_kind?: string;
  steam_user_id?: string;
  steam_launch_options?: string;
  status?: GameStatus | string;
  /** 默认元数据来源 */
  source_type?: string;
  source_id?: string;
  /** 全部元数据来源（只读；增删改用 ctx.games.sources） */
  metadata_sources?: GameMetadataSource[];
  use_locale_emulator?: boolean;
  use_magpie?: boolean;
  is_nsfw?: boolean;
  metadata_locked?: boolean;
  cached_at?: string;
  created_at?: string;
  updated_at?: string;
  last_played_at?: string;
}

/**
 * ctx.games.update / batchUpdate / create 可写的字段。
 * id、时间戳、cover_source_url、metadata_sources 与 Steam 关联字段会被忽略；未知字段会报错。
 */
export type GamePatch = Partial<
  Pick<
    Game,
    | 'name'
    | 'aliases'
    | 'cover_url'
    | 'company'
    | 'summary'
    | 'rating'
    | 'release_date'
    | 'path'
    | 'game_directory'
    | 'save_path'
    | 'process_name'
    | 'wine_runner'
    | 'wine_args'
    | 'wine_prefix'
    | 'launch_mode'
    | 'steam_launch_options'
    | 'status'
    | 'source_type'
    | 'source_id'
    | 'use_locale_emulator'
    | 'use_magpie'
    | 'is_nsfw'
    | 'metadata_locked'
  >
>;

export interface GameCreateInput extends GamePatch {
  name: string;
  /** 用户标签 */
  tags?: string[];
  /** 关联的元数据来源 */
  metadata_sources?: Array<{ source: string; source_id: string }>;
  /** 加入的收藏夹 */
  category_ids?: string[];
}

export interface GameTag {
  id: string;
  game_id: string;
  name: string;
  /** 'user' 为用户标签，其余为刮削来源 */
  source: string;
  weight: number;
  is_spoiler: boolean;
  created_at?: string;
  updated_at?: string;
}

export interface PlaySession {
  id: string;
  game_id: string;
  start_time: string;
  end_time?: string;
  /** 秒 */
  duration: number;
  updated_at?: string;
}

export interface GameProgress {
  id?: string;
  game_id: string;
  chapter?: string;
  route?: string;
  progress_note?: string;
  spoiler_boundary?: 'none' | 'chapter_end' | 'route_end' | 'full';
  updated_at?: string;
}

export interface GameReview {
  game_id: string;
  /** 1–10，null 表示未评分 */
  rating: number | null;
  content: string;
  is_spoiler: boolean;
  created_at?: string;
  updated_at?: string;
}

export type MetadataUpdateField = 'name' | 'aliases' | 'cover' | 'company' | 'summary' | 'rating' | 'release_date' | 'tags';

/** 启动选项：null / 缺省表示沿用游戏自身的配置 */
export interface LaunchOptions {
  launch_mode?: LaunchMode | null;
  use_locale_emulator?: boolean | null;
  use_magpie?: boolean | null;
  run_as_admin?: boolean | null;
  wine_runner?: string | null;
  wine_args?: string | null;
  wine_prefix?: string | null;
  use_steam?: boolean | null;
  use_compatibility?: boolean | null;
}

export type LaunchStrategy = 'native' | 'locale_emulator' | 'steam' | 'wine' | 'crossover' | 'proton' | 'plugin';
export type LaunchDetectionMode = 'staged' | 'launcher_only' | 'steam_directory';
export type LaunchExitWatchMode = 'disabled' | 'game_process_presence';

/** 活跃时长追踪策略（只读） */
export interface LaunchActiveTrack {
  kind: '' | 'bundle-path' | 'process-tree' | 'wine-root-pid' | 'launcher-pid' | (string & {});
  bundle_path?: string;
  executable_path?: string;
  wine_prefix?: string;
  bottle?: string;
}

/** 进程退出监控策略（只读） */
export interface LaunchExitWatch {
  mode: LaunchExitWatchMode | (string & {});
  detection_dir?: string;
  ignore_root_process?: boolean;
}

/** Magpie 伴随启动计划 */
export interface LaunchMagpiePlan {
  enabled: boolean;
  file?: string;
  args?: string[];
  dir?: string;
}

/** Steam 启动计划详情（只读；实际进程命令位于顶层 file / args / dir） */
export interface LaunchSteamPlan {
  enabled: boolean;
  file?: string;
  args?: string[];
  dir?: string;
  launch_id?: string;
  launch_kind?: string;
  user_id?: string;
  launch_options?: string;
  url?: string;
}

/** Locale Emulator 启动计划详情（只读；启用时顶层 file / args / dir 指向 LEProc） */
export interface LaunchLocaleEmulatorPlan {
  enabled: boolean;
  file?: string;
  args?: string[];
  dir?: string;
  target?: string;
}

/**
 * 完整启动计划（用于 launch/plan、game/before-launch 与 ctx.games.getLaunchPlan）。
 * launch/plan 拦截器可修改 file / args / dir / env / run_as_admin / display_name / use_magpie / magpie；
 * 进程检测与追踪相关字段仅供只读检查。
 */
export interface LaunchPlan {
  /** 命中的启动策略 */
  strategy?: LaunchStrategy | (string & {});
  /** 兼容层运行器 ID（Wine / CrossOver / Proton / plugin:...） */
  runner?: string;
  /** 要启动的程序（Steam 游戏是 steam.exe，LE 是 LEProc.exe） */
  file: string;
  args: string[];
  /** 工作目录 */
  dir: string;
  /** 追加的环境变量；Windows 经 ShellExecuteEx 启动，不生效 */
  env: Record<string, string>;
  run_as_admin: boolean;
  /** 进程监控与灵动岛显示名 */
  display_name?: string;
  /** 进程检测根目录（只读） */
  detection_dir?: string;
  /** 进程检测模式（只读） */
  detection_mode?: LaunchDetectionMode | (string & {});
  /** 活跃时长追踪策略（只读） */
  active_track?: LaunchActiveTrack;
  /** 进程退出监控策略（只读） */
  exit_watch?: LaunchExitWatch;
  /** 是否启用进程交接检测（只读） */
  enable_process_handoff?: boolean;
  /** 是否在游戏启动后拉起 Magpie */
  use_magpie?: boolean;
  /** Magpie 启动计划（可在 launch/plan 中修改 enabled / file / args / dir） */
  magpie?: LaunchMagpiePlan;
  /** Steam 启动计划详情 */
  steam?: LaunchSteamPlan;
  /** Locale Emulator 启动计划详情 */
  locale_emulator?: LaunchLocaleEmulatorPlan;
}

/** 拦截器返回值：undefined 表示不改；cancel 为 true 时取消启动并停止后续拦截器 */
export interface InterceptCancel {
  cancel: true;
  /** 显示给用户的原因；缺省为“启动被插件取消” */
  reason?: string;
}

export type LaunchPrepareResult = { options?: LaunchOptions } | InterceptCancel | undefined;
export type LaunchPlanResult = { plan?: Partial<LaunchPlan> } | InterceptCancel | undefined;

export type RunnerPlatform = 'darwin' | 'linux';
export type LaunchModePlatform = 'windows' | 'darwin' | 'linux';
export type RunnerTracking = 'launcher' | 'process-tree' | 'wine';

export interface LaunchRunnerPlan {
  /** 要启动的兼容层/运行时可执行文件绝对路径 */
  file: string;
  /** 命令行参数 */
  args?: string[];
  /** 工作目录（省略时默认为游戏可执行文件所在目录） */
  dir?: string;
  /** 追加的环境变量 */
  env?: Record<string, string>;
  /** 进程监控与灵动岛显示名（省略时默认取游戏可执行文件名） */
  displayName?: string;
  /** 兼容 snake_case 字段 */
  display_name?: string;
}

export type LaunchRunnerPlanResult = LaunchRunnerPlan | InterceptCancel;

export interface LaunchRunnerDefinition {
  /** 插件内唯一 ID，宿主注册后的全局 ID 为 `plugin:<pluginId>/<id>` */
  id: string;
  /** 下拉框显示的运行器名称 */
  name: LocalizedString;
  /** 选中该运行器时展示在下拉框下方的说明文字 */
  description?: LocalizedString;
  /** 支持的桌面平台，仅限 `'darwin'` / `'linux'`；省略时默认两者都支持 */
  platforms?: RunnerPlatform[];
  /** 支持的可执行文件扩展名（如 `['.exe', '.bat']`），省略时默认 `['.exe', '.bat']` */
  extensions?: string[];
  /** 是否在启动配置卡片显示“启动参数”输入框（默认 true） */
  supportsArgs?: boolean;
  /** 是否在启动配置卡片显示容器/Prefix 路径输入框（默认 false） */
  supportsPrefix?: boolean;
  /** 自定义容器/Prefix 输入框标题（supportsPrefix 为 true 时生效） */
  prefixLabel?: LocalizedString;
  /** 自定义容器/Prefix 输入框提示文案（supportsPrefix 为 true 时生效） */
  prefixHint?: LocalizedString;
  /** 进程监控与活跃计时策略，默认 `'launcher'` */
  tracking?: RunnerTracking;
  /** `plan()` 执行超时（毫秒，默认 10000，最多 600000） */
  timeout?: number;
  /** 生成最终启动计划；支持异步（例如弹窗或首次检查依赖），可返回 `{ cancel: true, reason }` 取消启动 */
  plan(payload: { game: Game; options: LaunchOptions }): LaunchRunnerPlanResult | Promise<LaunchRunnerPlanResult>;
}

export interface LaunchModePlan extends LaunchRunnerPlan {
  /** Windows 下是否以管理员权限启动 */
  runAsAdmin?: boolean;
  /** 兼容 snake_case 字段 */
  run_as_admin?: boolean;
  /** Windows 下是否在启动后伴随拉起 Magpie */
  useMagpie?: boolean;
  /** 兼容 snake_case 字段 */
  use_magpie?: boolean;
}

export type LaunchModePlanResult = LaunchModePlan | InterceptCancel;

export interface LaunchModeDefinition {
  /** 插件内唯一 ID，宿主注册后的全局 ID 为 `plugin:<pluginId>/<id>` */
  id: string;
  /** 启动按钮与启动方式菜单中显示的本地化名称 */
  name: LocalizedString;
  /** 临时启动方式下拉菜单副标题与默认启动方式提示文案 */
  description?: LocalizedString;
  /** MDI 图标名（如 `'play'`、`'cloud-outline'`），默认 `'play'` */
  icon?: string;
  /** 支持的桌面平台，省略时默认 `['windows', 'darwin', 'linux']` */
  platforms?: LaunchModePlatform[];
  /** 是否要求先配置本地可执行文件路径（默认 true；设为 false 时跳过文件选择弹窗） */
  requiresPath?: boolean;
  /** 进程监控与活跃计时策略，默认 `'launcher'` */
  tracking?: RunnerTracking;
  /** `plan()` 执行超时（毫秒，默认 10000，最多 600000） */
  timeout?: number;
  /** 可选条件函数：返回真值时对该游戏显示此启动方式 */
  when?(game: Game): boolean;
  /** 生成最终启动计划；支持异步，可返回 `{ cancel: true, reason }` 取消启动 */
  plan(payload: { game: Game; options: LaunchOptions }): LaunchModePlanResult | Promise<LaunchModePlanResult>;
}

export interface TagItem {
  name: string;
  source?: string;
  weight?: number;
  is_spoiler?: boolean;
}

export interface MetadataResult {
  game: Partial<Game>;
  tags?: TagItem[];
}

export interface MetadataSearchOptions extends Record<string, unknown> {
  source?: string;
  sources?: readonly string[];
}

export type AccountProvider = 'bangumi' | 'hikarinagi' | 'kungal' | 'vndb';

export interface AccountInfo {
  provider: AccountProvider;
  /** 用户是否已授权（或已配置访问令牌） */
  authorized: boolean;
  /** 是否需要用户重新授权（例如 refresh token 失效） */
  needs_reauthorization: boolean;
  /** Bangumi 旧版手动 token 标记 */
  legacy_token?: boolean;
  user_id?: string;
  username?: string;
  avatar_url?: string;
  /** 当前访问令牌的过期时间（RFC3339），长期有效或未知时省略 */
  access_token_expires_at?: string;
  /** 最近一次授权或刷新错误信息 */
  last_error?: string;
}

export interface AccountTokenOptions {
  /** 强制刷新访问令牌（如收到 401 后重试时设为 true） */
  forceRefresh?: boolean;
  /** 仅 hikarinagi 有效：用户未登录时是否允许回退到应用级目录只读令牌（默认 false） */
  allowCatalogFallback?: boolean;
}

export interface AccountTokenResult {
  provider: AccountProvider;
  /** 是否为用户已授权令牌；为 false 且 access_token 非空表示目录只读回退令牌 */
  authorized: boolean;
  access_token: string;
  token_type: 'Bearer' | 'Token' | '';
  /** 可直接放入 HTTP Authorization 请求头的完整值（如 "Bearer xxx" 或 VNDB 的 "Token xxx"） */
  authorization: string;
  access_token_expires_at?: string;
}

/** Reserved for compatibility. The host reads only source and sourceId. */
export interface MetadataFetchOptions extends Record<string, unknown> {}

/** Host search and fetch results use the exported Go field names. */
export interface GameMetadataFromWeb {
  Source: string;
  Game: Game;
  Tags: Array<{ Name: string; Source: string; Weight: number; IsSpoiler: boolean }> | null;
}

export interface Category {
  id: string;
  name: string;
  emoji: string;
  is_system?: boolean;
  game_count?: number;
}

export interface DownloadTask {
  id: string;
  request: {
    url: string;
    file_name: string;
    archive_format: string;
    startup_path: string;
    install_subdir: string;
    strip_top_level: boolean;
    title: string;
    download_source: string;
    meta_source: string;
    meta_id: string;
    size: number;
    checksum_algo: string;
    checksum: string;
    expires_at: number;
    headers?: Record<string, string>;
    archive_password?: string;
    cover_url?: string;
  };
  status: 'pending' | 'downloading' | 'extracting' | 'paused' | 'done' | 'error' | 'cancelled';
  created_at?: string;
  /** Percentage from 0 to 100. */
  progress: number;
  downloaded: number;
  total: number;
  error?: string;
  file_path?: string;
}

export type DownloadProgressEvent = DownloadTask;

export interface DownloadImportState {
  task_id: string;
  imported: boolean;
}

export interface InstallRequestInput {
  name: string;
  downloadUrl: string;
  fileName?: string;
  archiveFormat?: string;
  startupPath?: string;
  installSubdir?: string;
  stripTopLevel?: boolean;
  headers?: Record<string, string>;
  archivePassword?: string;
  coverUrl?: string;
  source?: string;
  sourceId?: string;
  size?: number;
  silent?: boolean;
  metadata?: MetadataResult;
}

export type ThemeMode = 'light' | 'dark' | 'system';

/**
 * ctx.theme.extend 可覆盖的宿主语义色板（取值为 "#rgb" / "#rgba" / "#rrggbb" / "#rrggbbaa"）。
 * 只影响读取这些语义令牌的宿主组件；宿主中直接引用固定色阶的少量装饰色不受影响。
 */
export interface ThemePaletteTokens {
  // 文本
  text?: string;
  textStrong?: string;
  textMuted?: string;
  textFaint?: string;
  // 窗口骨架：主区域底色、顶栏、窗口按钮
  appBg?: string;
  topbarBg?: string;
  topbarBorder?: string;
  controlIcon?: string;
  controlHover?: string;
  // 侧边栏导航
  sidebarBg?: string;
  sidebarBorder?: string;
  navText?: string;
  navHover?: string;
  navActiveBg?: string;
  navActive?: string;
  // 输入框
  inputBg?: string;
  inputBorder?: string;
  inputFocus?: string;
  inputIcon?: string;
  placeholder?: string;
  // 次要按钮（secondary）与工具栏按钮
  toolBtnBg?: string;
  toolBtnBorder?: string;
  toolBtnHover?: string;
  toolBtnIcon?: string;
  toolBtnText?: string;
  toolBtnActiveBg?: string;
  toolBtnActiveBorder?: string;
  toolBtnActiveText?: string;
  // 主按钮（primary）与开关打开态
  primaryBtn?: string;
  primaryBtnHover?: string;
  primaryBtnText?: string;
  // 强调色：选中、当前状态与品牌点缀（插件 UI 的 primary / brand / accent / accentSoft 颜色令牌也取它们）
  accent?: string;
  accentText?: string;
  accentSoft?: string;
  accentSoftText?: string;
  // 游戏详情页标签栏：默认文字、悬停文字、选中文字、选中下划线
  tabText?: string;
  tabHover?: string;
  tabActive?: string;
  tabIndicator?: string;
  // 游戏详情页工具栏的图标按钮（状态、打开目录、攻略等）：底色、悬停底色、图标、悬停图标、当前状态外圈与外圈间隙
  actionBtnBg?: string;
  actionBtnHover?: string;
  actionBtnIcon?: string;
  actionBtnIconHover?: string;
  actionBtnRing?: string;
  actionBtnRingOffset?: string;
  // 卡片与封面占位
  cardBg?: string;
  cardBorder?: string;
  cardBorderHover?: string;
  coverBg?: string;
  // 滚动条
  scrollThumb?: string;
  scrollThumbHover?: string;
  // 面板、菜单、分隔线
  panelBg?: string;
  panelBorder?: string;
  divider?: string;
  menuHover?: string;
  menuText?: string;
  /** 下拉菜单当前项的底色（可设为 "#00000000" 只用对勾标记当前项） */
  menuSelected?: string;
  /** 下拉菜单当前项的对勾颜色 */
  menuCheck?: string;
  sectionLabel?: string;
  // 筛选标签（chip）；分段切换（周 / 月 / 年）的轨道、文字与选中文字也取 chipBg / chipText / chipActiveText，滑块取 cardBg
  chipBg?: string;
  chipText?: string;
  chipHover?: string;
  chipActiveBg?: string;
  chipActiveText?: string;
  chipRing?: string;
  // 下拉选择、列表
  selectBg?: string;
  selectBorder?: string;
  selectText?: string;
  listFocus?: string;
  listSelected?: string;
  // 开关：关闭态底色、滑块颜色（打开态取 primaryBtn）
  switchOff?: string;
  switchThumb?: string;
  // 提示气泡
  tooltipBg?: string;
  tooltipText?: string;
  tooltipBorder?: string;
  // 危险按钮（删除、清空等破坏性操作的实心按钮）
  dangerBtn?: string;
  dangerBtnHover?: string;
  dangerBtnText?: string;
}

export interface ThemeTokens {
  id?: string;
  light?: ThemePaletteTokens;
  dark?: ThemePaletteTokens;
  glass?: {
    /**
     * true：开启玻璃模式（可配合 backgroundImage 使用插件自带背景）。
     * false：锁定配色，本插件启用期间不使用用户的自定义背景与玻璃模式（设置页会提示），适合对配色有严格要求的设计主题。
     * 多个插件同时声明时以后注册者为准。
     */
    enabled?: boolean;
    opacity?: number;
    blur?: number;
    backgroundImage?: string;
  };
  /**
   * 宿主全局圆角（DIP），作用于整个界面而不只是某个页面。未声明的项保留各组件自身的圆角。
   * - control：所有按钮、图标按钮、输入框、下拉选择、数字输入、分段切换、侧边栏导航项、菜单项与详情页工具栏 / 启动按钮
   *   （默认 4~8，详情页图标按钮为全圆）
   * - panel：所有浮层与容器面板——下拉菜单、选择列表、弹出层、提示气泡、日期选择、筛选抽屉、数据表格等（默认 6~12）
   * 卡片、封面、标签胶囊与头像等装饰性形状不受影响。
   */
  shape?: {
    control?: number;
    panel?: number;
  };
  /**
   * 替换侧边栏与顶栏的品牌标志。图片路径相对插件目录（如 'assets/wordmark.svg'），支持 svg / png / webp，仅限本地文件。
   * wordmarkDark / iconDark 为深色模式专用图，未设置时深浅色共用。
   * hideWordmark / hideIcon 为 true 时隐藏字标 / 图标（顶栏在字标隐藏时改放图标）。
   */
  brand?: {
    wordmark?: string;
    wordmarkDark?: string;
    icon?: string;
    iconDark?: string;
    hideWordmark?: boolean;
    hideIcon?: boolean;
  };
  /**
   * 窗口材质：让侧边栏透出系统的半透明磨砂材质，再叠一层有色半透明着色。
   * - sidebar：'acrylic' 磨砂（模糊窗口后面的内容）或 'mica' 云母（取桌面壁纸色调，不模糊），未声明时不使用。
   *   Windows 11 22H2 起支持两者；macOS 统一用系统侧边栏材质；Linux、旧版 Windows 没有材质，侧边栏保持不透明的 sidebarBg。
   * - tint / tintDark：叠在材质上的着色（#RRGGBBAA，透明度决定材质透出多少），tintDark 为深色模式专用；
   *   都未设置时取 sidebarBg 的 60% 不透明度。
   * 用户开启自定义背景（玻璃模式）时背景图盖住材质，不启用。Windows 上第一次启用需重启应用才显示
   * （窗口要在创建时带上材质），之后开关即时生效。多个插件声明时以后注册者为准。
   */
  material?: {
    sidebar?: 'acrylic' | 'mica';
    tint?: string;
    tintDark?: string;
  };
}

export interface DecorationOptions {
  id: string;
  layer?: 'background' | 'foreground';
  anchor?: 'bottom-right' | 'bottom-left' | 'top-right' | 'top-left' | 'center';
  offset?: { x: number; y: number };
  size?: { width: number; height: number };
  opacity?: number;
  pointerEvents?: 'none' | 'auto';
  routes?: string[];
  image?: string;
  render?: (props: { route: string; dark: boolean }) => VNode;
}

export interface WindowOpenOptions {
  title?: string;
  width: number;
  height: number;
  x?: number;
  y?: number;
  frameless?: boolean;
  transparent?: boolean;
  alwaysOnTop?: boolean;
  skipTaskbar?: boolean;
  resizable?: boolean;
  render: (props: Record<string, unknown>) => VNode;
}

export interface WindowSize {
  /** 窗口外框宽度（DIP） */
  width: number;
  /** 窗口外框高度（DIP） */
  height: number;
  /** 窗口内容区宽度（已折算缩放系数，DIP） */
  contentWidth: number;
  /** 窗口内容区高度（已折算缩放系数，DIP） */
  contentHeight: number;
}

export interface MainWindowSize extends WindowSize {
  /** 主内容区宽度（内容区减去侧边栏与工作区抽屉，DIP） */
  mainWidth: number;
}

export interface PluginWindowHandle {
  id: string;
  getSize(): WindowSize;
  setSize(w: number, h: number): void;
  setPosition(x: number, y: number): void;
  setAlwaysOnTop(v: boolean): void;
  show(): void;
  hide(): void;
  close(): void;
  onMove(fn: (pos: { x: number; y: number }) => void): void;
  onResize(fn: (size: WindowSize) => void): Disposer;
  onFocus(fn: () => void): void;
  onClose(fn: () => void): void;
}

export interface ConfigFieldSchema {
  key: string;
  type: 'string' | 'boolean' | 'number' | 'enum' | 'secret' | 'file' | 'directory' | 'textarea' | 'color' | 'multi-enum';
  label: string;
  description?: string;
  placeholder?: string;
  default?: unknown;
  options?: Array<{ value: string; label: string }>;
  min?: number;
  max?: number;
  step?: number;
  /** File dialog filters for type: 'file'. */
  filters?: FileDialogFilter[];
  /** Default row count for type: 'textarea'. */
  rows?: number;
  /** Preset hex color swatches for type: 'color'. */
  presets?: string[];
}

export interface ConfigSchema {
  title?: string;
  description?: string;
  icon?: string;
  fields: ConfigFieldSchema[];
}

export interface MetadataSourceDef {
  id: string;
  name: LocalizedString;
  icon?: string;
  link?: (sourceId: string) => string;
  normalizeId?: (input: string) => string | null;
  rateLimit?: { perSecond: number };
  fetch: (sourceId: string, opts: { language: string; signal?: AbortSignal }) => Promise<MetadataResult>;
  search: (name: string, opts: { language: string; limit: number; signal?: AbortSignal }) => Promise<MetadataResult[]>;
  fetchBatch?: (ids: string[], opts: { language: string; signal?: AbortSignal }) => Promise<Record<string, MetadataResult>>;
}

export interface AIMessage {
  role: 'system' | 'user' | 'assistant' | 'tool';
  content: string;
  tool_call_id?: string;
}

export interface AIStreamRequest {
  system?: string;
  messages: AIMessage[];
  tools?: unknown[];
  model?: string;
  baseUrl?: string;
  apiKey?: string;
  maxTurns?: number;
}

export interface AIStreamHandlers {
  onDelta?: (text: string) => void;
  onToolCall?: (call: { id: string; name: string; arguments: Record<string, unknown>; rawArgs: string }) => unknown | Promise<unknown>;
  onDone?: (usage?: Record<string, unknown>) => void;
  onError?: (err: { message: string }) => void;
}

export interface HTMLSelection {
  select(css: string): HTMLSelection;
  first(): HTMLSelection;
  eq(index: number): HTMLSelection;
  length(): number;
  text(): string;
  attr(name: string): string | undefined;
  html(): string;
  map<T>(fn: (el: HTMLSelection, index: number) => T): T[];
}

/** 内置页面的整页接管。插件管理页与插件详情页保留宿主界面。 */
export type PageSlotName =
  | 'page.home'
  | 'page.library'
  | 'page.stats'
  | 'page.categories'
  | 'page.category'
  | 'page.downloads'
  | 'page.settings'
  | 'page.game';

export interface PageSlotProps {
  /** 当前页面地址，省略查询字符串。 */
  path: string;
  /** page.game 和 page.category 提供解码后的 id。 */
  params: { id?: string };
  /** 每个查询参数对应一个数组，保留同名参数。 */
  query: Record<string, string[]>;
  /** 顶部需要为拖动区和窗口按钮预留的高度，单位为 DIP。 */
  safeTop: number;
}

export interface PageSlotDef {
  id: string;
  /** 仅在接管当前页时隐藏顶栏。省略或设为 false 时遵循全局设置。 */
  hideTopBar?: boolean;
  /** 返回 null 或 undefined 时，本次访问使用原生页面。 */
  render(props: PageSlotProps): VNode;
}

export type SlotName =
  | PageSlotName
  | 'sidebar.page'
  | 'workspace.drawer'
  | 'topbar.item'
  | 'library.add_menu'
  | 'library.toolbar'
  | 'game.detail.tab'
  | 'game.detail.hero'
  | 'game.detail.header'
  | 'game.detail.toolbar'
  | 'game.detail.aside'
  | 'game.launch.compat'
  | 'game.actions'
  | 'downloads.header'
  | 'app.decoration'
  | 'settings.section'
  | 'settings.cloud.provider';

export interface CloudProviderSlotProps {
  /** 完整的云存储提供商 ID，如 "plugin:<pluginId>/<id>" */
  providerId: string;
  /** 注册时的短 ID */
  localId: string;
}

export interface CloudProviderSlotDef {
  /** 与 CloudProviderDef.id 对应的短 ID（或完整 ID） */
  id: string;
  title?: string;
  render(props: CloudProviderSlotProps): VNode;
}

export interface CloudBatchUploadItem {
  cloudPath: string;
  localPath: string;
}

export interface CloudProviderDef {
  /** 提供商短 ID（不含空格与 '/'），最终注册为 "plugin:<pluginId>/<id>" */
  id: string;
  /** 设置页下拉框与卡片标题显示的本地化名称 */
  name: LocalizedString;
  /** 可选说明文案（显示在配置卡片顶部） */
  description?: LocalizedString;
  /** 是否需要宿主“备份密码（BackupUserID）”，默认 true；自带账号隔离（类似 Umbra）时可设为 false */
  requiresBackupPassword?: boolean;
  /** 可选远端路径前缀（如 "lunabox"），在默认 getCloudPath 规则下拼接到路径前 */
  pathPrefix?: string;
  /** 初始是否已配置就绪（未传且未提供 isConfigured 时默认 true） */
  configured?: boolean;
  /** 可选同步判定函数：注册时及插件配置变更时在插件线程求值并缓存 */
  isConfigured?: () => boolean;
  /** 可选同步并发上限（1–16，未传时默认 3） */
  concurrency?: number;
  /** 单次云操作超时（毫秒，默认上传/下载 120000、控制操作 30000，上限 600000） */
  timeout?: number;
  /** 将 (userID, subPath) 映射为远端对象路径；省略时默认 "v1/{userID}/{subPath}"（无需密码时为 "{subPath}"） */
  getCloudPath?: (userID: string, subPath: string) => string;
  /** 上传本地文件到远端路径 */
  uploadFile: (cloudPath: string, localPath: string) => Promise<void> | void;
  /** 下载远端文件到本地路径；远端对象不存在时抛出包含 "not found" 或 "404" 的 Error */
  downloadFile: (cloudPath: string, localPath: string) => Promise<void> | void;
  /** 列出 prefix 下的远端对象路径列表 */
  listObjects: (prefix: string) => Promise<string[]> | string[];
  /** 删除远端对象 */
  deleteObject: (key: string) => Promise<void> | void;
  /** 测试云端连接（在设置页点击“测试连接”时调用） */
  testConnection: () => Promise<void> | void;
  /** 可选：确保远端目录存在（对象存储可省略） */
  ensureDir?: (path: string) => Promise<void> | void;
  /** 可选：批量上传多个文件（减少控制面请求） */
  uploadFiles?: (items: CloudBatchUploadItem[]) => Promise<void> | void;
}

export interface HttpUploadFileOptions {
  /** 本地文件路径 */
  filePath: string;
  /** HTTP 方法，默认 "PUT" */
  method?: string;
  headers?: Record<string, string>;
  contentType?: string;
  /** 可选分片上传起始字节偏移 */
  offset?: number;
  /** 可选分片上传字节长度（默认读到文件末尾） */
  length?: number;
  /** 超时毫秒数（默认 120000，上限 600000） */
  timeoutMs?: number;
}

export interface HttpUploadFileResponse {
  status: number;
  ok: boolean;
  headers: Record<string, string>;
  body: string;
}

export interface HttpDownloadFileOptions {
  /** 保存到的本地文件路径（自动建父目录并原子替换） */
  filePath: string;
  /** HTTP 方法，默认 "GET" */
  method?: string;
  headers?: Record<string, string>;
  body?: string;
  /** 超时毫秒数（默认 120000，上限 600000） */
  timeoutMs?: number;
}

export interface HttpDownloadFileResponse {
  status: number;
  ok: boolean;
  headers: Record<string, string>;
  bytesWritten: number;
  /** 仅非 2xx 时携带最多 8 KiB 错误响应文本 */
  body: string;
}

export interface FileStatResult {
  size: number;
  is_dir: boolean;
  mod_time: string;
}

export type FileWatchEventKind = 'create' | 'write' | 'remove' | 'rename' | 'chmod' | 'hint';

export interface FileWatchEvent {
  path: string;
  kind: FileWatchEventKind;
  is_dir?: boolean;
}

export interface FileWatchOptions {
  recursive?: boolean;
  debounceMs?: number;
  ignore?: string[];
}

export interface LaunchCompatSlotProps {
  gameId: string;
  game: Game;
  runner: string;
  goos: 'darwin' | 'linux' | string;
}

export interface LaunchCompatSlotDef {
  id: string;
  title?: string;
  when?(props: LaunchCompatSlotProps): boolean;
  render(props: LaunchCompatSlotProps): VNode;
}

export interface SlotDef {
  id: string;
  title?: string;
  icon?: string;
  group?: 'main' | 'bottom';
  badge?: string;
  mode?: 'normal' | 'batch' | 'both';
  defaultWidth?: number;
  order?: number;
  hideTabs?: string[];
  render?: (props: any) => VNode;
  onPress?: (payload?: any) => void | Promise<void>;
  run?: (game: Game) => void | Promise<void>;
  when?: (game: Game) => boolean;
}

export interface UIContext<T> {
  readonly _defaultValue: T;
  Provider: (props: { value: T; children?: unknown }) => VNode;
}

export interface ErrorBoundaryProps {
  fallback?: VNode | ((error: Error, reset: () => void) => VNode);
  onError?: (error: Error) => void;
  resetKeys?: readonly unknown[];
  children?: unknown;
}

export type VNode =
  | { t: string; k?: string; p?: Record<string, unknown>; on?: Record<string, string>; c?: VNode[] }
  | { type: (props: any) => VNode; props?: Record<string, unknown> }
  | { __fragment: true; children?: unknown }
  | string
  | number
  | boolean
  | null
  | undefined;

export interface EventMap {
  'app/ready': () => void;
  'game/added': (game: Game) => void;
  'game/updated': (game: Game) => void;
  'game/deleted': (payload: { id: string }) => void;
  /**
   * 启动拦截器：解析启动方式之前调用，可改写启动选项或取消启动。game 只读。
   * 需要等用户操作（如弹出 ctx.ui.select）时，注册时传入 `{ timeout }` 放宽超时（默认 3 秒，最多 10 分钟）。
   */
  'launch/prepare': (payload: { game: Game; options: LaunchOptions }) => LaunchPrepareResult | Promise<LaunchPrepareResult>;
  /**
   * 启动拦截器：启动计划生成之后、启动进程之前调用，可改写程序、参数、工作目录、环境变量，或取消启动。game 只读。
   * 返回的对象会深合并进当前载荷（数组整体替换），多个插件按插件顺序依次执行。
   */
  'launch/plan': (payload: { game: Game; plan: LaunchPlan }) => LaunchPlanResult | Promise<LaunchPlanResult>;
  /** 通知：拦截器都已执行，进程即将启动 */
  'game/before-launch': (payload: { game: Game; plan: LaunchPlan }) => void;
  /** 通知：进程已启动，游玩记录已创建 */
  'game/launched': (payload: { game: Game; sessionId: string }) => void;
  /** 通知：识别到实际运行的游戏进程（或进程交接到新进程） */
  'game/running': (payload: { game: Game; sessionId: string; pid: number; processName: string; reason: string }) => void;
  'session/ended': (payload: { gameId: string; sessionId: string; duration: number }) => void;
  'metadata/before-search': (payload: { name: string; source: string }) => { name: string } | undefined;
  'metadata/after-fetch': (payload: { source: string; result: MetadataResult }) => MetadataResult | undefined;
}

export interface ProcessOptions {
  /** 工作目录 */
  cwd?: string;
  /** 追加的环境变量 */
  env?: Record<string, string>;
  /** 毫秒；exec 默认 60000，0 表示不限。spawn 不使用 */
  timeout?: number;
  /** 写入标准输入的内容 */
  input?: string;
  /** 为 true 时 command 是一整行命令，交给系统 shell（Windows 为 cmd.exe，其他平台为 /bin/sh） */
  shell?: boolean;
  /** 输出编码：auto（默认，非 UTF-8 时按系统代码页解码，如 GBK）| utf8 | gbk | big5 | shift_jis | euc-kr */
  encoding?: string;
}

export interface ExecResult {
  /** 退出码；未能取得时为 -1 */
  code: number;
  stdout: string;
  stderr: string;
  timedOut: boolean;
  /** 输出超过 8 MiB 被截断 */
  truncated: boolean;
}

export interface ProcessHandle {
  pid: number;
  onStdout(fn: (text: string) => void): void;
  onStderr(fn: (text: string) => void): void;
  onExit(fn: (result: { code: number; error?: string }) => void): void;
  write(data: string): void;
  closeStdin(): void;
  /** 结束进程及其子进程 */
  kill(): void;
}

export interface ConfirmOptions {
  title?: string;
  message?: string;
  confirmText?: string;
  cancelText?: string;
  danger?: boolean;
}

export interface PromptOptions extends ConfirmOptions {
  placeholder?: string;
  default?: string;
  password?: boolean;
}

export interface FileDialogFilter {
  name: string;
  /** 扩展名支持 png、.png 和 *.png 三种格式 */
  extensions: string[];
}

export interface OpenDirectoryOptions {
  title?: string;
  directory?: string;
  showHiddenFiles?: boolean;
}

export interface OpenFileOptions extends OpenDirectoryOptions {
  filters?: FileDialogFilter[];
}

export interface SaveFileOptions extends OpenFileOptions {
  filename?: string;
}

export interface NotificationOptions {
  id?: string;
  title: string;
  subtitle?: string;
  body?: string;
  group?: string;
  /** 本地 PNG 或 JPEG 文件，相对地址以插件目录为起点 */
  image?: string;
  silent?: boolean;
}

export interface SelectOptions extends ConfirmOptions {
  options: Array<{ value: string; label: string; description?: string; icon?: string }>;
  /** 默认选中的 value */
  default?: string;
}

export interface Context {
  logger: {
    info(...args: unknown[]): void;
    warn(...args: unknown[]): void;
    error(...args: unknown[]): void;
  };
  i18n: {
    language: string;
    getLanguage(): string;
    t(key: string, args?: Record<string, unknown>): string;
    onChange(fn: (lang: string) => void): Disposer;
  };
  storage: {
    get<T = unknown>(key: string): T | undefined;
    set(key: string, value: unknown): void;
    delete(key: string): void;
    keys(): string[];
  };
  db: {
    exec(sql: string, params?: unknown[]): Promise<{ rowsAffected: number; lastInsertId: number }>;
    query<T = Record<string, unknown>>(sql: string, params?: unknown[]): Promise<T[]>;
    queryOne<T = Record<string, unknown>>(sql: string, params?: unknown[]): Promise<T | null>;
    transaction(statements: Array<{ sql: string; params?: unknown[] }>): Promise<Array<{ rowsAffected: number; lastInsertId: number }>>;
  };
  config: {
    define(schema: ConfigSchema | Record<string, Omit<ConfigFieldSchema, 'key'>>): Disposer;
    get<T = Record<string, unknown>>(): T;
    onChange<T = Record<string, unknown>>(fn: (next: T) => void): Disposer;
  };
  games: {
    list(query?: GameListQuery): Promise<{ games: Game[]; total: number; limit: number; offset: number; has_more: boolean }>;
    get(id: string): Promise<Game>;
    findBySource(source: string, sourceId: string): Promise<Game | null>;
    /** 新增游戏（不走导入向导）；返回入库后的游戏 */
    create(input: GameCreateInput): Promise<Game>;
    update(id: string, patch: GamePatch): Promise<Game>;
    batchUpdate(patches: Array<{ id: string; patch: GamePatch }>): Promise<{ updated: number; failed?: Array<{ id: string; error: string }> }>;
    delete(id: string): Promise<void>;
    batchDelete(ids: string[]): Promise<{ deleted: number }>;
    /** 把用户标签设为给定列表（刮削标签不受影响） */
    setTags(id: string, tags: string[]): Promise<GameTag[]>;
    /** 重新拉取元数据：指定 source 时只用该来源，指定 fields 时只更新这些字段 */
    refreshMetadata(id: string, opts?: { source?: string; fields?: MetadataUpdateField[] }): Promise<Game>;
    /** 下载远程封面并设为本地封面，返回本地路径 */
    setCoverFromURL(id: string, url: string): Promise<string>;
    /** 解析游戏的完整启动计划（含 Steam / Magpie / Locale Emulator 与检测配置），不实际启动进程 */
    getLaunchPlan(id: string, options?: LaunchOptions): Promise<LaunchPlan>;
    /** 启动游戏；传入 options 时覆盖游戏自身的启动配置 */
    start(id: string, options?: LaunchOptions): Promise<boolean>;
    onChanged(fn: (payload: GameChangedEvent) => void): Disposer;
    tags: {
      list(gameId: string): Promise<GameTag[]>;
      add(gameId: string, name: string): Promise<GameTag[]>;
      remove(tagId: string): Promise<void>;
      /** 按关键字搜索库内已有的标签名 */
      search(query: string): Promise<string[]>;
      gameIds(tagName: string): Promise<string[]>;
    };
    sources: {
      list(gameId: string): Promise<GameMetadataSource[]>;
      upsert(gameId: string, source: string, sourceId: string): Promise<GameMetadataSource[]>;
      setDefault(gameId: string, source: string): Promise<void>;
      remove(gameId: string, source: string): Promise<void>;
    };
    sessions: {
      list(gameId: string): Promise<PlaySession[]>;
      add(gameId: string, input: { start_time: string; duration: number }): Promise<PlaySession>;
      update(session: PlaySession): Promise<void>;
      remove(sessionId: string): Promise<void>;
    };
    progress: {
      get(gameId: string): Promise<GameProgress | null>;
      list(gameId: string): Promise<GameProgress[]>;
      save(progress: GameProgress): Promise<GameProgress>;
      clear(gameId: string): Promise<void>;
    };
    review: {
      get(gameId: string): Promise<GameReview | null>;
      save(review: GameReview): Promise<GameReview>;
    };
  };
  launchers: {
    /** 注册兼容层运行器（macOS / Linux，与内置 Wine / CrossOver / Proton 平级），卸载时自动撤销 */
    register(def: LaunchRunnerDefinition): Disposer;
    /** 注册顶层启动方式（出现在详情页“临时启动方式”菜单与“启动配置 → 默认启动方式”），卸载时自动撤销 */
    registerMode(def: LaunchModeDefinition): Disposer;
  };
  cloud: {
    /** 注册云存储 / 云同步提供商（接入设置页“云配置”与宿主自动云同步/云备份），卸载时自动撤销 */
    registerProvider(def: CloudProviderDef): Disposer;
    /** 更新已注册云存储提供商的就绪状态（如 OAuth 登录或登出后调用） */
    setConfigured(id: string, configured: boolean): void;
  };
  categories: {
    list(): Promise<Category[]>;
    get(id: string): Promise<Category>;
    /** 游戏所在的收藏夹 */
    listByGame(gameId: string): Promise<Category[]>;
    /** 收藏夹里的游戏 */
    games(categoryId: string): Promise<Game[]>;
    create(input: { name: string; emoji?: string }): Promise<Category | null>;
    update(id: string, patch: { name?: string; emoji?: string }): Promise<void>;
    delete(id: string): Promise<void>;
    addGames(categoryId: string, gameIds: string[]): Promise<void>;
    removeGames(categoryId: string, gameIds: string[]): Promise<void>;
  };
  metadata: {
    registerSource(def: MetadataSourceDef): Disposer;
    search(name: string, opts?: MetadataSearchOptions): Promise<GameMetadataFromWeb[]>;
    fetch(source: string, sourceId: string, opts?: MetadataFetchOptions): Promise<GameMetadataFromWeb>;
    /** 获取内置站点的访问令牌（支持 'bangumi' | 'hikarinagi' | 'kungal' | 'vndb'）；如需完整授权状态或强制刷新请使用 ctx.accounts */
    getAuthToken(source: string): Promise<string>;
  };
  /** 外部站点账号授权状态与托管访问令牌（支持 bangumi / hikarinagi / kungal / vndb） */
  accounts: {
    /** 列出所有支持站点的授权状态与用户信息（不含 token，不触发网络刷新） */
    list(): Promise<AccountInfo[]>;
    /** 获取指定站点的授权状态与用户信息（不含 token，不触发网络刷新） */
    get(provider: AccountProvider): Promise<AccountInfo>;
    /** 获取指定站点的有效访问令牌（OAuth 过期时自动刷新，不暴露客户端密钥与 refresh token） */
    getToken(provider: AccountProvider, opts?: AccountTokenOptions): Promise<AccountTokenResult>;
  };
  downloads: {
    requestInstall(req: InstallRequestInput): Promise<{ pending?: boolean; taskId?: string; queued?: boolean }>;
    list(): Promise<DownloadTask[]>;
    getImportStates(reqs: Array<{ task_id?: string; file_path?: string; meta_source?: string; meta_id?: string }>): Promise<DownloadImportState[]>;
    onProgress(fn: (ev: DownloadProgressEvent) => void): Disposer;
    onImported(fn: (taskId: string) => void): Disposer;
  };
  import: {
    openModal(opts?: string | { path?: string; metadata?: MetadataResult }): void;
    fromPath(req: { path: string; exePath?: string; name?: string; source?: string; sourceId?: string; metadata?: MetadataResult; categoryIds?: string[] }): Promise<unknown>;
  };
  theme: {
    isDark(): boolean;
    getMode(): ThemeMode;
    setMode(mode: ThemeMode): Promise<void>;
    onChange(fn: (ev: { dark: boolean; mode: ThemeMode }) => void): Disposer;
    extend(tokens: ThemeTokens): Disposer;
    registerFont(def: { family: string; file: string; target?: 'ui' | 'mono' }): Disposer;
    registerDecoration(def: DecorationOptions): Disposer;
  };
  window: {
    open(id: string, opts: WindowOpenOptions): PluginWindowHandle;
    main: {
      show(): void;
      focus(): void;
      minimize(): void;
      isVisible(): boolean;
      getSize(): MainWindowSize;
      onResize(fn: (size: MainWindowSize) => void): Disposer;
    };
  };
  ai: {
    getConfig(): { configured: boolean; provider: string; model: string };
    /**
     * 宿主设置页配置的 AI 服务凭据（OpenAI 兼容端点），供插件自带的 agent 运行时（如 pi）直接使用。
     * 未配置时 configured 为 false、apiKey 为空。
     */
    getCredentials(): { configured: boolean; provider: string; baseUrl: string; apiKey: string; model: string };
    complete(req: AIStreamRequest): Promise<{ content: string; toolCalls?: unknown[]; usage?: Record<string, unknown> }>;
    stream(req: AIStreamRequest, handlers: AIStreamHandlers): Disposer;
  };
  http: {
    /** 从本地磁盘流式上传文件（或指定字节区间分片）到 HTTP 端点，遵守宿主代理与统一 User-Agent */
    uploadFile(url: string, opts: HttpUploadFileOptions): Promise<HttpUploadFileResponse>;
    /** 从 HTTP 端点流式下载响应体并原子写入本地文件，遵守宿主代理与统一 User-Agent */
    downloadFile(url: string, opts: HttpDownloadFileOptions): Promise<HttpDownloadFileResponse>;
    sse(
      url: string,
      init: { method?: string; headers?: Record<string, string>; body?: string },
      handlers: { onEvent?: (ev: { event: string; id: string; data: string }) => void; onDone?: () => void; onError?: (err: { message: string }) => void }
    ): Disposer;
  };
  /**
   * 注册事件监听或拦截器。timeout（毫秒）只对拦截器（launch/*）生效：默认 3000，最多 600000。
   */
  on<K extends keyof EventMap>(event: K, listener: EventMap[K], opts?: { prepend?: boolean; timeout?: number }): Disposer;
  ui: {
    slot(name: PageSlotName, def: PageSlotDef): Disposer;
    slot(name: 'game.launch.compat', def: LaunchCompatSlotDef): Disposer;
    slot(name: 'settings.cloud.provider', def: CloudProviderSlotDef): Disposer;
    slot(name: Exclude<SlotName, PageSlotName | 'game.launch.compat' | 'settings.cloud.provider'>, def: SlotDef | DecorationOptions): Disposer;
    toast(msg: string, type?: 'info' | 'success' | 'error' | 'loading'): void;
    navigate(path: string, params?: Record<string, unknown>): void;
    getRoute(): string;
    onNavigate(fn: (route: string) => void): Disposer;
    openDrawer(id: string, props?: Record<string, unknown>): void;
    closeDrawer(): void;
    /** 确认对话框：确认为 true，取消（或插件卸载）为 false。主窗口隐藏时会先显示主窗口 */
    confirm(opts: ConfirmOptions): Promise<boolean>;
    /** 单选对话框：返回选中项的 value，取消为 null */
    select(opts: SelectOptions): Promise<string | null>;
    /** 确认时返回输入的原文，允许空字符串。取消或卸载时返回 null */
    prompt(opts?: PromptOptions): Promise<string | null>;
    openFile(opts?: OpenFileOptions): Promise<string | null>;
    openDirectory(opts?: OpenDirectoryOptions): Promise<string | null>;
    saveFile(opts?: SaveFileOptions): Promise<string | null>;
  };
  html: {
    parse(html: string): HTMLSelection;
  };
  shell: {
    openURL(url: string): Promise<void>;
    openPath(path: string): Promise<void>;
  };
  clipboard: {
    readText(): Promise<string>;
    writeText(text: string): Promise<void>;
  };
  notifications: {
    send(opts: NotificationOptions): Promise<void>;
  };
  audio: {
    play(src: string, opts?: { volume?: number } | number): void;
    stop(src?: string): void;
  };
  fs: {
    readFile(path: string): Promise<string>;
    writeFile(path: string, content: string): Promise<void>;
    readBytes(path: string): Promise<Uint8Array>;
    writeBytes(path: string, data: Uint8Array | ArrayBuffer | ArrayBufferView | number[]): Promise<void>;
    copy(src: string, dst: string): Promise<void>;
    rename(src: string, dst: string): Promise<void>;
    watch(path: string, listener: (events: FileWatchEvent[]) => void, opts?: FileWatchOptions): Disposer;
    exists(path: string): Promise<boolean>;
    readDir(path: string): Promise<Array<{ name: string; is_dir: boolean }>>;
    mkdir(path: string): Promise<void>;
    remove(path: string): Promise<void>;
    stat(path: string): Promise<FileStatResult>;
    /** 流式计算本地文件的十六进制摘要，algorithm 支持 'sha256'（默认）| 'sha1' | 'md5' */
    hashFile(path: string, algorithm?: 'sha256' | 'sha1' | 'md5'): Promise<string>;
  };
  archive: {
    extract(source: string, targetDir: string): Promise<{ extracted: boolean }>;
    zip(source: string, targetZip: string): Promise<{ size: number }>;
  };
  /**
   * 执行本机命令（插件完全信任，与主程序同权限；宿主不做沙箱）。
   * 让 AI 调用命令的插件应先用 ctx.ui.confirm 让用户逐条确认。插件卸载时 spawn 的进程树会被结束。
   */
  process: {
    /** 当前系统：windows | darwin | linux */
    platform: string;
    exec(command: string, opts?: ProcessOptions): Promise<ExecResult>;
    exec(command: string, args: string[], opts?: ProcessOptions): Promise<ExecResult>;
    spawn(command: string, opts?: ProcessOptions): ProcessHandle;
    spawn(command: string, args: string[], opts?: ProcessOptions): ProcessHandle;
  };
  paths: {
    plugin: string;
    data: string;
  };
  effect(setup: () => void | Disposer): Disposer;
}
