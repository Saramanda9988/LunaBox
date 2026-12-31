# Native components

Run `lunabox-plugin list components` to find a primitive. `info Column` includes inherited layout fields. `info Image` resolves the layout fields it accepts. Check the specific component before attaching a layout property. Wrap controls in a `Box` or `Row` when they lack a desired property.

## Compose a view

Use `Column` for vertical layout, `Row` for horizontal layout, `Grid` for track-based layouts (`columns`, `rowTracks`, `colSpan`, `rowSpan`, `colStart`, `rowStart`, `justifySelf`), `Split` for resizable two-pane views and `Box` for containers or layered overlays. `Stack` (use `Box`) and `Card` (use `Column` or `Box` with `surface="card"`) are deprecated. Spacing tokens follow the host scale. Numeric layout values use device-independent pixels. Constrain a `ScrollArea` through its parent and give it `grow={1}` for the remaining height; `ScrollArea` also supports horizontal or two-axis scrolling, snap alignment and `onViewportChange`.

Use `<Text text={value} />` and `<Button label={caption} onPress={action} />`. For richer display, inspect `RichText`, `Link`, `Chart`, `SVG`, `Marquee` and `Table`. Use `tone`, `surface` and named colors to follow light, dark and glass modes. Find icons with `lunabox-plugin search timer` or `list icons`. Only the bundled subset of MDI names is available. A manifest icon for the marketplace has separate file requirements.

## Interaction, motion and drag-and-drop

Inspect `info LayoutProps`, `info TransitionConfig` and `demo layout-and-hooks` for layout and motion details. Nodes support `position="sticky"`, static transforms (`translateX`, `translateY`, `scale`, `rotate`, `transformOrigin`), `hidden` / `invisible`, `cursor`, `hover`, `groupHover`, `onHoverChange`, declarative state `transition`, enter/exit motion (`enter`, `exit`, `childExit`) and shared `layoutId` animations. Give animated children stable keys.

Handle external file drops with `onDropFiles`, `onFileDragOver` and `fileDragOver`. Handle in-window drag-and-drop within the same plugin instance with `dragData`, `dropAccept`, `onDrop`, `onDragOverChange` and `dragOver`.

## Input and dialogs

Give repeated SDK primitives a persistent TSX `key` based on record identity. Function calls can use `k`. Keys identify the host's input buffers. Changing one resets the field. For a custom component, pass the record ID as a normal prop and apply the key to the SDK primitive it returns. A key on the custom function itself can produce TS2322 and does not reset its hooks.

`Input` and `Textarea` debounce changes. For a save button that must see the most recent keystroke, give the field a key and include it in the button's `inputKeys`. Read the keyed text from the `onPress` argument. See `lunabox-plugin demo game-detail`. Native-styled form controls also include `Slider`, `RangeSlider`, `Segmented`, `RadioGroup`, `DateInput`, `ColorPicker` and `Combobox`.

Use `ctx.ui.confirm` for decisions, `ctx.ui.select` for single-choice prompts, `ctx.ui.prompt` for text input and `ctx.ui.openFile` / `openDirectory` / `saveFile` for native file dialogs. For a custom dialog, use the standalone `Modal` component (`open`, `onClose`) rather than the deprecated `Box` `modal` and `onClose` props; Escape and a backdrop press both invoke `onClose`. Use `DropdownMenu` or `Popover` for contextual menus and floating panels (`LayoutProps.onContextMenu` has been removed).

## Keep the tree small

A description tree allows 2,000 nodes, depth 64 and 64 KiB per string. Use `VirtualList` and `VirtualGrid` for large lists or grids so only visible items and images remain mounted, or combine pagination with a bounded window of visible messages. Prefer `Markdown` with `streaming` for partial replies and `CodeBlock` for source text. Avoid rebuilding a long list for every incoming token. Wrap fragile subtrees in `ErrorBoundary` with `fallback` and `resetKeys` to isolate render errors.

## Game artwork

Check `demo game.detail.hero`, `info NativeSlot` and `info game.detail.hero` together. `HeroBanner` is deprecated; compose custom hero sections from `Box`, `Column`, `Row`, `Image` (including `objectPosition`), `Text`, `Icon` and `NativeSlot`. A custom hero can reuse the native back button, cover, launch toolbar, tags and summary through the regions the host exposes. Forward `safeTop` to the hero and respect `blurNsfw` when displaying art. Use `fallbackSrc` and a size constraint when remote artwork may be missing.
