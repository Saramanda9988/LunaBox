import 'dart:math' as math;

import 'package:flutter/widgets.dart';

double _currentKeyboardInset(BuildContext context) {
  final view = View.maybeOf(context);
  final viewBottom = view != null && view.devicePixelRatio > 0
      ? view.viewInsets.bottom / view.devicePixelRatio
      : 0.0;
  final mediaBottom = MediaQuery.maybeViewInsetsOf(context)?.bottom ?? 0.0;
  return math.max(viewBottom, mediaBottom);
}

/// Absorbs bottom keyboard `viewInsets` without rebuilding [child].
///
/// Forui's `FScaffold` unconditionally subscribes to `MediaQuery.viewInsetsOf`
/// and marks its render object needing layout on every IME animation frame,
/// even when `resizeToAvoidBottomInset` is `false`. Wrapping route scaffolds in
/// [IgnoreKeyboardInsets] keeps `MediaQuery.updateShouldNotify` returning
/// `false` for all descendants throughout the 120Hz keyboard transition.
class IgnoreKeyboardInsets extends StatelessWidget {
  const IgnoreKeyboardInsets({required this.child, super.key});

  final Widget child;

  @override
  Widget build(BuildContext context) {
    final data = MediaQuery.of(context);
    return MediaQuery(
      data: data.copyWith(viewInsets: data.viewInsets.copyWith(bottom: 0)),
      child: child,
    );
  }
}

/// Lightweight bottom spacer for scroll views that tracks the onscreen keyboard
/// height via [WidgetsBindingObserver] without causing ancestor sheets or
/// sibling form fields to rebuild during IME animations.
class KeyboardBottomSpacer extends StatefulWidget {
  const KeyboardBottomSpacer({this.extra = 0, super.key});

  final double extra;

  @override
  State<KeyboardBottomSpacer> createState() => _KeyboardBottomSpacerState();
}

class _KeyboardBottomSpacerState extends State<KeyboardBottomSpacer>
    with WidgetsBindingObserver {
  double _inset = 0;

  @override
  void initState() {
    super.initState();
    WidgetsBinding.instance.addObserver(this);
  }

  @override
  void didChangeDependencies() {
    super.didChangeDependencies();
    _inset = _currentKeyboardInset(context);
  }

  @override
  void didChangeMetrics() {
    if (!mounted) return;
    final next = _currentKeyboardInset(context);
    if ((next - _inset).abs() > 0.5) {
      setState(() => _inset = next);
    }
  }

  @override
  void dispose() {
    WidgetsBinding.instance.removeObserver(this);
    super.dispose();
  }

  @override
  Widget build(BuildContext context) => SizedBox(height: _inset + widget.extra);
}

/// Keeps the currently focused input inside [child] scrolled above the onscreen
/// keyboard in 1:1 lockstep with Android's IME animation, without resizing the
/// surrounding sheet or triggering widget rebuilds.
class KeyboardScrollReveal extends StatefulWidget {
  const KeyboardScrollReveal({
    required this.controller,
    required this.child,
    this.clearance = 20,
    super.key,
  });

  final ScrollController controller;
  final Widget child;
  final double clearance;

  @override
  State<KeyboardScrollReveal> createState() => _KeyboardScrollRevealState();
}

class _KeyboardScrollRevealState extends State<KeyboardScrollReveal>
    with WidgetsBindingObserver {
  bool _scheduled = false;

  @override
  void initState() {
    super.initState();
    WidgetsBinding.instance.addObserver(this);
    FocusManager.instance.addListener(_onFocusChanged);
  }

  @override
  void dispose() {
    FocusManager.instance.removeListener(_onFocusChanged);
    WidgetsBinding.instance.removeObserver(this);
    super.dispose();
  }

  @override
  void didChangeMetrics() => _scheduleReveal();

  void _onFocusChanged() => _scheduleReveal();

  void _scheduleReveal() {
    if (_scheduled || !mounted) return;
    _scheduled = true;
    WidgetsBinding.instance.addPostFrameCallback((_) {
      _scheduled = false;
      if (!mounted || !widget.controller.hasClients) return;
      final inset = _currentKeyboardInset(context);
      if (inset <= 0) return;

      final focusContext = FocusManager.instance.primaryFocus?.context;
      if (focusContext == null || !focusContext.mounted) return;
      if (focusContext.findAncestorStateOfType<_KeyboardScrollRevealState>() !=
          this) {
        return;
      }

      final renderObject = focusContext.findRenderObject();
      if (renderObject is! RenderBox || !renderObject.hasSize) return;

      final view = View.maybeOf(context);
      final screenHeight = view != null && view.devicePixelRatio > 0
          ? view.physicalSize.height / view.devicePixelRatio
          : MediaQuery.sizeOf(context).height;
      final visibleBottom = screenHeight - inset - widget.clearance;
      final fieldBottom = renderObject
          .localToGlobal(Offset(0, renderObject.size.height))
          .dy;

      final delta = fieldBottom - visibleBottom;
      if (delta <= 1) return;

      final position = widget.controller.position;
      final target = (position.pixels + delta).clamp(
        position.minScrollExtent,
        position.maxScrollExtent,
      );
      if ((target - position.pixels).abs() > 0.5) {
        widget.controller.jumpTo(target);
      }
    });
  }

  @override
  Widget build(BuildContext context) => widget.child;
}
