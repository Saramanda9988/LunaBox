export const Fragment = Symbol.for('lunabox.Fragment');

const __instances = new Map();
let __currentInst = null;
let __hookIndex = 0;
let __handlerSeq = 0;

function __isEqualDeps(a, b) {
  if (!a || !b || a.length !== b.length) return false;
  for (let i = 0; i < a.length; i++) {
    if (!Object.is(a[i], b[i])) return false;
  }
  return true;
}

function __scheduleRender(inst) {
  if (!inst || inst.disposed || inst.scheduled) return;
  inst.scheduled = true;
  queueMicrotask(() => {
    inst.scheduled = false;
    if (!inst.disposed) __renderInstance(inst);
  });
}

export function createContext(defaultValue) {
  const ctx = {
    _defaultValue: defaultValue,
    Provider({ value, children }) {
      return { __contextProvider: true, ctx, value, children };
    },
  };
  return ctx;
}

export function useContext(ctx) {
  if (!__currentInst) throw new Error('useContext must be called inside a component render');
  const stack = __currentInst.contextStack;
  for (let i = stack.length - 1; i >= 0; i--) {
    if (stack[i].ctx === ctx) return stack[i].value;
  }
  return ctx._defaultValue;
}

export function ErrorBoundary({ children, fallback, onError, resetKeys } = {}) {
  const inst = __currentInst;
  const ref = useRef(null);
  if (!ref.current) {
    const state = { error: null, keys: resetKeys, retry: false, hooks: [] };
    ref.current = state;
    ref.cleanup = () => __cleanupHooks(state.hooks);
    state.reset = () => {
      if (!state.error) return;
      state.retry = true;
      __scheduleRender(inst);
    };
  }
  const state = ref.current;
  if (state.error && (state.retry || (state.keys !== resetKeys && !__isEqualDeps(state.keys, resetKeys)))) {
    __cleanupHooks(state.hooks);
    state.error = null;
    state.retry = false;
  }
  state.keys = resetKeys;
  return { __errorBoundary: true, state, children, fallback, onError };
}

// Keep the scope active through the entire subtree, including native node children.
function __renderScoped(node, render, handlers) {
  const inst = __currentInst;
  if (node.__contextProvider) {
    inst.contextStack.push(node);
    try {
      return render(node.children);
    } finally {
      inst.contextStack.pop();
    }
  }

  // A failed subtree and its fallback can use different numbers of hooks.
  // Give them a local hook list so sibling hook indices never shift.
  const { state, children, fallback, onError } = node;
  const parentHooks = inst.hooks;
  const parentIndex = __hookIndex;
  const parentBoundary = inst.inBoundary;
  inst.inBoundary = true;
  inst.hooks = state.hooks;
  __hookIndex = 0;
  try {
    if (!state.error) {
      const effectCount = inst.pendingEffects.length;
      const firstHandler = __handlerSeq + 1;
      try {
        return render(children);
      } catch (err) {
        inst.pendingEffects.length = effectCount;
        for (let i = firstHandler; i <= __handlerSeq; i++) handlers.delete('h' + i);
        __cleanupHooks(state.hooks);
        __hookIndex = 0;
        state.error = err instanceof Error ? err : new Error(String(err));
        if (typeof onError === 'function') onError(state.error);
      }
    }
    return render(typeof fallback === 'function' ? fallback(state.error, state.reset) : fallback);
  } finally {
    inst.inBoundary = parentBoundary;
    inst.hooks = parentHooks;
    __hookIndex = parentIndex;
  }
}

function __serializeChildren(raw, handlers) {
  const out = [];
  __flattenChildren(raw, out, handlers);
  return out;
}

function __flattenChildren(raw, out, handlers) {
  if (raw == null || typeof raw === 'boolean') return;
  if (Array.isArray(raw)) {
    for (const child of raw) __flattenChildren(child, out, handlers);
  } else if (raw.__fragment) {
    __flattenChildren(raw.children, out, handlers);
  } else if (typeof raw.type === 'function') {
    __flattenChildren(raw.type(raw.props || {}), out, handlers);
  } else if (raw.__contextProvider || raw.__errorBoundary) {
    // Stage the result so a throw discards even previously serialized siblings.
    const nodes = __renderScoped(raw, kids => __serializeChildren(kids, handlers), handlers);
    for (const node of nodes) out.push(node);
  } else {
    const node = __serializeNode(raw, handlers);
    if (node) out.push(node);
  }
}

function __serializeNode(vnode, handlers) {
  if (vnode == null || vnode === false || vnode === true) return null;
  if (typeof vnode === 'string' || typeof vnode === 'number') {
    return { t: 'Text', p: { text: String(vnode) } };
  }
  if (typeof vnode.type === 'function') {
    const rendered = vnode.type(vnode.props || {});
    return __serializeNode(rendered, handlers);
  }
  if (vnode.__contextProvider || vnode.__errorBoundary) {
    return __renderScoped(vnode, kids => __serializeNode(kids, handlers), handlers);
  }
  if (vnode.__fragment || Array.isArray(vnode)) {
    return { t: 'Column', c: __serializeChildren(vnode, handlers) };
  }
  if (typeof vnode.t === 'string') {
    const node = { t: vnode.t };
    if (vnode.k != null && String(vnode.k) !== '') node.k = String(vnode.k);
    if (vnode.p && typeof vnode.p === 'object') {
      const props = {};
      let hasProps = false;
      let complexProps = false;
      const evs = vnode.on ? Object.assign({}, vnode.on) : {};
      let hasEvs = Object.keys(evs).length > 0;
      for (const [key, val] of Object.entries(vnode.p)) {
        if (val === undefined) continue;
        if (key === 'k' || key === 'key') {
          if (!node.k && val != null) node.k = String(val);
          continue;
        }
        if (key === 'children') continue;
        if (typeof val === 'function' && key.length > 2 && key.startsWith('on') && key[2] >= 'A' && key[2] <= 'Z') {
          const evName = key[2].toLowerCase() + key.slice(3);
          const hid = 'h' + (++__handlerSeq);
          handlers.set(hid, val);
          evs[evName] = hid;
          hasEvs = true;
          continue;
        }
        if (typeof val === 'function') continue;
        if (typeof val === 'object' || typeof val === 'bigint') complexProps = true;
        props[key] = val;
        hasProps = true;
      }
      // Resolve nested getters and toJSON while their boundary can catch failures.
      if (hasProps) node.p = complexProps && __currentInst.inBoundary ? JSON.parse(JSON.stringify(props)) : props;
      if (hasEvs) node.on = evs;
    } else if (vnode.on && Object.keys(vnode.on).length > 0) {
      node.on = vnode.on;
    }
    const rawKids = vnode.c || (vnode.p ? vnode.p.children : null);
    if (rawKids != null) {
      const serialized = __serializeChildren(rawKids, handlers);
      if (serialized.length > 0) node.c = serialized;
    }
    return node;
  }
  return null;
}

function __renderInstance(inst) {
  if (!inst || inst.disposed) return;
  const prevInst = __currentInst;
  const prevIdx = __hookIndex;
  __currentInst = inst;
  __hookIndex = 0;
  inst.pendingEffects = [];

  try {
    const vnode = inst.renderFn(inst.props || {});
    const handlers = new Map();
    const tree = __serializeNode(vnode, handlers);
    inst.handlers = handlers;
    inst.version++;
    if (typeof globalThis.__lunabox_commitTree === 'function') {
      globalThis.__lunabox_commitTree(inst.id, inst.version, JSON.stringify(tree), '');
    }
    const effects = inst.pendingEffects;
    inst.pendingEffects = [];
    for (let i = 0; i < effects.length; i++) {
      const eff = effects[i];
      if (typeof eff.cleanup === 'function') {
        try { eff.cleanup(); } catch (e) { console.error(e); }
        eff.cleanup = null;
      }
      try {
        const res = eff.setup();
        if (typeof res === 'function') eff.cleanup = res;
      } catch (e) {
        console.error(e);
      }
    }
  } catch (err) {
    const msg = err && err.stack ? String(err.stack) : String(err);
    if (typeof globalThis.__lunabox_commitTree === 'function') {
      globalThis.__lunabox_commitTree(inst.id, inst.version, 'null', msg);
    }
  } finally {
    __currentInst = prevInst;
    __hookIndex = prevIdx;
  }
}

export function useState(initial) {
  const inst = __currentInst;
  if (!inst) throw new Error('useState must be called inside a component render');
  const idx = __hookIndex++;
  if (idx >= inst.hooks.length) {
    inst.hooks.push({ value: typeof initial === 'function' ? initial() : initial });
  }
  const slot = inst.hooks[idx];
  const setState = (next) => {
    const resolved = typeof next === 'function' ? next(slot.value) : next;
    if (!Object.is(resolved, slot.value)) {
      slot.value = resolved;
      __scheduleRender(inst);
    }
  };
  return [slot.value, setState];
}

export function useRef(initial) {
  const inst = __currentInst;
  if (!inst) throw new Error('useRef must be called inside a component render');
  const idx = __hookIndex++;
  if (idx >= inst.hooks.length) {
    inst.hooks.push({ current: initial });
  }
  return inst.hooks[idx];
}

export function useMemo(factory, deps) {
  const inst = __currentInst;
  if (!inst) throw new Error('useMemo must be called inside a component render');
  const idx = __hookIndex++;
  const prev = inst.hooks[idx];
  if (prev && __isEqualDeps(prev.deps, deps)) {
    return prev.value;
  }
  const value = factory();
  inst.hooks[idx] = { value, deps };
  return value;
}

export function useCallback(fn, deps) {
  return useMemo(() => fn, deps);
}

export function useReducer(reducer, initialArg, init) {
  const [state, setState] = useState(() => init ? init(initialArg) : initialArg);
  const latest = useRef(reducer);
  latest.current = reducer;
  const dispatch = useCallback(action => setState(prev => latest.current(prev, action)), []);
  return [state, dispatch];
}

export function useEffect(setup, deps) {
  const inst = __currentInst;
  if (!inst) throw new Error('useEffect must be called inside a component render');
  const idx = __hookIndex++;
  const prev = inst.hooks[idx];
  if (!prev) {
    const entry = { setup, deps, cleanup: null };
    inst.hooks.push(entry);
    inst.pendingEffects.push(entry);
  } else if (deps === undefined || !__isEqualDeps(prev.deps, deps)) {
    prev.setup = setup;
    prev.deps = deps;
    inst.pendingEffects.push(prev);
  }
}

export function h(type, props, ...children) {
  const p = props ? Object.assign({}, props) : {};
  if (children.length > 0) {
    p.children = children.length === 1 ? children[0] : children;
  }
  if (type === Fragment) {
    return { __fragment: true, children: p.children };
  }
  if (typeof type === 'function') {
    return { type, props: p };
  }
  const k = p.k != null ? String(p.k) : (p.key != null ? String(p.key) : undefined);
  return { t: String(type), k, p, c: p.children };
}

export function jsx(type, props, key) {
  const p = props ? Object.assign({}, props) : {};
  if (key !== undefined && p.k === undefined) p.k = String(key);
  if (type === Fragment) {
    return { __fragment: true, children: p.children };
  }
  if (typeof type === 'function') {
    return { type, props: p };
  }
  const k = p.k != null ? String(p.k) : (p.key != null ? String(p.key) : undefined);
  return { t: String(type), k, p, c: p.children };
}

export const jsxs = jsx;
export const jsxDEV = jsx;

function __makeFactory(name) {
  return function Component(props) {
    return jsx(name, props || {});
  };
}

export const Column = __makeFactory('Column');
export const Row = __makeFactory('Row');
export const Box = __makeFactory('Box');
export const Stack = __makeFactory('Stack');
export const Split = __makeFactory('Split');
export function Popover(props) {
  const { trigger, ...p } = props || {};
  if (trigger != null) {
    const children = p.children;
    p.children = [trigger, ...(Array.isArray(children) ? children : children != null ? [children] : [])];
  }
  return jsx('Popover', p);
}
export const ScrollArea = __makeFactory('ScrollArea');
export const Marquee = __makeFactory('Marquee');
export const Grid = __makeFactory('Grid');
export const Text = __makeFactory('Text');
export const RichText = __makeFactory('RichText');
export const Link = __makeFactory('Link');
export const Chart = __makeFactory('Chart');
export const SVG = __makeFactory('SVG');
export const Markdown = __makeFactory('Markdown');
export const CodeBlock = __makeFactory('CodeBlock');
export const Button = __makeFactory('Button');
export const IconButton = __makeFactory('IconButton');
export const DropdownMenu = __makeFactory('DropdownMenu');
export const Input = __makeFactory('Input');
export const Textarea = __makeFactory('Textarea');
export const Switch = __makeFactory('Switch');
export const Checkbox = __makeFactory('Checkbox');
export const Select = __makeFactory('Select');
export const NumberInput = __makeFactory('NumberInput');
export const Slider = __makeFactory('Slider');
export const RangeSlider = __makeFactory('RangeSlider');
export const Segmented = __makeFactory('Segmented');
export const RadioGroup = __makeFactory('RadioGroup');
export const DateInput = __makeFactory('DateInput');
export const ColorPicker = __makeFactory('ColorPicker');
export const Combobox = __makeFactory('Combobox');
export const Modal = __makeFactory('Modal');
export const Tabs = __makeFactory('Tabs');
export const Badge = __makeFactory('Badge');
export const Card = __makeFactory('Card');
export const Collapsible = __makeFactory('Collapsible');
export const Progress = __makeFactory('Progress');
export const Image = __makeFactory('Image');
export const Avatar = __makeFactory('Avatar');
export const Empty = __makeFactory('Empty');
export const Skeleton = __makeFactory('Skeleton');
export const Tooltip = __makeFactory('Tooltip');
export function Table(props) {
  const p = props ? Object.assign({}, props) : {};
  const rawCols = Array.isArray(p.columns) ? p.columns : [];
  const rawRows = Array.isArray(p.rows) ? p.rows : [];
  let hasCustomRender = false;
  const renderers = [];
  const cleanCols = rawCols.map((col) => {
    if (col && typeof col === 'object' && typeof col.render === 'function') {
      hasCustomRender = true;
      const { render, ...rest } = col;
      renderers.push({ key: String(col.key != null ? col.key : ''), render });
      return rest;
    }
    return col;
  });
  if (hasCustomRender) {
    p.columns = cleanCols;
    const cellChildren = [];
    for (let r = 0; r < rawRows.length; r++) {
      const row = rawRows[r] && typeof rawRows[r] === 'object' ? rawRows[r] : {};
      for (let c = 0; c < renderers.length; c++) {
        const { key: colKey, render } = renderers[c];
        const cellKey = `cell:${r}:${colKey}`;
        const rendered = render(row[colKey], row, r);
        const slot = { t: 'Box', k: cellKey, p: { __cellSlot: true } };
        if (rendered != null && rendered !== false && rendered !== true) {
          slot.c = [rendered];
        }
        cellChildren.push(slot);
      }
    }
    p.children = cellChildren;
  }
  return jsx('Table', p);
}
export const Divider = __makeFactory('Divider');
export const Spacer = __makeFactory('Spacer');
export const Icon = __makeFactory('Icon');
export const NativeSlot = __makeFactory('NativeSlot');

// HeroBanner 是基于底层原语（Stack / Box / Column / Row / Image / Text / Icon / NativeSlot）组合而成的 SDK 模板组件，
// 宿主 Go 渲染器不感知 HeroBanner，任何插件也可以直接使用底层原语自由定制自己的头图布局。
export function HeroBanner(props) {
  const p = props || {};
  // 明暗自适应颜色：浅色主题下头图用偏白的融出遮罩与深色文字，深色主题保持深色遮罩与白色文字
  const ad = (light, dark) => ({ light, dark });
  const key = p.k != null ? String(p.k) : 'hero';
  const rawH = Number(p.height);
  const bannerH = Number.isFinite(rawH) && rawH >= 280 ? Math.min(760, rawH) : 560;
  const rawMaxW = Number(p.contentMaxWidth);
  const contentMaxW = Number.isFinite(rawMaxW) && rawMaxW > 0 ? rawMaxW : 1200;
  const rawCoverW = Number(p.coverWidth);
  const coverW = Number.isFinite(rawCoverW) && rawCoverW > 0 ? rawCoverW : 196;
  const rawToolbarW = Number(p.toolbarMaxWidth);
  const toolbarMaxW = Number.isFinite(rawToolbarW) && rawToolbarW > 0
    ? rawToolbarW
    : Math.max(360, contentMaxW - coverW - 40);

  let bannerSrc = p.banner ? String(p.banner).trim() : '';
  let fallbackBannerSrc = p.fallbackBanner ? String(p.fallbackBanner).trim() : '';
  if (!bannerSrc && fallbackBannerSrc) {
    bannerSrc = fallbackBannerSrc;
    fallbackBannerSrc = '';
  }
  const logoSrc = p.logo ? String(p.logo).trim() : '';
  const title = p.title ? String(p.title) : '';
  const subtitle = p.subtitle ? String(p.subtitle) : '';
  const blurVal = typeof p.blur === 'number' ? p.blur : (p.blur ? 20 : 0);
  const backSlot = p.backSlot ? String(p.backSlot) : '';
  const coverSlot = p.coverSlot ? String(p.coverSlot) : '';
  const toolbarSlot = p.toolbarSlot ? String(p.toolbarSlot) : '';
  const onPrev = typeof p.onPrev === 'function' ? p.onPrev : undefined;
  const onNext = typeof p.onNext === 'function' ? p.onNext : undefined;

  const [loadedLogo, setLoadedLogo] = useState('');
  const hasLogo = Boolean(logoSrc && loadedLogo === logoSrc);

  const pager = p.pager && typeof p.pager === 'object' ? p.pager : null;
  const pagerTotal = pager ? Math.max(0, Number(pager.total) || 0) : 0;
  const pagerCurrent = pager ? Math.max(1, Math.min(pagerTotal || 1, Number(pager.current) || 1)) : 1;
  const hasPager = Boolean((onPrev || onNext) && (pagerTotal === 0 || pagerTotal > 1));

  const metaItems = [];
  if (Array.isArray(p.meta)) {
    for (let i = 0; i < p.meta.length; i++) {
      const item = p.meta[i];
      if (item && typeof item === 'object') {
        const text = item.text != null ? String(item.text).trim() : '';
        if (text) metaItems.push({ icon: item.icon ? String(item.icon) : '', text });
      } else if (item != null) {
        const text = String(item).trim();
        if (text) metaItems.push({ icon: '', text });
      }
    }
  } else if (typeof p.meta === 'string' && p.meta.trim()) {
    metaItems.push({ icon: '', text: p.meta.trim() });
  }

  const rating = p.rating && typeof p.rating === 'object' ? p.rating : null;
  const ratingScore = rating ? Number(rating.score) || 0 : 0;
  const ratingTotal = rating ? Number(rating.total) || 0 : 0;
  const ratingPlayed = rating ? Number(rating.played) || 0 : 0;

  // safeTop：宿主隐藏顶栏时窗口顶部被拖动区 / 窗口按钮占用的高度，左上角返回胶囊整体下移避让
  const rawSafeTop = Number(p.safeTop);
  const safeTop = Number.isFinite(rawSafeTop) && rawSafeTop > 0 ? rawSafeTop : 0;
  const padTop = 20 + safeTop;
  const padX = 32;
  const padBottom = 28;
  const innerMinH = Math.max(0, bannerH - padTop - padBottom);

  const leftChildren = [];
  if (logoSrc) {
    leftChildren.push(
      jsx(Image, {
        k: key + '-logo',
        src: logoSrc,
        maxWidth: 460,
        maxHeight: 132,
        fit: 'contain',
        transparent: true,
        hideWhenEmpty: true,
        onLoad: () => setLoadedLogo(logoSrc),
        onError: () => { if (loadedLogo === logoSrc) setLoadedLogo(''); },
      })
    );
  }

  if (hasLogo) {
    const subLine = subtitle && subtitle !== title ? (title ? title + '  ·  ' + subtitle : subtitle) : title;
    if (subLine) {
      leftChildren.push(
        jsx(Text, { text: subLine, size: 'base', weight: 'medium', color: ad('text', 'white@0.86'), selectable: true })
      );
    }
  } else {
    if (title) {
      leftChildren.push(
        jsx(Text, { text: title, size: 34, lineHeight: 42, weight: 'bold', color: ad('textStrong', 'white'), selectable: true })
      );
    }
    if (subtitle && subtitle !== title) {
      leftChildren.push(
        jsx(Text, { text: subtitle, size: 'sm', weight: 'normal', color: ad('textMuted', 'white@0.80'), selectable: true })
      );
    }
  }

  if (metaItems.length > 0) {
    leftChildren.push(
      jsx(Row, {
        wrap: true,
        gap: 16,
        align: 'center',
        children: metaItems.map((item, idx) =>
          jsx(Row, {
            k: key + '-meta-' + idx,
            gap: 5,
            align: 'center',
            children: [
              item.icon ? jsx(Icon, { name: item.icon, fallback: '', size: 14, color: ad('textMuted', 'white@0.72') }) : null,
              jsx(Text, { text: item.text, size: 'xs', weight: 'normal', color: ad('text', 'white@0.90'), wrap: false }),
            ],
          })
        ),
      })
    );
  }

  if (ratingScore > 0) {
    const stars = ratingScore / 2;
    const starNodes = [];
    for (let i = 1; i <= 5; i++) {
      let iconName = 'star-outline';
      let col = ad('textFaint', 'white@0.35');
      if (stars >= i - 0.25) {
        iconName = 'star';
        col = 'warning400';
      } else if (stars >= i - 0.75) {
        iconName = 'star-half-full';
        col = 'warning400';
      }
      starNodes.push(jsx(Icon, { k: key + '-star-' + i, name: iconName, fallback: 'star-outline', size: 16, color: col }));
    }
    const statParts = [];
    if (ratingTotal > 0) statParts.push(ratingTotal + ' 人评分');
    if (ratingPlayed > 0) statParts.push(ratingPlayed + ' 人玩过');

    leftChildren.push(
      jsx(Row, {
        k: key + '-rating',
        gap: 12,
        align: 'center',
        marginY: 2,
        children: [
          jsx(Text, { text: ratingScore.toFixed(1), size: 34, lineHeight: 38, weight: 'bold', color: ad('textStrong', 'white'), wrap: false }),
          jsx(Column, {
            gap: 2,
            children: [
              jsx(Row, { gap: 2, align: 'center', children: starNodes }),
              statParts.length > 0
                ? jsx(Text, { text: statParts.join('   '), size: 'xs', weight: 'normal', color: ad('textMuted', 'white@0.75'), wrap: false })
                : null,
            ],
          }),
        ],
      })
    );
  }

  if (toolbarSlot) {
    leftChildren.push(
      jsx(Box, {
        k: key + '-toolbar-inline',
        width: 'full',
        marginTop: 6,
        children: jsx(NativeSlot, { name: toolbarSlot, maxWidth: toolbarMaxW }),
      })
    );
  }

  let rightCol = null;
  if (coverSlot || hasPager) {
    const rightChildren = [];
    if (coverSlot) {
      rightChildren.push(
        jsx(Box, {
          k: key + '-cover-frame',
          shrink: 0,
          radius: 10,
          clip: true,
          shadow: { x: 0, y: 14, blur: 32, spread: 0, color: ad('black@0.18', 'black@0.45') },
          border: true,
          borderColor: ad('black@0.06', 'white@0.18'),
          children: jsx(NativeSlot, { name: coverSlot, width: coverW }),
        })
      );
    }
    if (hasPager) {
      rightChildren.push(
        jsx(Row, {
          k: key + '-pager',
          shrink: 0,
          align: 'center',
          gap: 2,
          padding: 3,
          radius: 'full',
          background: ad('white@0.72', 'black@0.42'),
          border: true,
          borderColor: ad('black@0.08', 'white@0.16'),
          children: [
            jsx(Box, {
              k: key + '-pager-prev',
              width: 28,
              height: 28,
              radius: 'full',
              align: 'center',
              justify: 'center',
              hoverBackground: ad('black@0.06', 'white@0.18'),
              label: '上一张头图',
              disabled: !onPrev,
              onPress: onPrev,
              children: jsx(Icon, { name: 'chevron-left', fallback: '', size: 18, color: onPrev ? ad('textStrong', 'white@0.92') : ad('textFaint', 'white@0.32') }),
            }),
            pagerTotal > 0
              ? jsx(Text, {
                  text: pagerCurrent + ' / ' + pagerTotal,
                  size: 'xs',
                  weight: 'medium',
                  color: ad('text', 'white@0.84'),
                  wrap: false,
                  marginX: 6,
                })
              : null,
            jsx(Box, {
              k: key + '-pager-next',
              width: 28,
              height: 28,
              radius: 'full',
              align: 'center',
              justify: 'center',
              hoverBackground: ad('black@0.06', 'white@0.18'),
              label: '下一张头图',
              disabled: !onNext,
              onPress: onNext,
              children: jsx(Icon, { name: 'chevron-right', fallback: '', size: 18, color: onNext ? ad('textStrong', 'white@0.92') : ad('textFaint', 'white@0.32') }),
            }),
          ],
        })
      );
    }
    rightCol = jsx(Column, {
      k: key + '-right-col',
      shrink: 0,
      align: 'end',
      gap: 12,
      children: rightChildren,
    });
  }

  const extraRow = p.children != null
    ? jsx(Row, {
        k: key + '-extra',
        width: 'full',
        wrap: true,
        gap: 10,
        align: 'center',
        marginTop: 4,
        children: p.children,
      })
    : null;

  return jsx(Stack, {
    k: key,
    width: 'full',
    minHeight: bannerH,
    clip: true,
    label: p.label,
    gradient: {
      angle: 135,
      stops: [
        { color: ad('chipBg', 'brand800'), at: 0 },
        { color: 'fadeBg', at: 1 },
      ],
    },
    children: [
      bannerSrc
        ? jsx(Image, {
            k: key + '-bg',
            src: bannerSrc,
            fallbackSrc: fallbackBannerSrc,
            position: 'absolute',
            inset: 0,
            zIndex: -3,
            pointerEvents: 'none',
            fit: 'cover',
            transparent: true,
            blur: blurVal,
          })
        : null,
      jsx(Box, {
        k: key + '-scrim-h',
        position: 'absolute',
        inset: 0,
        zIndex: -2,
        pointerEvents: 'none',
        gradient: {
          angle: 90,
          stops: [
            { color: ad('fadeBg@0.90', 'scrim@0.84'), at: 0 },
            { color: ad('fadeBg@0.66', 'scrim@0.56'), at: 0.42 },
            { color: ad('fadeBg@0.16', 'scrim@0.18'), at: 0.76 },
            { color: ad('fadeBg@0.02', 'scrim@0.06'), at: 1 },
          ],
        },
      }),
      jsx(Box, {
        k: key + '-scrim-v',
        position: 'absolute',
        inset: 0,
        zIndex: -1,
        pointerEvents: 'none',
        gradient: {
          angle: 180,
          stops: [
            { color: ad('fadeBg@0.28', 'black@0.24'), at: 0 },
            { color: ad('fadeBg@0.04', 'black@0.04'), at: 0.24 },
            { color: ad('fadeBg@0.10', 'black@0.12'), at: 0.48 },
            { color: 'fadeBg@0.56', at: 0.72 },
            { color: ad('fadeBg@0.88', 'fadeBg@0.92'), at: 0.91 },
            { color: 'fadeBg', at: 1 },
          ],
        },
      }),
      jsx(Column, {
        k: key + '-fg',
        width: 'full',
        minHeight: bannerH,
        paddingTop: padTop,
        paddingRight: padX,
        paddingBottom: padBottom,
        paddingLeft: padX,
        children: jsx(Column, {
          k: key + '-inner',
          width: 'full',
          maxWidth: contentMaxW,
          centerX: true,
          minHeight: innerMinH,
          gap: 28,
          justify: backSlot ? 'space-between' : 'end',
          children: [
            backSlot
              ? jsx(Box, {
                  k: key + '-back-pill',
                  alignSelf: 'start',
                  paddingTop: 4,
                  paddingRight: 12,
                  paddingBottom: 4,
                  paddingLeft: 8,
                  radius: 'full',
                  background: { light: 'white@0.78', dark: 'black@0.36' },
                  border: true,
                  borderColor: { light: 'white@0.45', dark: 'white@0.14' },
                  children: jsx(NativeSlot, { name: backSlot }),
                })
              : null,
            jsx(Column, {
              width: 'full',
              gap: 16,
              children: [
                jsx(Row, {
                  width: 'full',
                  gap: 32,
                  align: 'end',
                  children: [
                    jsx(Column, {
                      grow: 1,
                      basis: 0,
                      minWidth: 0,
                      gap: 10,
                      children: leftChildren,
                    }),
                    rightCol,
                  ],
                }),
                extraRow,
              ],
            }),
          ],
        }),
      }),
    ],
  });
}

function __resolveSpacing(v) {
  if (typeof v === 'number' && Number.isFinite(v) && v > 0) return v;
  switch (v) {
    case 'xs': return 4;
    case 'sm': return 8;
    case 'md': return 12;
    case 'lg': return 16;
    case 'xl': return 24;
    default: return 0;
  }
}

// 仅传递滚动容器的布局属性，避免将 items 等列表数据序列化到节点中。
function __virtualScrollProps(p) {
  return {
    width: p.width, height: p.height,
    minWidth: p.minWidth, maxWidth: p.maxWidth, minHeight: p.minHeight, maxHeight: p.maxHeight,
    aspectRatio: p.aspectRatio, grow: p.grow, shrink: p.shrink, basis: p.basis, alignSelf: p.alignSelf,
    margin: p.margin, marginX: p.marginX, marginY: p.marginY, centerX: p.centerX,
    marginTop: p.marginTop, marginRight: p.marginRight, marginBottom: p.marginBottom, marginLeft: p.marginLeft,
    padding: p.padding, paddingX: p.paddingX, paddingY: p.paddingY,
    paddingTop: p.paddingTop, paddingRight: p.paddingRight, paddingBottom: p.paddingBottom, paddingLeft: p.paddingLeft,
  };
}

// VirtualList 基于 ScrollArea.onViewportChange 与绝对定位占位容器，仅将视口附近（含 overscan）
// 的列表项序列化进描述树，视口外的节点与图片不会构建或解码，可支撑数千项长列表。
export function VirtualList(props) {
  const p = props || {};
  const key = p.k != null ? String(p.k) : 'vlist';
  const items = Array.isArray(p.items) ? p.items : [];
  const itemHeight = Math.max(1, Number(p.itemHeight) || 48);
  const gap = Math.max(0, Number(p.gap) || 0);
  const overscan = p.overscan != null && Number.isFinite(Number(p.overscan))
    ? Math.max(0, Math.floor(Number(p.overscan)))
    : 3;
  const headerHeight = Math.max(0, Number(p.headerHeight) || 0);
  const initialH = Math.max(100, Number(p.initialViewportHeight) || (Number(p.height) > 0 ? Number(p.height) : 600));
  const rowStride = itemHeight + gap;

  const [vp, setVp] = useState(() => ({ scrollTop: 0, viewportHeight: initialH, viewportWidth: 0 }));

  const totalHeight = items.length > 0 ? Math.max(0, items.length * rowStride - gap) : 0;
  const padTop = __resolveSpacing(p.paddingTop ?? p.paddingY ?? p.padding);
  const effectiveScroll = Math.max(0, (Number(vp.scrollTop) || 0) - headerHeight - padTop);
  const viewH = Math.max(itemHeight, Number(vp.viewportHeight) || initialH);
  const first = items.length > 0 ? Math.max(0, Math.floor(effectiveScroll / rowStride) - overscan) : 0;
  const last = items.length > 0 ? Math.min(items.length - 1, Math.ceil((effectiveScroll + viewH) / rowStride) + overscan) : -1;

  useEffect(() => {
    if (typeof p.onRangeChange === 'function' && last >= first) {
      p.onRangeChange({ start: first, end: last });
    }
  }, [first, last]);

  const visibleNodes = [];
  if (typeof p.renderItem === 'function' && last >= first) {
    for (let i = first; i <= last; i++) {
      const item = items[i];
      const itemKey = typeof p.keyExtractor === 'function' ? String(p.keyExtractor(item, i)) : (key + '-i' + i);
      visibleNodes.push(
        jsx(Box, {
          k: itemKey,
          position: 'absolute',
          top: i * rowStride,
          left: 0,
          right: 0,
          height: itemHeight,
          children: p.renderItem(item, i),
        })
      );
    }
  }

  const scrollChildren = [];
  if (p.header != null) scrollChildren.push(p.header);
  if (items.length === 0) {
    if (p.empty != null) scrollChildren.push(p.empty);
  } else {
    scrollChildren.push(
      jsx(Box, {
        k: key + '-canvas',
        width: 'full',
        height: totalHeight,
        children: visibleNodes,
      })
    );
  }

  return jsx(ScrollArea, {
    k: key,
    ...__virtualScrollProps(p),
    viewportStep: Math.max(16, Math.floor(rowStride / 2)),
    onViewportChange: (next) => {
      if (!next) return;
      setVp((prev) => {
        if (prev.scrollTop === next.scrollTop && prev.viewportHeight === next.viewportHeight && prev.viewportWidth === next.viewportWidth) {
          return prev;
        }
        return { scrollTop: next.scrollTop, viewportHeight: next.viewportHeight, viewportWidth: next.viewportWidth };
      });
    },
    onReachBottom: p.onReachBottom,
    children: scrollChildren,
  });
}

// VirtualGrid 基于 ScrollArea.onViewportChange 实现自适应列数虚拟网格，仅渲染可见行（含 overscan）。
export function VirtualGrid(props) {
  const p = props || {};
  const key = p.k != null ? String(p.k) : 'vgrid';
  const items = Array.isArray(p.items) ? p.items : [];
  const gap = p.gap ?? 12;
  const gapX = __resolveSpacing(p.gapX ?? gap);
  const gapY = __resolveSpacing(p.gapY ?? gap);
  const minColWidth = Math.max(40, Number(p.minColWidth) || 220);
  const overscan = p.overscan != null && Number.isFinite(Number(p.overscan))
    ? Math.max(0, Math.floor(Number(p.overscan)))
    : 2;
  const headerHeight = Math.max(0, Number(p.headerHeight) || 0);
  const initialW = Math.max(120, Number(p.initialViewportWidth) || 960);
  const initialH = Math.max(100, Number(p.initialViewportHeight) || (Number(p.height) > 0 ? Number(p.height) : 600));

  const [vp, setVp] = useState(() => ({ scrollTop: 0, viewportHeight: initialH, viewportWidth: initialW }));

  const padX = p.paddingX ?? p.padding;
  const padLeft = __resolveSpacing(p.paddingLeft ?? padX);
  const padRight = __resolveSpacing(p.paddingRight ?? padX);
  const rawW = Number(vp.viewportWidth) > 0 ? Number(vp.viewportWidth) : initialW;
  const innerW = Math.max(1, rawW - padLeft - padRight);
  const fixedCols = Math.floor(Number(p.cols) || 0);
  const cols = fixedCols > 0 ? fixedCols : Math.max(1, Math.floor((innerW + gapX) / (minColWidth + gapX)));
  const colWidth = Math.max(1, (innerW - gapX * (cols - 1)) / cols);
  const rawItemH = typeof p.itemHeight === 'function' ? Number(p.itemHeight(colWidth)) : Number(p.itemHeight);
  const itemHeight = Math.max(1, Number.isFinite(rawItemH) && rawItemH > 0 ? rawItemH : 240);
  const rowStride = itemHeight + gapY;

  const rowCount = Math.ceil(items.length / cols);
  const totalHeight = rowCount > 0 ? Math.max(0, rowCount * rowStride - gapY) : 0;
  const padTop = __resolveSpacing(p.paddingTop ?? p.paddingY ?? p.padding);
  const effectiveScroll = Math.max(0, (Number(vp.scrollTop) || 0) - headerHeight - padTop);
  const viewH = Math.max(itemHeight, Number(vp.viewportHeight) || initialH);
  const firstRow = rowCount > 0 ? Math.max(0, Math.floor(effectiveScroll / rowStride) - overscan) : 0;
  const lastRow = rowCount > 0 ? Math.min(rowCount - 1, Math.ceil((effectiveScroll + viewH) / rowStride) + overscan) : -1;
  const firstIdx = items.length > 0 && lastRow >= firstRow ? firstRow * cols : 0;
  const lastIdx = items.length > 0 && lastRow >= firstRow ? Math.min(items.length - 1, (lastRow + 1) * cols - 1) : -1;

  useEffect(() => {
    if (typeof p.onRangeChange === 'function' && lastIdx >= firstIdx) {
      p.onRangeChange({ start: firstIdx, end: lastIdx });
    }
  }, [firstIdx, lastIdx]);

  const rowNodes = [];
  if (typeof p.renderItem === 'function' && lastRow >= firstRow) {
    const meta = { colWidth, cols };
    for (let r = firstRow; r <= lastRow; r++) {
      const cells = [];
      const rowStart = r * cols;
      for (let col = 0; col < cols; col++) {
        const idx = rowStart + col;
        if (idx < items.length) {
          const item = items[idx];
          const cellKey = typeof p.keyExtractor === 'function' ? String(p.keyExtractor(item, idx)) : (key + '-c' + idx);
          cells.push(
            jsx(Column, {
              k: cellKey,
              grow: 1,
              basis: 0,
              minWidth: 0,
              height: itemHeight,
              children: p.renderItem(item, idx, meta),
            })
          );
        } else {
          cells.push(jsx(Box, { k: key + '-pad-' + r + '-' + col, grow: 1, basis: 0 }));
        }
      }
      rowNodes.push(
        jsx(Row, {
          k: key + '-r' + r,
          position: 'absolute',
          top: r * rowStride,
          left: 0,
          right: 0,
          height: itemHeight,
          gap: gapX,
          align: 'stretch',
          children: cells,
        })
      );
    }
  }

  const scrollChildren = [];
  if (p.header != null) scrollChildren.push(p.header);
  if (items.length === 0) {
    if (p.empty != null) scrollChildren.push(p.empty);
  } else {
    scrollChildren.push(
      jsx(Box, {
        k: key + '-canvas',
        width: 'full',
        height: totalHeight,
        children: rowNodes,
      })
    );
  }

  return jsx(ScrollArea, {
    k: key,
    ...__virtualScrollProps(p),
    viewportStep: Math.max(16, Math.floor(rowStride / 2)),
    onViewportChange: (next) => {
      if (!next) return;
      setVp((prev) => {
        if (prev.scrollTop === next.scrollTop && prev.viewportHeight === next.viewportHeight && prev.viewportWidth === next.viewportWidth) {
          return prev;
        }
        return { scrollTop: next.scrollTop, viewportHeight: next.viewportHeight, viewportWidth: next.viewportWidth };
      });
    },
    onReachBottom: p.onReachBottom,
    children: scrollChildren,
  });
}

export function defineThemePreset(preset) {
  return preset;
}

export function createPagination(fetcher, options) {
  const pageSize = (options && options.pageSize) || 24;
  return function usePagination(queryKey) {
    const [items, setItems] = useState([]);
    const [page, setPage] = useState(1);
    const [loading, setLoading] = useState(false);
    const [hasMore, setHasMore] = useState(true);
    const [error, setError] = useState(null);

    const load = async (targetPage, reset) => {
      setLoading(true);
      setError(null);
      try {
        const res = await fetcher({ page: targetPage, pageSize, query: queryKey });
        const list = Array.isArray(res) ? res : (res && Array.isArray(res.items) ? res.items : []);
        const more = Array.isArray(res) ? list.length >= pageSize : Boolean(res && res.hasMore);
        setItems((prev) => (reset ? list : prev.concat(list)));
        setPage(targetPage);
        setHasMore(more);
      } catch (e) {
        setError(e && e.message ? e.message : String(e));
      } finally {
        setLoading(false);
      }
    };

    useEffect(() => {
      load(1, true);
    }, [queryKey]);

    return {
      items,
      page,
      loading,
      hasMore,
      error,
      loadMore: () => { if (!loading && hasMore) return load(page + 1, false); },
      refresh: () => load(1, true),
    };
  };
}

export function createAIChatStore(ctx, options) {
  const opts = options || {};
  let messages = [];
  let streaming = false;
  let abortFn = null;
  const listeners = new Set();
  const notify = () => { for (const fn of listeners) fn(); };

  return {
    getState() { return { messages: messages.slice(), streaming }; },
    subscribe(fn) { listeners.add(fn); return () => listeners.delete(fn); },
    clear() {
      if (abortFn) { abortFn(); abortFn = null; }
      messages = [];
      streaming = false;
      notify();
    },
    abort() {
      if (abortFn) { abortFn(); abortFn = null; }
      streaming = false;
      notify();
    },
    send(content) {
      if (!content || streaming) return;
      messages = messages.concat([
        { role: 'user', content: String(content) },
        { role: 'assistant', content: '', toolCalls: [] },
      ]);
      streaming = true;
      notify();
      const req = {
        system: opts.system || '',
        messages: messages.slice(0, -1).map((m) => ({ role: m.role, content: m.content })),
        tools: opts.tools || [],
        model: opts.model,
        baseUrl: opts.baseUrl,
        apiKey: opts.apiKey,
      };
      abortFn = ctx.ai.stream(req, {
        onDelta(text) {
          const last = messages[messages.length - 1];
          if (last && last.role === 'assistant') {
            last.content += text;
            notify();
          }
        },
        async onToolCall(call) {
          const last = messages[messages.length - 1];
          const tc = Object.assign({ status: 'running' }, call);
          if (last && last.role === 'assistant') {
            last.toolCalls = (last.toolCalls || []).concat([tc]);
            notify();
          }
          let result = '';
          try {
            if (typeof opts.onToolCall === 'function') {
              const out = await opts.onToolCall(call);
              result = typeof out === 'string' ? out : JSON.stringify(out);
            }
            tc.status = 'done';
            tc.result = result;
          } catch (err) {
            tc.status = 'error';
            tc.result = err && err.message ? err.message : String(err);
            result = tc.result;
          }
          notify();
          return result;
        },
        onDone() {
          streaming = false;
          abortFn = null;
          notify();
        },
        onError(err) {
          streaming = false;
          abortFn = null;
          if (typeof opts.onError === 'function') opts.onError(err);
          notify();
        },
      });
    },
  };
}

// 供宿主 Go 运行时调用的内部桥接函数
globalThis.__lunabox_ui_mount = function(instanceId, renderFn, propsJson) {
  if (__instances.has(instanceId)) {
    globalThis.__lunabox_ui_unmount(instanceId);
  }
  const props = propsJson ? JSON.parse(propsJson) : {};
  const inst = {
    id: instanceId,
    renderFn,
    props,
    hooks: [],
    contextStack: [],
    inBoundary: false,
    pendingEffects: [],
    handlers: new Map(),
    version: 0,
    scheduled: false,
    disposed: false,
  };
  __instances.set(instanceId, inst);
  __renderInstance(inst);
};

// props 变化时原地重渲染，保留 hook 状态；实例不存在（例如插件重载后）时按新实例挂载。
globalThis.__lunabox_ui_update = function(instanceId, renderFn, propsJson) {
  const inst = __instances.get(instanceId);
  if (!inst || inst.disposed) {
    globalThis.__lunabox_ui_mount(instanceId, renderFn, propsJson);
    return;
  }
  inst.props = propsJson ? JSON.parse(propsJson) : {};
  __renderInstance(inst);
};

globalThis.__lunabox_ui_unmount = function(instanceId) {
  const inst = __instances.get(instanceId);
  if (!inst) return;
  inst.disposed = true;
  __instances.delete(instanceId);
  __cleanupHooks(inst.hooks);
  inst.handlers.clear();
};

function __cleanupHooks(hooks) {
  for (let i = hooks.length - 1; i >= 0; i--) {
    const h = hooks[i];
    if (h && typeof h.cleanup === 'function') {
      try { h.cleanup(); } catch (e) { console.error(e); }
    }
  }
  hooks.length = 0;
}

globalThis.__lunabox_ui_dispatch = function(instanceId, version, handlerId, payloadJson) {
  const inst = __instances.get(instanceId);
  if (!inst || inst.disposed) return;
  if (version && inst.version !== version) return;
  const fn = inst.handlers.get(handlerId);
  if (typeof fn !== 'function') return;
  const payload = payloadJson ? JSON.parse(payloadJson) : undefined;
  try {
    const res = payload !== undefined ? fn(payload) : fn();
    if (res && typeof res.catch === 'function') {
      res.catch((err) => console.error(err));
    }
  } catch (err) {
    console.error(err);
  }
};
