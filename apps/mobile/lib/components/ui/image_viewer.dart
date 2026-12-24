import 'dart:async';
import 'dart:math' as math;

import 'package:flutter/gestures.dart';
import 'package:flutter/physics.dart';
import 'package:flutter/widgets.dart';
import 'package:forui/forui.dart';

const _viewerEnterCurve = Cubic(0.16, 1.0, 0.3, 1.0);
const _viewerExitCurve = Cubic(0.4, 0.0, 1.0, 1.0);
const _viewerSnapSpring = SpringDescription(
  mass: 1.0,
  stiffness: 420.0,
  damping: 36.0,
);

const _minScale = 1.0;
const _maxScale = 4.5;
const _doubleTapScale = 2.5;
const _zoomStepFactor = 1.6;

/// Opens a full-screen, gesture-driven [ImageViewer] in a lightweight
/// [PopupRoute] without `BackdropFilter`.
Future<void> showImageViewer({
  required BuildContext context,
  required int itemCount,
  required IndexedWidgetBuilder itemBuilder,
  int initialIndex = 0,
  String? closeLabel,
  String? zoomInLabel,
  String? zoomOutLabel,
  String? resetZoomLabel,
  String? saveLabel,
  ValueChanged<int>? onPageChanged,
  Future<void> Function(int index)? onSave,
  bool useRootNavigator = true,
}) {
  assert(itemCount > 0, 'itemCount must be positive');
  final reducedMotion = MediaQuery.disableAnimationsOf(context);
  return Navigator.of(context, rootNavigator: useRootNavigator).push<void>(
    _ImageViewerRoute(
      itemCount: itemCount,
      itemBuilder: itemBuilder,
      initialIndex: initialIndex.clamp(0, itemCount - 1),
      closeLabel: closeLabel,
      zoomInLabel: zoomInLabel,
      zoomOutLabel: zoomOutLabel,
      resetZoomLabel: resetZoomLabel,
      saveLabel: saveLabel,
      onPageChanged: onPageChanged,
      onSave: onSave,
      reducedMotion: reducedMotion,
    ),
  );
}

class _ImageViewerRoute extends PopupRoute<void> {
  _ImageViewerRoute({
    required this.itemCount,
    required this.itemBuilder,
    required this.initialIndex,
    required this.closeLabel,
    required this.zoomInLabel,
    required this.zoomOutLabel,
    required this.resetZoomLabel,
    required this.saveLabel,
    required this.onPageChanged,
    required this.onSave,
    required this.reducedMotion,
  });

  final int itemCount;
  final IndexedWidgetBuilder itemBuilder;
  final int initialIndex;
  final String? closeLabel;
  final String? zoomInLabel;
  final String? zoomOutLabel;
  final String? resetZoomLabel;
  final String? saveLabel;
  final ValueChanged<int>? onPageChanged;
  final Future<void> Function(int index)? onSave;
  final bool reducedMotion;

  @override
  bool get barrierDismissible => false;

  @override
  Color? get barrierColor => null;

  @override
  String? get barrierLabel => null;

  @override
  Duration get transitionDuration =>
      reducedMotion ? Duration.zero : const Duration(milliseconds: 220);

  @override
  Duration get reverseTransitionDuration =>
      reducedMotion ? Duration.zero : const Duration(milliseconds: 170);

  @override
  Widget buildPage(
    BuildContext context,
    Animation<double> animation,
    Animation<double> secondaryAnimation,
  ) => ImageViewer(
    itemCount: itemCount,
    itemBuilder: itemBuilder,
    initialIndex: initialIndex,
    closeLabel: closeLabel,
    zoomInLabel: zoomInLabel,
    zoomOutLabel: zoomOutLabel,
    resetZoomLabel: resetZoomLabel,
    saveLabel: saveLabel,
    onPageChanged: onPageChanged,
    onSave: onSave,
    onClose: () {
      if (isCurrent) {
        Navigator.of(context).pop();
      }
    },
  );

  @override
  Widget buildTransitions(
    BuildContext context,
    Animation<double> animation,
    Animation<double> secondaryAnimation,
    Widget child,
  ) {
    final curved = CurvedAnimation(
      parent: animation,
      curve: _viewerEnterCurve,
      reverseCurve: _viewerExitCurve,
    );
    return FadeTransition(
      opacity: curved,
      child: ScaleTransition(
        scale: Tween<double>(begin: 0.96, end: 1.0).animate(curved),
        child: child,
      ),
    );
  }
}

enum _GestureMode { undecided, page, dismiss, pan, pinch }

/// Reusable, business-agnostic full-screen image viewer supporting conflict-free
/// pinch-to-zoom, panning, double-tap zoom, horizontal paging, vertical
/// swipe-to-dismiss, and a floating bottom capsule toolbar.
class ImageViewer extends StatefulWidget {
  const ImageViewer({
    required this.itemCount,
    required this.itemBuilder,
    required this.onClose,
    this.initialIndex = 0,
    this.closeLabel,
    this.zoomInLabel,
    this.zoomOutLabel,
    this.resetZoomLabel,
    this.saveLabel,
    this.onPageChanged,
    this.onSave,
    super.key,
  }) : assert(itemCount > 0, 'itemCount must be positive');

  final int itemCount;
  final IndexedWidgetBuilder itemBuilder;
  final int initialIndex;
  final String? closeLabel;
  final String? zoomInLabel;
  final String? zoomOutLabel;
  final String? resetZoomLabel;
  final String? saveLabel;
  final ValueChanged<int>? onPageChanged;
  final Future<void> Function(int index)? onSave;
  final VoidCallback onClose;

  @override
  State<ImageViewer> createState() => _ImageViewerState();
}

class _ImageViewerState extends State<ImageViewer>
    with TickerProviderStateMixin {
  late final PageController _pageController;
  late final AnimationController _dragResetController;
  late final AnimationController _transformAnimController;

  late int _currentIndex;
  bool _showChrome = true;
  bool _saving = false;

  // Active-page zoom & pan transform (centered coordinates).
  double _scale = _minScale;
  Offset _translation = Offset.zero;
  double _animStartScale = _minScale;
  double _animTargetScale = _minScale;
  Offset _animStartTranslation = Offset.zero;
  Offset _animTargetTranslation = Offset.zero;

  // Vertical swipe-to-dismiss state.
  double _dragOffsetY = 0;

  // Unified gesture state (single ScaleGestureRecognizer -> zero arena fights).
  _GestureMode _mode = _GestureMode.undecided;
  int _lastPointerCount = 0;
  double _gestureStartScale = _minScale;
  double _gestureRefScale = 1.0;
  Offset _gestureStartTranslation = Offset.zero;
  Offset _gestureStartFocal = Offset.zero;
  Offset _gesturePrevFocal = Offset.zero;
  Drag? _pageDrag;
  Offset? _doubleTapLocalPos;

  bool get _isZoomed => _scale > 1.01;
  bool get _isDismissDragging => _mode == _GestureMode.dismiss;

  @override
  void initState() {
    super.initState();
    _currentIndex = widget.initialIndex.clamp(0, widget.itemCount - 1);
    _pageController = PageController(initialPage: _currentIndex);
    _dragResetController = AnimationController.unbounded(vsync: this)
      ..addListener(() {
        setState(() {
          _dragOffsetY = _dragResetController.value;
        });
      });
    _transformAnimController =
        AnimationController(
          vsync: this,
          duration: const Duration(milliseconds: 220),
        )..addListener(() {
          final t = Curves.easeOutCubic.transform(
            _transformAnimController.value,
          );
          setState(() {
            _scale = _animStartScale + (_animTargetScale - _animStartScale) * t;
            _translation = Offset.lerp(
              _animStartTranslation,
              _animTargetTranslation,
              t,
            )!;
          });
        });
  }

  @override
  void dispose() {
    _pageDrag?.cancel();
    _transformAnimController.dispose();
    _dragResetController.dispose();
    _pageController.dispose();
    super.dispose();
  }

  Size get _viewportSize => MediaQuery.sizeOf(context);

  Offset _clampTranslation(Offset offset, double scale) {
    final size = _viewportSize;
    final maxX = math.max(0.0, size.width * (scale - 1.0) / 2.0);
    final maxY = math.max(0.0, size.height * (scale - 1.0) / 2.0);
    return Offset(offset.dx.clamp(-maxX, maxX), offset.dy.clamp(-maxY, maxY));
  }

  double _rubberBand(double value, double limit) {
    final dist = value.abs();
    if (dist <= limit) return value;
    return value.sign * (limit + (dist - limit) * 0.28);
  }

  void _animateTransform({
    required double targetScale,
    required Offset targetTranslation,
  }) {
    final clampedScale = targetScale.clamp(_minScale, _maxScale);
    final clampedOffset = _clampTranslation(targetTranslation, clampedScale);
    _transformAnimController.stop();
    _animStartScale = _scale;
    _animTargetScale = clampedScale;
    _animStartTranslation = _translation;
    _animTargetTranslation = clampedOffset;
    _transformAnimController.forward(from: 0);
  }

  void _zoomBy(double factor) {
    final nextScale = (_scale * factor).clamp(_minScale, _maxScale);
    final ratio = nextScale / _scale;
    _animateTransform(
      targetScale: nextScale,
      targetTranslation: nextScale <= 1.01 ? Offset.zero : _translation * ratio,
    );
  }

  void _resetZoom() {
    _animateTransform(targetScale: _minScale, targetTranslation: Offset.zero);
  }

  void _handleDoubleTap() {
    if (_isZoomed) {
      _resetZoom();
      return;
    }
    final size = _viewportSize;
    final center = Offset(size.width / 2, size.height / 2);
    final focal = (_doubleTapLocalPos ?? center) - center;
    _animateTransform(
      targetScale: _doubleTapScale,
      targetTranslation: -focal * (_doubleTapScale - 1.0),
    );
  }

  void _anchorPinch(ScaleUpdateDetails details) {
    final size = _viewportSize;
    final center = Offset(size.width / 2, size.height / 2);
    _lastPointerCount = details.pointerCount;
    _gestureStartScale = _scale;
    _gestureRefScale = details.scale == 0 ? 1.0 : details.scale;
    _gestureStartTranslation = _translation;
    _gestureStartFocal = details.localFocalPoint - center;
    _gesturePrevFocal = details.localFocalPoint;
  }

  void _onScaleStart(ScaleStartDetails details) {
    _dragResetController.stop();
    _transformAnimController.stop();
    _pageDrag?.cancel();
    _pageDrag = null;

    final size = _viewportSize;
    final center = Offset(size.width / 2, size.height / 2);
    _lastPointerCount = details.pointerCount;
    _gestureStartScale = _scale;
    _gestureRefScale = 1.0;
    _gestureStartTranslation = _translation;
    _gestureStartFocal = details.localFocalPoint - center;
    _gesturePrevFocal = details.localFocalPoint;

    if (details.pointerCount >= 2) {
      _mode = _GestureMode.pinch;
    } else if (_isZoomed) {
      _mode = _GestureMode.pan;
    } else {
      _mode = _GestureMode.undecided;
    }
  }

  void _onScaleUpdate(ScaleUpdateDetails details) {
    final size = _viewportSize;
    final center = Offset(size.width / 2, size.height / 2);
    final delta = details.localFocalPoint - _gesturePrevFocal;
    _gesturePrevFocal = details.localFocalPoint;

    // Promote immediately to pinch whenever a second finger touches down.
    if (details.pointerCount >= 2 && _mode != _GestureMode.pinch) {
      _pageDrag?.cancel();
      _pageDrag = null;
      if (_dragOffsetY != 0) {
        _dragOffsetY = 0;
      }
      _mode = _GestureMode.pinch;
      _anchorPinch(details);
      return;
    }

    if (_mode == _GestureMode.undecided) {
      if (details.scale != 1.0 && (details.scale - 1.0).abs() > 0.01) {
        _mode = _GestureMode.pinch;
        _anchorPinch(details);
        return;
      }
      final totalDelta =
          (details.localFocalPoint - center) - _gestureStartFocal;
      if (totalDelta.distance < 4) return;
      if (totalDelta.dx.abs() >= totalDelta.dy.abs() && widget.itemCount > 1) {
        _mode = _GestureMode.page;
        if (_pageController.hasClients) {
          _pageDrag = _pageController.position.drag(
            DragStartDetails(
              globalPosition: details.focalPoint,
              localPosition: details.localFocalPoint,
            ),
            () => _pageDrag = null,
          );
        }
      } else {
        _mode = _GestureMode.dismiss;
      }
    }

    switch (_mode) {
      case _GestureMode.pinch:
        if (details.pointerCount != _lastPointerCount) {
          _anchorPinch(details);
          return;
        }
        final rawScale =
            (_gestureStartScale * details.scale) / _gestureRefScale;
        final nextScale = rawScale < _minScale
            ? _minScale - (_minScale - rawScale) * 0.28
            : rawScale > _maxScale
            ? _maxScale + (rawScale - _maxScale) * 0.28
            : rawScale;
        final ratio = nextScale / _gestureStartScale;
        final focal = details.localFocalPoint - center;
        final nextTranslation =
            focal - (_gestureStartFocal - _gestureStartTranslation) * ratio;
        setState(() {
          _scale = nextScale.clamp(0.7, 5.5);
          _translation = nextTranslation;
        });

      case _GestureMode.pan:
        final maxX = math.max(0.0, size.width * (_scale - 1.0) / 2.0);
        final maxY = math.max(0.0, size.height * (_scale - 1.0) / 2.0);
        final candidate = _translation + delta;
        setState(() {
          _translation = Offset(
            _rubberBand(candidate.dx, maxX),
            _rubberBand(candidate.dy, maxY),
          );
        });

      case _GestureMode.page:
        _pageDrag?.update(
          DragUpdateDetails(
            globalPosition: details.focalPoint,
            localPosition: details.localFocalPoint,
            delta: Offset(delta.dx, 0),
            primaryDelta: delta.dx,
          ),
        );

      case _GestureMode.dismiss:
        setState(() {
          _dragOffsetY += delta.dy;
        });

      case _GestureMode.undecided:
        break;
    }
  }

  void _onScaleEnd(ScaleEndDetails details) {
    final finishedMode = _mode;
    _mode = _GestureMode.undecided;

    switch (finishedMode) {
      case _GestureMode.page:
        final vx = details.velocity.pixelsPerSecond.dx;
        _pageDrag?.end(
          DragEndDetails(
            velocity: Velocity(pixelsPerSecond: Offset(vx, 0)),
            primaryVelocity: vx,
          ),
        );
        _pageDrag = null;

      case _GestureMode.dismiss:
        final vy = details.velocity.pixelsPerSecond.dy;
        final distance = _dragOffsetY.abs();
        final threshold = (_viewportSize.height * 0.16).clamp(80.0, 140.0);
        final shouldDismiss =
            distance >= threshold ||
            (distance > 24 && vy.abs() > 800 && _dragOffsetY * vy > 0);
        if (shouldDismiss) {
          widget.onClose();
          return;
        }
        _dragResetController.animateWith(
          SpringSimulation(_viewerSnapSpring, _dragOffsetY, 0.0, vy),
        );

      case _GestureMode.pinch:
      case _GestureMode.pan:
        final settledScale = _scale.clamp(_minScale, _maxScale);
        final settledOffset = settledScale <= 1.01
            ? Offset.zero
            : _clampTranslation(_translation, settledScale);
        if ((settledScale - _scale).abs() > 0.001 ||
            (settledOffset - _translation).distance > 0.5) {
          _animateTransform(
            targetScale: settledScale,
            targetTranslation: settledOffset,
          );
        }

      case _GestureMode.undecided:
        break;
    }
  }

  Future<void> _handleSave() async {
    final save = widget.onSave;
    if (save == null || _saving) return;
    setState(() => _saving = true);
    try {
      await save(_currentIndex);
    } finally {
      if (mounted) {
        setState(() => _saving = false);
      }
    }
  }

  @override
  Widget build(BuildContext context) {
    final size = _viewportSize;
    final dragRatio = (_dragOffsetY.abs() / (size.height * 0.5)).clamp(
      0.0,
      1.0,
    );
    final backdropOpacity = (1.0 - dragRatio * 0.65).clamp(0.25, 1.0);
    final dragScale = 1.0 - (dragRatio * 0.14);
    final padding = MediaQuery.paddingOf(context);
    final chromeVisible = _showChrome && !_isDismissDragging;

    return RepaintBoundary(
      child: Stack(
        fit: StackFit.expand,
        children: [
          ColoredBox(color: Color.fromRGBO(0, 0, 0, backdropOpacity)),
          GestureDetector(
            behavior: HitTestBehavior.opaque,
            onTap: () => setState(() => _showChrome = !_showChrome),
            onDoubleTapDown: (details) =>
                _doubleTapLocalPos = details.localPosition,
            onDoubleTap: _handleDoubleTap,
            onScaleStart: _onScaleStart,
            onScaleUpdate: _onScaleUpdate,
            onScaleEnd: _onScaleEnd,
            child: Transform.translate(
              offset: Offset(0, _dragOffsetY),
              child: Transform.scale(
                scale: dragScale,
                child: IgnorePointer(
                  child: PageView.builder(
                    controller: _pageController,
                    physics: const BouncingScrollPhysics(),
                    itemCount: widget.itemCount,
                    onPageChanged: (index) {
                      setState(() {
                        _currentIndex = index;
                        _scale = _minScale;
                        _translation = Offset.zero;
                      });
                      widget.onPageChanged?.call(index);
                    },
                    itemBuilder: (context, index) {
                      final isCurrent = index == _currentIndex;
                      final pageChild = Center(
                        child: widget.itemBuilder(context, index),
                      );
                      if (!isCurrent) return pageChild;
                      return Transform(
                        alignment: Alignment.center,
                        transform: Matrix4.identity()
                          ..translateByDouble(
                            _translation.dx,
                            _translation.dy,
                            0,
                            1,
                          )
                          ..scaleByDouble(_scale, _scale, 1, 1),
                        child: pageChild,
                      );
                    },
                  ),
                ),
              ),
            ),
          ),
          // Top chrome bar (index badge + close button)
          Positioned(
            top: 0,
            left: 0,
            right: 0,
            child: IgnorePointer(
              ignoring: !chromeVisible,
              child: AnimatedOpacity(
                opacity: chromeVisible ? 1.0 : 0.0,
                duration: const Duration(milliseconds: 160),
                child: Padding(
                  padding: EdgeInsets.fromLTRB(16, padding.top + 12, 16, 12),
                  child: Row(
                    children: [
                      if (widget.itemCount > 1)
                        DecoratedBox(
                          decoration: BoxDecoration(
                            color: const Color(0xb8141416),
                            borderRadius: BorderRadius.circular(999),
                            border: Border.all(
                              color: const Color(0x28ffffff),
                              width: 0.75,
                            ),
                          ),
                          child: Padding(
                            padding: const EdgeInsets.symmetric(
                              horizontal: 12,
                              vertical: 6,
                            ),
                            child: Text(
                              '${_currentIndex + 1} / ${widget.itemCount}',
                              style: const TextStyle(
                                fontSize: 13,
                                fontWeight: FontWeight.w500,
                                color: Color(0xffffffff),
                                decoration: TextDecoration.none,
                              ),
                            ),
                          ),
                        ),
                      const Spacer(),
                      Semantics(
                        button: true,
                        label: widget.closeLabel ?? 'Close',
                        child: GestureDetector(
                          behavior: HitTestBehavior.opaque,
                          onTap: widget.onClose,
                          child: DecoratedBox(
                            decoration: BoxDecoration(
                              color: const Color(0xb8141416),
                              shape: BoxShape.circle,
                              border: Border.all(
                                color: const Color(0x28ffffff),
                                width: 0.75,
                              ),
                            ),
                            child: const SizedBox.square(
                              dimension: 38,
                              child: Center(
                                child: Icon(
                                  FLucideIcons.x,
                                  size: 18,
                                  color: Color(0xffffffff),
                                ),
                              ),
                            ),
                          ),
                        ),
                      ),
                    ],
                  ),
                ),
              ),
            ),
          ),
          // Floating bottom capsule toolbar (zoom out, zoom in, reset, save)
          Positioned(
            left: 0,
            right: 0,
            bottom: padding.bottom + 18,
            child: IgnorePointer(
              ignoring: !chromeVisible,
              child: AnimatedOpacity(
                opacity: chromeVisible ? 1.0 : 0.0,
                duration: const Duration(milliseconds: 160),
                child: Center(
                  child: DecoratedBox(
                    decoration: BoxDecoration(
                      color: const Color(0xcc141416),
                      borderRadius: BorderRadius.circular(999),
                      border: Border.all(
                        color: const Color(0x28ffffff),
                        width: 0.75,
                      ),
                    ),
                    child: Padding(
                      padding: const EdgeInsets.symmetric(
                        horizontal: 8,
                        vertical: 5,
                      ),
                      child: Row(
                        mainAxisSize: MainAxisSize.min,
                        children: [
                          _ToolbarIconButton(
                            icon: FLucideIcons.zoomOut,
                            label: widget.zoomOutLabel ?? 'Zoom out',
                            enabled: _scale > _minScale + 0.01,
                            onTap: () => _zoomBy(1.0 / _zoomStepFactor),
                          ),
                          _ToolbarIconButton(
                            icon: FLucideIcons.zoomIn,
                            label: widget.zoomInLabel ?? 'Zoom in',
                            enabled: _scale < _maxScale - 0.01,
                            onTap: () => _zoomBy(_zoomStepFactor),
                          ),
                          _ToolbarIconButton(
                            icon: FLucideIcons.rotateCcw,
                            label: widget.resetZoomLabel ?? 'Reset zoom',
                            enabled: _isZoomed || _translation.distance > 0.5,
                            onTap: _resetZoom,
                          ),
                          if (widget.onSave != null) ...[
                            Padding(
                              padding: const EdgeInsets.symmetric(
                                horizontal: 4,
                              ),
                              child: Container(
                                width: 0.75,
                                height: 18,
                                color: const Color(0x28ffffff),
                              ),
                            ),
                            _ToolbarIconButton(
                              icon: FLucideIcons.download,
                              label: widget.saveLabel ?? 'Save',
                              enabled: !_saving,
                              loading: _saving,
                              onTap: _handleSave,
                            ),
                          ],
                        ],
                      ),
                    ),
                  ),
                ),
              ),
            ),
          ),
        ],
      ),
    );
  }
}

class _ToolbarIconButton extends StatelessWidget {
  const _ToolbarIconButton({
    required this.icon,
    required this.label,
    required this.enabled,
    required this.onTap,
    this.loading = false,
  });

  final IconData icon;
  final String label;
  final bool enabled;
  final bool loading;
  final VoidCallback onTap;

  @override
  Widget build(BuildContext context) => Semantics(
    button: true,
    enabled: enabled,
    label: label,
    child: GestureDetector(
      behavior: HitTestBehavior.opaque,
      onTap: enabled ? onTap : null,
      child: SizedBox.square(
        dimension: 40,
        child: Center(
          child: loading
              ? const SizedBox(
                  width: 16,
                  height: 16,
                  child: FCircularProgress(),
                )
              : Icon(
                  icon,
                  size: 18,
                  color: enabled
                      ? const Color(0xffffffff)
                      : const Color(0x55ffffff),
                ),
        ),
      ),
    ),
  );
}
