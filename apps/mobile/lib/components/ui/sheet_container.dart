import 'package:flutter/physics.dart';
import 'package:flutter/widgets.dart';
import 'package:forui/forui.dart';

// HeroUI Native (@gorhom/bottom-sheet) exponential-out easing and spring snap.
const _sheetEnterCurve = Cubic(0.16, 1.0, 0.3, 1.0);
const _sheetExitCurve = Cubic(0.4, 0.0, 1.0, 1.0);
const _sheetSnapSpring = SpringDescription(
  mass: 1.0,
  stiffness: 420.0,
  damping: 38.0,
);

/// Displays a bottom sheet using a lightweight [PopupRoute] without
/// `BackdropFilter`, keeping expand, collapse, and interactive drag-to-dismiss
/// purely on the GPU compositor at 120fps.
Future<T?> showAppSheet<T>({
  required BuildContext context,
  required WidgetBuilder builder,
  double? maxHeightRatio = 0.85,
  bool barrierDismissible = true,
  bool useRootNavigator = true,
}) {
  final reducedMotion = MediaQuery.disableAnimationsOf(context);
  final dark = context.theme.colors.brightness == Brightness.dark;
  return Navigator.of(context, rootNavigator: useRootNavigator).push<T>(
    _AppSheetRoute<T>(
      builder: builder,
      maxHeightRatio: maxHeightRatio,
      barrierDismissible: barrierDismissible,
      reducedMotion: reducedMotion,
      barrierColor: dark ? const Color(0x99000000) : const Color(0x66000000),
      barrierLabel: FLocalizations.of(context)?.barrierLabel,
    ),
  );
}

class _AppSheetRoute<T> extends PopupRoute<T> {
  _AppSheetRoute({
    required this.builder,
    required this.maxHeightRatio,
    required this.barrierDismissible,
    required this.reducedMotion,
    required this.barrierColor,
    required this.barrierLabel,
  });

  final WidgetBuilder builder;
  final double? maxHeightRatio;
  final bool reducedMotion;

  @override
  final bool barrierDismissible;

  @override
  final Color barrierColor;

  @override
  final String? barrierLabel;

  @override
  Duration get transitionDuration =>
      reducedMotion ? Duration.zero : const Duration(milliseconds: 260);

  @override
  Duration get reverseTransitionDuration =>
      reducedMotion ? Duration.zero : const Duration(milliseconds: 190);

  @override
  Curve get barrierCurve => Curves.easeOut;

  static final _slideTween = Tween<Offset>(
    begin: const Offset(0, 1),
    end: Offset.zero,
  );

  CurvedAnimation? _curvedAnimation;
  Animation<Offset>? _curvedSlide;
  Animation<Offset>? _linearSlide;
  bool _dragging = false;
  double _sheetHeight = 0;

  @override
  Animation<double> createAnimation() {
    final anim = super.createAnimation();
    _curvedAnimation = CurvedAnimation(
      parent: anim,
      curve: _sheetEnterCurve,
      reverseCurve: _sheetExitCurve,
    );
    _curvedSlide = _slideTween.animate(_curvedAnimation!);
    _linearSlide = _slideTween.animate(anim);
    return anim;
  }

  @override
  void dispose() {
    _curvedAnimation?.dispose();
    super.dispose();
  }

  @override
  Widget buildPage(
    BuildContext context,
    Animation<double> animation,
    Animation<double> secondaryAnimation,
  ) => _AppSheetHost(
    maxHeightRatio: maxHeightRatio,
    onHeightMeasured: (h) => _sheetHeight = h,
    onDragStart: () {
      if (!_dragging) {
        _dragging = true;
        changedInternalState();
      }
    },
    onDragUpdate: (delta) {
      final ctrl = controller;
      if (ctrl == null || _sheetHeight <= 0) return;
      ctrl.value = (ctrl.value - delta / _sheetHeight).clamp(0.0, 1.0);
    },
    onDragEnd: (velocity) {
      final ctrl = controller;
      if (ctrl == null) return;
      if (velocity > 500 || ctrl.value < 0.72) {
        if (isCurrent) {
          Navigator.of(context).pop();
        }
      } else {
        final normalizedVelocity = _sheetHeight > 0
            ? (-velocity / _sheetHeight)
            : 0.0;
        ctrl
            .animateWith(
              SpringSimulation(
                _sheetSnapSpring,
                ctrl.value,
                1.0,
                normalizedVelocity,
              ),
            )
            .whenComplete(() {
              if (_dragging) {
                _dragging = false;
                changedInternalState();
              }
            });
      }
    },
    child: builder(context),
  );

  @override
  Widget buildTransitions(
    BuildContext context,
    Animation<double> animation,
    Animation<double> secondaryAnimation,
    Widget child,
  ) => SlideTransition(
    position: _dragging ? _linearSlide! : _curvedSlide!,
    child: child,
  );
}

class _SheetDragScope extends InheritedWidget {
  const _SheetDragScope({
    required this.onDragStart,
    required this.onDragUpdate,
    required this.onDragEnd,
    required super.child,
  });

  final VoidCallback onDragStart;
  final ValueChanged<double> onDragUpdate;
  final ValueChanged<double> onDragEnd;

  static _SheetDragScope? maybeOf(BuildContext context) =>
      context.dependOnInheritedWidgetOfExactType<_SheetDragScope>();

  @override
  bool updateShouldNotify(_SheetDragScope old) => false;
}

class _AppSheetHost extends StatelessWidget {
  const _AppSheetHost({
    required this.maxHeightRatio,
    required this.onHeightMeasured,
    required this.onDragStart,
    required this.onDragUpdate,
    required this.onDragEnd,
    required this.child,
  });

  final double? maxHeightRatio;
  final ValueChanged<double> onHeightMeasured;
  final VoidCallback onDragStart;
  final ValueChanged<double> onDragUpdate;
  final ValueChanged<double> onDragEnd;
  final Widget child;

  @override
  Widget build(BuildContext context) {
    final maxHeight = maxHeightRatio != null
        ? MediaQuery.sizeOf(context).height * maxHeightRatio!
        : double.infinity;

    return Align(
      alignment: Alignment.bottomCenter,
      child: ConstrainedBox(
        constraints: BoxConstraints(maxHeight: maxHeight),
        child: Builder(
          builder: (sheetContext) => _SheetDragScope(
            onDragStart: () {
              final box = sheetContext.findRenderObject() as RenderBox?;
              if (box != null && box.hasSize) {
                onHeightMeasured(box.size.height);
              }
              onDragStart();
            },
            onDragUpdate: onDragUpdate,
            onDragEnd: onDragEnd,
            // Cache the sheet surface in a dedicated GPU layer so expand,
            // collapse, and drag translate without per-frame repaints.
            child: RepaintBoundary(child: child),
          ),
        ),
      ),
    );
  }
}

/// Shared bottom-sheet container styled after Umi UI's TablePanel / CodeBlock:
/// a subtle recessed outer frame with a fine hairline border and optional header
/// band, housing crisp inner content or option panels.
class SheetContainer extends StatelessWidget {
  const SheetContainer({
    required this.child,
    this.title,
    this.trailing,
    this.padding = const EdgeInsets.fromLTRB(10, 10, 10, 12),
    super.key,
  });

  final Widget child;
  final String? title;
  final Widget? trailing;
  final EdgeInsetsGeometry padding;

  @override
  Widget build(BuildContext context) {
    final colors = context.theme.colors;
    final typo = context.theme.typography;
    final dark = colors.brightness == Brightness.dark;
    final trayColor = dark ? const Color(0xff161616) : const Color(0xfff4f4f5);
    final hairline = dark ? const Color(0x24ffffff) : const Color(0xffe4e4e7);
    final dragScope = _SheetDragScope.maybeOf(context);

    Widget header = Column(
      mainAxisSize: MainAxisSize.min,
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        Center(
          child: Container(
            width: 34,
            height: 3.5,
            margin: EdgeInsets.only(bottom: title != null ? 10 : 12),
            decoration: BoxDecoration(
              color: dark ? const Color(0x38ffffff) : const Color(0x2e000000),
              borderRadius: BorderRadius.circular(999),
            ),
          ),
        ),
        if (title != null || trailing != null)
          Padding(
            padding: const EdgeInsets.fromLTRB(8, 2, 2, 12),
            child: Row(
              children: [
                if (title case final label?)
                  Expanded(
                    child: Text(
                      label,
                      maxLines: 1,
                      overflow: TextOverflow.ellipsis,
                      style: typo.display.sm.copyWith(
                        fontWeight: FontWeight.w600,
                        color: colors.foreground,
                      ),
                    ),
                  )
                else
                  const Spacer(),
                ?trailing,
              ],
            ),
          ),
      ],
    );

    if (dragScope != null) {
      header = GestureDetector(
        behavior: HitTestBehavior.opaque,
        onVerticalDragStart: (_) => dragScope.onDragStart(),
        onVerticalDragUpdate: (d) =>
            dragScope.onDragUpdate(d.primaryDelta ?? 0),
        onVerticalDragEnd: (d) => dragScope.onDragEnd(d.primaryVelocity ?? 0),
        child: header,
      );
    }

    return DecoratedBox(
      decoration: BoxDecoration(
        color: trayColor,
        borderRadius: const BorderRadius.vertical(top: Radius.circular(20)),
        border: Border(top: BorderSide(color: hairline, width: 0.75)),
      ),
      child: SafeArea(
        top: false,
        child: Padding(
          padding: padding,
          child: Column(
            mainAxisSize: MainAxisSize.min,
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              header,
              Flexible(child: child),
            ],
          ),
        ),
      ),
    );
  }
}

/// Inner content surface inside a [SheetContainer] with a fine hairline border
/// and crisp background contrast (matching Umi UI's TablePanel / CodeBlock body).
class SheetPanel extends StatelessWidget {
  const SheetPanel({
    required this.child,
    this.padding,
    this.clip = false,
    super.key,
  });

  final Widget child;
  final EdgeInsetsGeometry? padding;
  final bool clip;

  @override
  Widget build(BuildContext context) {
    final colors = context.theme.colors;
    final dark = colors.brightness == Brightness.dark;
    final surface = dark ? const Color(0xff0d0d0d) : const Color(0xffffffff);
    final border = dark ? const Color(0x1fffffff) : const Color(0xffe4e4e7);
    const radius = BorderRadius.all(Radius.circular(14));

    final inner = padding != null
        ? Padding(padding: padding!, child: child)
        : child;

    return DecoratedBox(
      decoration: BoxDecoration(
        color: surface,
        borderRadius: radius,
        border: Border.all(color: border, width: 0.75),
      ),
      child: clip ? ClipRRect(borderRadius: radius, child: inner) : inner,
    );
  }
}

class SheetOptionItem {
  const SheetOptionItem({
    required this.title,
    required this.onPress,
    this.icon,
    this.subtitle,
    this.selected = false,
    this.destructive = false,
    this.showChevron = false,
  });

  final String title;
  final VoidCallback? onPress;
  final IconData? icon;
  final String? subtitle;
  final bool selected;
  final bool destructive;
  final bool showChevron;
}

/// Fine-bordered option list rendered inside a [SheetPanel] with full-bleed hairline dividers.
class SheetOptionList extends StatelessWidget {
  const SheetOptionList({required this.items, super.key});

  final List<SheetOptionItem> items;

  @override
  Widget build(BuildContext context) {
    final colors = context.theme.colors;
    final dark = colors.brightness == Brightness.dark;
    final dividerColor = dark
        ? const Color(0x1affffff)
        : const Color(0xffe4e4e7);

    return SheetPanel(
      clip: true,
      child: Column(
        mainAxisSize: MainAxisSize.min,
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          for (final (index, item) in items.indexed) ...[
            if (index > 0) Container(height: 0.75, color: dividerColor),
            _SheetOptionRow(item: item, colors: colors),
          ],
        ],
      ),
    );
  }
}

class _SheetOptionRow extends StatelessWidget {
  const _SheetOptionRow({required this.item, required this.colors});

  final SheetOptionItem item;
  final FColors colors;

  @override
  Widget build(BuildContext context) {
    final typo = context.theme.typography;
    final fg = item.destructive
        ? colors.destructive
        : item.selected
        ? colors.primary
        : colors.foreground;
    final iconColor = item.destructive
        ? colors.destructive
        : item.selected
        ? colors.primary
        : colors.mutedForeground;

    return Semantics(
      selected: item.selected,
      button: true,
      child: FTappable(
        onPress: item.onPress,
        builder: (context, variants, child) {
          final active =
              variants.contains(FTappableVariant.pressed) ||
              variants.contains(FTappableVariant.hovered);
          return ColoredBox(
            color: active ? colors.muted : const Color(0x00000000),
            child: child,
          );
        },
        child: Padding(
          padding: const EdgeInsets.symmetric(horizontal: 14, vertical: 13),
          child: Row(
            children: [
              if (item.icon case final icon?) ...[
                Icon(icon, size: 18, color: iconColor),
                const SizedBox(width: 12),
              ],
              Expanded(
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  mainAxisSize: MainAxisSize.min,
                  children: [
                    Text(
                      item.title,
                      style: typo.body.sm.copyWith(
                        fontWeight: FontWeight.w500,
                        color: fg,
                      ),
                    ),
                    if (item.subtitle case final sub?) ...[
                      const SizedBox(height: 2),
                      Text(
                        sub,
                        maxLines: 1,
                        overflow: TextOverflow.ellipsis,
                        style: typo.body.xs.copyWith(
                          color: colors.mutedForeground,
                        ),
                      ),
                    ],
                  ],
                ),
              ),
              if (item.selected)
                Icon(FLucideIcons.check, size: 16, color: colors.primary)
              else if (item.showChevron)
                Icon(
                  FLucideIcons.chevronRight,
                  size: 16,
                  color: colors.mutedForeground,
                ),
            ],
          ),
        ),
      ),
    );
  }
}
