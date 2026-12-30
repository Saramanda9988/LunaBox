export * from './types';
import type {
  AvatarProps,
  BadgeProps,
  BoxProps,
  ButtonProps,
  CardProps,
  ChartProps,
  CheckboxProps,
  CodeBlockProps,
  CollapsibleProps,
  ColorPickerProps,
  ColumnProps,
  ComboboxProps,
  Context,
  DateInputProps,
  DividerProps,
  DropdownMenuProps,
  EmptyProps,
  ErrorBoundaryProps,
  GridProps,
  HeroBannerProps,
  IconButtonProps,
  IconProps,
  ImageProps,
  InputProps,
  LinkProps,
  MarkdownProps,
  MarqueeProps,
  ModalProps,
  NativeSlotProps,
  NumberInputProps,
  PopoverProps,
  ProgressProps,
  RadioGroupProps,
  RangeSliderProps,
  RichTextProps,
  RowProps,
  ScrollAreaProps,
  SegmentedProps,
  SelectProps,
  SkeletonProps,
  SliderProps,
  SpacerProps,
  SplitProps,
  StackProps,
  SVGProps,
  SwitchProps,
  TableProps,
  TabsProps,
  TextareaProps,
  TextProps,
  ThemeTokens,
  TooltipProps,
  UIContext,
  VirtualGridProps,
  VirtualListProps,
  VNode,
} from './types';

export const Fragment = Symbol.for('lunabox.Fragment');

export declare function useState<T>(initial: T | (() => T)): [T, (next: T | ((prev: T) => T)) => void];
export declare function useEffect(setup: () => void | (() => void), deps?: readonly unknown[]): void;
export declare function useRef<T>(initial: T): { current: T };
export declare function useMemo<T>(factory: () => T, deps?: readonly unknown[]): T;
export declare function useCallback<F extends (...args: any[]) => unknown>(fn: F, deps: readonly unknown[]): F;
export declare function useReducer<S, A, I = S>(
  reducer: (state: S, action: A) => S,
  ...args: [initialArg: S, init?: undefined] | [initialArg: I, init: (arg: I) => S]
): [S, (action: A) => void];
export declare function createContext<T>(defaultValue: T): UIContext<T>;
export declare function useContext<T>(context: UIContext<T>): T;

export declare function h(type: unknown, props?: Record<string, unknown> | null, ...children: unknown[]): VNode;
export declare function jsx(type: unknown, props?: Record<string, unknown> | null, key?: string): VNode;
export declare const jsxs: typeof jsx;

export type ComponentFactory<P = Record<string, unknown>> = (props?: P & { k?: string; key?: string; children?: unknown }) => VNode;

export declare const ErrorBoundary: ComponentFactory<ErrorBoundaryProps>;
export declare const Column: ComponentFactory<ColumnProps>;
export declare const Row: ComponentFactory<RowProps>;
export declare const Box: ComponentFactory<BoxProps>;
/** @deprecated Identical to Box. Use Box directly. */
export declare const Stack: ComponentFactory<StackProps>;
export declare const Modal: ComponentFactory<ModalProps>;
export declare const Split: ComponentFactory<SplitProps>;
export declare const Popover: ComponentFactory<PopoverProps>;
export declare const ScrollArea: ComponentFactory<ScrollAreaProps>;
export declare const Marquee: ComponentFactory<MarqueeProps>;
export declare const Grid: ComponentFactory<GridProps>;
export declare const Text: ComponentFactory<TextProps>;
export declare const RichText: ComponentFactory<RichTextProps>;
export declare const Link: ComponentFactory<LinkProps>;
export declare const Chart: ComponentFactory<ChartProps>;
export declare const SVG: ComponentFactory<SVGProps>;
export declare const Markdown: ComponentFactory<MarkdownProps>;
export declare const CodeBlock: ComponentFactory<CodeBlockProps>;
export declare const Button: ComponentFactory<ButtonProps>;
export declare const IconButton: ComponentFactory<IconButtonProps>;
export declare const DropdownMenu: ComponentFactory<DropdownMenuProps>;
export declare const Input: ComponentFactory<InputProps>;
export declare const Textarea: ComponentFactory<TextareaProps>;
export declare const Switch: ComponentFactory<SwitchProps>;
export declare const Checkbox: ComponentFactory<CheckboxProps>;
export declare const Select: ComponentFactory<SelectProps>;
export declare const NumberInput: ComponentFactory<NumberInputProps>;
export declare const Slider: ComponentFactory<SliderProps>;
export declare const RangeSlider: ComponentFactory<RangeSliderProps>;
export declare const Segmented: ComponentFactory<SegmentedProps>;
export declare const RadioGroup: ComponentFactory<RadioGroupProps>;
export declare const DateInput: ComponentFactory<DateInputProps>;
export declare const ColorPicker: ComponentFactory<ColorPickerProps>;
export declare const Combobox: ComponentFactory<ComboboxProps>;
export declare const Tabs: ComponentFactory<TabsProps>;
export declare const Badge: ComponentFactory<BadgeProps>;
/** @deprecated Use Column or Box with surface="card" instead. */
export declare const Card: ComponentFactory<CardProps>;
export declare const Collapsible: ComponentFactory<CollapsibleProps>;
export declare const Progress: ComponentFactory<ProgressProps>;
export declare const Image: ComponentFactory<ImageProps>;
export declare const Avatar: ComponentFactory<AvatarProps>;
export declare const Empty: ComponentFactory<EmptyProps>;
export declare const Skeleton: ComponentFactory<SkeletonProps>;
export declare const Tooltip: ComponentFactory<TooltipProps>;
export declare const Table: ComponentFactory<TableProps>;
export declare const Divider: ComponentFactory<DividerProps>;
export declare const Spacer: ComponentFactory<SpacerProps>;
export declare const Icon: ComponentFactory<IconProps>;
export declare const NativeSlot: ComponentFactory<NativeSlotProps>;
/** @deprecated Rigid page template with fixed height and layout limits. Compose custom hero sections with Box, Column, Row, Image, Text, Icon, and NativeSlot instead. */
export declare const HeroBanner: ComponentFactory<HeroBannerProps>;
/** 基于 ScrollArea 视口追踪的虚拟列表组件：仅渲染可见区间（含 overscan），视口外节点与图片自动卸载 */
export declare function VirtualList<T = any>(props: VirtualListProps<T> & { k?: string; key?: string }): VNode;
/** 基于 ScrollArea 视口追踪的自适应列数虚拟网格组件：仅渲染可见行（含 overscan），视口外节点与图片自动卸载 */
export declare function VirtualGrid<T = any>(props: VirtualGridProps<T> & { k?: string; key?: string }): VNode;

export declare function defineThemePreset(preset: ThemeTokens): ThemeTokens;
export declare function createPagination<T>(
  fetcher: (args: { page: number; pageSize: number; query: string }) => Promise<T[] | { items: T[]; hasMore: boolean }>,
  options?: { pageSize?: number }
): (queryKey: string) => {
  items: T[];
  page: number;
  loading: boolean;
  hasMore: boolean;
  error: string | null;
  loadMore: () => void;
  refresh: () => void;
};
export declare function createAIChatStore(
  ctx: Context,
  options?: {
    system?: string;
    tools?: unknown[];
    model?: string;
    baseUrl?: string;
    apiKey?: string;
    onToolCall?: (call: { id: string; name: string; arguments: Record<string, unknown> }) => unknown | Promise<unknown>;
    onError?: (err: { message: string }) => void;
  }
): {
  getState(): { messages: Array<{ role: string; content: string; toolCalls?: Array<{ id: string; name: string; status: string; arguments?: unknown; result?: string }> }>; streaming: boolean };
  subscribe(fn: () => void): () => void;
  send(content: string): void;
  abort(): void;
  clear(): void;
};
