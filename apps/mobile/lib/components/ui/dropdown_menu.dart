import 'package:flutter/physics.dart';
import 'package:flutter/services.dart';
import 'package:flutter/widgets.dart';
import 'package:forui/forui.dart';

// HeroUI Native-inspired spring curves:
// - Opening: lively, tactile spring with subtle organic settle (~250ms).
// - Closing: crisp, fast critically-damped spring with zero bounce (~145ms).
const _openSpring = SpringDescription(
  mass: 1.0,
  stiffness: 420.0,
  damping: 29.0,
);
const _closeSpring = SpringDescription(
  mass: 1.0,
  stiffness: 580.0,
  damping: 48.0,
);
const _springTolerance = Tolerance(distance: 0.004, velocity: 0.01);

class DropdownMenuItem {
  const DropdownMenuItem({
    required this.label,
    required this.onPress,
    this.selected = false,
    this.closeOnSelect = true,
  });

  final String label;
  final VoidCallback onPress;
  final bool selected;
  final bool closeOnSelect;
}

class DropdownMenuSection {
  const DropdownMenuSection({required this.items, this.label});

  final String? label;
  final List<DropdownMenuItem> items;
}

/// Popover dropdown menu with GPU-composited spring physics and zero BackdropFilter overhead.
class DropdownMenu extends StatefulWidget {
  const DropdownMenu({
    required this.sections,
    required this.triggerBuilder,
    this.minWidth = 216,
    this.maxWidth = 248,
    this.alignStart = false,
    super.key,
  });

  final List<DropdownMenuSection> sections;
  final Widget Function(BuildContext context, VoidCallback toggle)
  triggerBuilder;
  final double minWidth;
  final double maxWidth;
  final bool alignStart;

  @override
  State<DropdownMenu> createState() => _DropdownMenuState();
}

class _DropdownMenuState extends State<DropdownMenu>
    with SingleTickerProviderStateMixin {
  final _overlay = OverlayPortalController();
  late final AnimationController _controller;
  late final Animation<double> _clampedOpacity;
  bool _open = false;
  int _generation = 0;

  @override
  void initState() {
    super.initState();
    _controller = AnimationController.unbounded(vsync: this, value: 0.0);
    _clampedOpacity = _ClampedAnimation(_controller);
  }

  @override
  void dispose() {
    _controller.dispose();
    super.dispose();
  }

  void _toggle() {
    if (_open) {
      _hide();
    } else {
      _show();
    }
  }

  void _show() {
    if (_open) return;
    setState(() => _open = true);
    _generation++;
    if (!_overlay.isShowing) {
      _overlay.show();
    }
    if (MediaQuery.disableAnimationsOf(context)) {
      _controller.value = 1.0;
      return;
    }
    final simulation = SpringSimulation(
      _openSpring,
      _controller.value,
      1.0,
      _controller.velocity,
      tolerance: _springTolerance,
    );
    _controller.animateWith(simulation);
  }

  void _hide() {
    if (!_open) return;
    setState(() => _open = false);
    final gen = ++_generation;
    if (MediaQuery.disableAnimationsOf(context)) {
      _controller.value = 0.0;
      if (_overlay.isShowing) {
        _overlay.hide();
      }
      return;
    }
    final simulation = SpringSimulation(
      _closeSpring,
      _controller.value,
      0.0,
      _controller.velocity,
      tolerance: _springTolerance,
    );
    _controller.animateWith(simulation).whenComplete(() {
      if (mounted && !_open && _generation == gen && _overlay.isShowing) {
        _overlay.hide();
      }
    });
  }

  @override
  Widget build(BuildContext context) {
    final colors = context.theme.colors;
    final dark = colors.brightness == Brightness.dark;
    final portalAnchor = widget.alignStart
        ? Alignment.topLeft
        : Alignment.topRight;
    final childAnchor = widget.alignStart
        ? Alignment.bottomLeft
        : Alignment.bottomRight;

    return Focus(
      canRequestFocus: false,
      skipTraversal: true,
      includeSemantics: false,
      onKeyEvent: (_, event) {
        if (_open &&
            const SingleActivator(LogicalKeyboardKey.escape)
                .accepts(event, HardwareKeyboard.instance)) {
          _hide();
          return KeyEventResult.handled;
        }
        return KeyEventResult.ignored;
      },
      child: FPortal(
        control: .managed(controller: _overlay),
        constraints: FPortalConstraints(
          minWidth: widget.minWidth,
          maxWidth: widget.maxWidth,
        ),
        portalAnchor: portalAnchor,
        childAnchor: childAnchor,
        padding: const EdgeInsets.all(12),
        spacing: const FPortalSpacing(8),
        barrier: (_) => SizedBox.expand(
          child: IgnorePointer(
            ignoring: !_open,
            child: GestureDetector(
              behavior: HitTestBehavior.opaque,
              onTap: _hide,
              child: FadeTransition(
                opacity: _clampedOpacity,
                child: ColoredBox(
                  color: colors.barrier.withValues(alpha: 0.14),
                ),
              ),
            ),
          ),
        ),
        portalBuilder: (context, _, _) {
          // Cache the menu surface in its own GPU layer so spring scale/translate
          // and fade run purely on the compositor with zero per-frame repaints.
          final panel = RepaintBoundary(
            child: DecoratedBox(
              decoration: BoxDecoration(
                color: colors.card,
                borderRadius: BorderRadius.circular(16),
                border: Border.all(color: colors.border),
                boxShadow: [
                  BoxShadow(
                    color: dark
                        ? const Color(0x73000000)
                        : const Color(0x1f000000),
                    blurRadius: 24,
                    offset: const Offset(0, 10),
                  ),
                  BoxShadow(
                    color: dark
                        ? const Color(0x40000000)
                        : const Color(0x0d000000),
                    blurRadius: 6,
                    offset: const Offset(0, 2),
                  ),
                ],
              ),
              child: Padding(
                padding: const EdgeInsets.all(6),
                child: IntrinsicWidth(
                  child: Column(
                    mainAxisSize: MainAxisSize.min,
                    crossAxisAlignment: CrossAxisAlignment.stretch,
                    children: [
                      for (final (sectionIndex, section)
                          in widget.sections.indexed) ...[
                        if (sectionIndex > 0)
                          Padding(
                            padding: const EdgeInsets.symmetric(
                              horizontal: 8,
                              vertical: 4,
                            ),
                            child: Container(height: 1, color: colors.border),
                          ),
                        if (section.label case final sectionLabel?)
                          Padding(
                            padding: const EdgeInsets.fromLTRB(12, 6, 12, 4),
                            child: Text(
                              sectionLabel,
                              style: context.theme.typography.body.xs.copyWith(
                                fontWeight: FontWeight.w500,
                                color: colors.mutedForeground,
                              ),
                            ),
                          ),
                        for (final item in section.items)
                          _DropdownMenuRow(
                            item: item,
                            onTap: () {
                              item.onPress();
                              if (item.closeOnSelect) {
                                _hide();
                              }
                            },
                          ),
                      ],
                    ],
                  ),
                ),
              ),
            ),
          );

          return IgnorePointer(
            ignoring: !_open,
            child: FadeTransition(
              opacity: _clampedOpacity,
              child: AnimatedBuilder(
                animation: _controller,
                child: panel,
                builder: (context, child) {
                  final t = _controller.value;
                  final scale = (0.92 + 0.08 * t).clamp(0.85, 1.05);
                  final dy = -8.0 * (1.0 - t);
                  return Transform.translate(
                    offset: Offset(0, dy),
                    child: Transform.scale(
                      alignment: portalAnchor,
                      scale: scale,
                      child: child,
                    ),
                  );
                },
              ),
            ),
          );
        },
        child: widget.triggerBuilder(context, _toggle),
      ),
    );
  }
}

class _ClampedAnimation extends Animation<double>
    with AnimationWithParentMixin<double> {
  _ClampedAnimation(this.parent);

  @override
  final Animation<double> parent;

  @override
  double get value => parent.value.clamp(0.0, 1.0);
}

class _DropdownMenuRow extends StatelessWidget {
  const _DropdownMenuRow({required this.item, required this.onTap});

  final DropdownMenuItem item;
  final VoidCallback onTap;

  @override
  Widget build(BuildContext context) {
    final colors = context.theme.colors;
    final typo = context.theme.typography;

    return Semantics(
      selected: item.selected,
      button: true,
      child: FTappable(
        onPress: onTap,
        builder: (context, variants, child) {
          final highlighted =
              variants.contains(FTappableVariant.pressed) ||
              variants.contains(FTappableVariant.hovered);
          return DecoratedBox(
            decoration: BoxDecoration(
              color: highlighted ? colors.muted : null,
              borderRadius: BorderRadius.circular(10),
            ),
            child: child,
          );
        },
        child: Padding(
          padding: const EdgeInsets.symmetric(horizontal: 10, vertical: 10),
          child: Row(
            children: [
              SizedBox(
                width: 20,
                child: item.selected
                    ? Icon(
                        FLucideIcons.check,
                        size: 16,
                        color: colors.foreground,
                      )
                    : null,
              ),
              const SizedBox(width: 10),
              Expanded(
                child: Text(
                  item.label,
                  maxLines: 1,
                  overflow: TextOverflow.ellipsis,
                  style: typo.body.sm.copyWith(
                    fontWeight: FontWeight.w500,
                    color: colors.foreground,
                  ),
                ),
              ),
            ],
          ),
        ),
      ),
    );
  }
}
