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

/// Opens a full-screen, gesture-driven [ImageViewer] in a lightweight
/// [PopupRoute] without `BackdropFilter`.
Future<void> showImageViewer({
  required BuildContext context,
  required int itemCount,
  required IndexedWidgetBuilder itemBuilder,
  int initialIndex = 0,
  String? closeLabel,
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
    required this.reducedMotion,
  });

  final int itemCount;
  final IndexedWidgetBuilder itemBuilder;
  final int initialIndex;
  final String? closeLabel;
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

/// Reusable, business-agnostic full-screen image viewer supporting horizontal
/// paging, pinch-to-zoom, double-tap zoom, and vertical swipe-to-dismiss.
class ImageViewer extends StatefulWidget {
  const ImageViewer({
    required this.itemCount,
    required this.itemBuilder,
    required this.onClose,
    this.initialIndex = 0,
    this.closeLabel,
    super.key,
  }) : assert(itemCount > 0, 'itemCount must be positive');

  final int itemCount;
  final IndexedWidgetBuilder itemBuilder;
  final int initialIndex;
  final String? closeLabel;
  final VoidCallback onClose;

  @override
  State<ImageViewer> createState() => _ImageViewerState();
}

class _ImageViewerState extends State<ImageViewer>
    with SingleTickerProviderStateMixin {
  late final PageController _pageController;
  late final AnimationController _dragResetController;

  late int _currentIndex;
  bool _zoomed = false;
  bool _showChrome = true;
  double _dragOffsetY = 0;
  double _dragStartOffsetY = 0;
  bool _dragging = false;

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
  }

  @override
  void dispose() {
    _dragResetController.dispose();
    _pageController.dispose();
    super.dispose();
  }

  void _onVerticalDragStart(DragStartDetails details) {
    if (_zoomed) return;
    _dragResetController.stop();
    setState(() {
      _dragging = true;
      _dragStartOffsetY = _dragOffsetY;
    });
  }

  void _onVerticalDragUpdate(DragUpdateDetails details) {
    if (!_dragging || _zoomed) return;
    setState(() {
      _dragOffsetY += details.primaryDelta ?? 0;
    });
  }

  void _onVerticalDragEnd(DragEndDetails details) {
    if (!_dragging) return;
    final velocity = details.primaryVelocity ?? 0;
    final viewportHeight = MediaQuery.sizeOf(context).height;
    final distance = _dragOffsetY.abs();
    final shouldDismiss =
        distance >= (viewportHeight * 0.16).clamp(80.0, 140.0) ||
        (distance > 24 && velocity.abs() > 800 && _dragOffsetY * velocity > 0);
    if (shouldDismiss) {
      setState(() => _dragging = false);
      widget.onClose();
      return;
    }
    _dragging = false;
    _dragResetController.animateWith(
      SpringSimulation(_viewerSnapSpring, _dragOffsetY, 0.0, velocity),
    );
  }

  void _onVerticalDragCancel() {
    if (!_dragging) return;
    _dragging = false;
    if (_dragOffsetY != _dragStartOffsetY || _dragOffsetY != 0) {
      _dragResetController.animateWith(
        SpringSimulation(_viewerSnapSpring, _dragOffsetY, 0.0, 0.0),
      );
    }
  }

  @override
  Widget build(BuildContext context) {
    final size = MediaQuery.sizeOf(context);
    final dragRatio = (_dragOffsetY.abs() / (size.height * 0.5)).clamp(
      0.0,
      1.0,
    );
    final backdropOpacity = (1.0 - dragRatio * 0.65).clamp(0.25, 1.0);
    final dragScale = 1.0 - (dragRatio * 0.14);
    final topInset = MediaQuery.paddingOf(context).top;

    return RepaintBoundary(
      child: Stack(
        fit: StackFit.expand,
        children: [
          ColoredBox(color: Color.fromRGBO(0, 0, 0, backdropOpacity)),
          GestureDetector(
            behavior: HitTestBehavior.translucent,
            onVerticalDragStart: _zoomed ? null : _onVerticalDragStart,
            onVerticalDragUpdate: _zoomed ? null : _onVerticalDragUpdate,
            onVerticalDragEnd: _zoomed ? null : _onVerticalDragEnd,
            onVerticalDragCancel: _zoomed ? null : _onVerticalDragCancel,
            child: Transform.translate(
              offset: Offset(0, _dragOffsetY),
              child: Transform.scale(
                scale: dragScale,
                child: PageView.builder(
                  controller: _pageController,
                  physics: _zoomed
                      ? const NeverScrollableScrollPhysics()
                      : const BouncingScrollPhysics(),
                  itemCount: widget.itemCount,
                  onPageChanged: (index) {
                    setState(() {
                      _currentIndex = index;
                      _zoomed = false;
                    });
                  },
                  itemBuilder: (context, index) => _ZoomableViewerPage(
                    onZoomChanged: (isZoomed) {
                      if (_zoomed != isZoomed) {
                        setState(() => _zoomed = isZoomed);
                      }
                    },
                    onSingleTap: () =>
                        setState(() => _showChrome = !_showChrome),
                    child: widget.itemBuilder(context, index),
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
              ignoring: !_showChrome || _dragging,
              child: AnimatedOpacity(
                opacity: _showChrome && !_dragging ? 1.0 : 0.0,
                duration: const Duration(milliseconds: 160),
                child: Padding(
                  padding: EdgeInsets.fromLTRB(16, topInset + 12, 16, 12),
                  child: Row(
                    children: [
                      if (widget.itemCount > 1)
                        DecoratedBox(
                          decoration: BoxDecoration(
                            color: const Color(0x99000000),
                            borderRadius: BorderRadius.circular(999),
                            border: Border.all(
                              color: const Color(0x26ffffff),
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
                              color: const Color(0x99000000),
                              shape: BoxShape.circle,
                              border: Border.all(
                                color: const Color(0x26ffffff),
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
        ],
      ),
    );
  }
}

class _ZoomableViewerPage extends StatefulWidget {
  const _ZoomableViewerPage({
    required this.child,
    required this.onZoomChanged,
    required this.onSingleTap,
  });

  final Widget child;
  final ValueChanged<bool> onZoomChanged;
  final VoidCallback onSingleTap;

  @override
  State<_ZoomableViewerPage> createState() => _ZoomableViewerPageState();
}

class _ZoomableViewerPageState extends State<_ZoomableViewerPage>
    with SingleTickerProviderStateMixin {
  final TransformationController _transformController =
      TransformationController();
  late final AnimationController _zoomAnimController;
  Animation<Matrix4>? _zoomAnimation;
  Offset? _doubleTapPosition;

  @override
  void initState() {
    super.initState();
    _zoomAnimController =
        AnimationController(
          vsync: this,
          duration: const Duration(milliseconds: 220),
        )..addListener(() {
          if (_zoomAnimation case final anim?) {
            _transformController.value = anim.value;
          }
        });
    _transformController.addListener(_notifyZoom);
  }

  @override
  void dispose() {
    _transformController.removeListener(_notifyZoom);
    _zoomAnimController.dispose();
    _transformController.dispose();
    super.dispose();
  }

  void _notifyZoom() {
    final scale = _transformController.value.getMaxScaleOnAxis();
    widget.onZoomChanged(scale > 1.02);
  }

  void _handleDoubleTap() {
    final currentScale = _transformController.value.getMaxScaleOnAxis();
    final Matrix4 target;
    if (currentScale > 1.02) {
      target = Matrix4.identity();
    } else {
      const doubleTapScale = 2.5;
      final tap = _doubleTapPosition ?? Offset.zero;
      final dx = -tap.dx * (doubleTapScale - 1);
      final dy = -tap.dy * (doubleTapScale - 1);
      target = Matrix4.identity()
        ..setEntry(0, 0, doubleTapScale)
        ..setEntry(1, 1, doubleTapScale)
        ..setEntry(0, 3, dx)
        ..setEntry(1, 3, dy);
    }
    _zoomAnimation =
        Matrix4Tween(begin: _transformController.value, end: target).animate(
          CurvedAnimation(
            parent: _zoomAnimController,
            curve: Curves.easeOutCubic,
          ),
        );
    _zoomAnimController.forward(from: 0);
  }

  @override
  Widget build(BuildContext context) => GestureDetector(
    behavior: HitTestBehavior.opaque,
    onTap: widget.onSingleTap,
    onDoubleTapDown: (details) => _doubleTapPosition = details.localPosition,
    onDoubleTap: _handleDoubleTap,
    child: InteractiveViewer(
      transformationController: _transformController,
      minScale: 1.0,
      maxScale: 4.5,
      panEnabled: true,
      scaleEnabled: true,
      child: Center(child: widget.child),
    ),
  );
}
