package io.github.saramanda9988.lunabox.mobile.game

import android.annotation.SuppressLint
import android.content.Context
import android.graphics.Canvas
import android.graphics.Paint
import android.graphics.Path
import android.graphics.RectF
import android.view.MotionEvent
import android.view.View
import android.view.ViewConfiguration
import kotlin.math.hypot
import kotlin.math.max
import kotlin.math.min
import kotlin.math.roundToInt

/**
 * UU Remote style floating mouse ball + draggable virtual mouse pad.
 *
 * - Collapsed: displays a compact draggable circular mouse icon ball.
 * - Expanded: displays a crisp cursor arrow attached to a translucent mouse
 *   chassis (left button, right button, scroll up/down pill, bottom drag grip,
 *   and close `×` badge). Dragging toward the lower/right edges counter-pans
 *   the game viewport so the cursor arrow can comfortably reach every pixel at
 *   the bottom edge; closing smoothly recenters the game viewport.
 */
@SuppressLint("ViewConstructor")
class VirtualMouseOverlay(
  context: Context,
  private val onHoverScreen: (screenX: Float, screenY: Float) -> Unit,
  private val onMouseButton: (button: Int, down: Boolean, screenX: Float, screenY: Float) -> Unit,
  private val onMouseDragMove: (button: Int, screenX: Float, screenY: Float) -> Unit,
  private val onWheel: (delta: Int) -> Unit,
  private val onViewportPan: (tx: Float, ty: Float, animate: Boolean) -> Unit,
  private val onExpandedChanged: (Boolean) -> Unit = {},
) : View(context) {

  private val density = resources.displayMetrics.density
  private val touchSlop = ViewConfiguration.get(context).scaledTouchSlop.toFloat().coerceAtLeast(dp(6f))

  // Layout geometry constants.
  private val ballRadius = dp(23f)
  private val mouseWidth = dp(104f)
  private val mouseHeight = dp(150f)
  private val cursorOffsetX = dp(24f)
  private val cursorOffsetY = dp(6f)
  private val closeRadius = dp(14f)
  private val closeGap = dp(10f)

  // State.
  var showBallWhenCollapsed: Boolean = true
    set(value) {
      if (field == value) return
      field = value
      invalidate()
    }

  var expanded: Boolean = false
    private set

  private var initialized = false
  private var ballX = 0f
  private var ballY = 0f

  // Top-left of the mouse chassis in view coordinates.
  private var bodyX = 0f
  private var bodyY = 0f

  // Current viewport counter-pan offset.
  private var panX = 0f
  private var panY = 0f

  private enum class Zone { NONE, BALL, LEFT, RIGHT, WHEEL_UP, WHEEL_DOWN, GRIP, CLOSE }

  private var activeZone = Zone.NONE
  private var activePointerId = -1
  private var downX = 0f
  private var downY = 0f
  private var lastX = 0f
  private var lastY = 0f
  private var moved = false
  private var wheelAccum = 0f
  private var activeMouseBtn = 0

  // Paints (pre-allocated to keep 120fps zero-GC rendering).
  private val ballFill = Paint(Paint.ANTI_ALIAS_FLAG).apply { color = 0xCC22242A.toInt() }
  private val ballStroke = Paint(Paint.ANTI_ALIAS_FLAG).apply {
    style = Paint.Style.STROKE
    strokeWidth = dp(1.2f)
    color = 0x66FFFFFF
  }
  private val whiteFill = Paint(Paint.ANTI_ALIAS_FLAG).apply { color = 0xFFF2F5FA.toInt() }
  private val ballWheelPaint = Paint(Paint.ANTI_ALIAS_FLAG).apply { color = 0xFF22242A.toInt() }
  private val bodyFill = Paint(Paint.ANTI_ALIAS_FLAG).apply { color = 0xE6E8EEF8.toInt() }
  private val bodyActiveFill = Paint(Paint.ANTI_ALIAS_FLAG).apply { color = 0xE695B8F6.toInt() }
  private val bodyPressedFill = Paint(Paint.ANTI_ALIAS_FLAG).apply { color = 0xE66B9DF2.toInt() }
  private val bodyStroke = Paint(Paint.ANTI_ALIAS_FLAG).apply {
    style = Paint.Style.STROKE
    strokeWidth = dp(2f)
    color = 0xFF5A6270.toInt()
  }
  private val dividerPaint = Paint(Paint.ANTI_ALIAS_FLAG).apply {
    style = Paint.Style.STROKE
    strokeWidth = dp(1.5f)
    color = 0xFF6B7382.toInt()
  }
  private val wheelFill = Paint(Paint.ANTI_ALIAS_FLAG).apply { color = 0xFFF6F8FC.toInt() }
  private val iconPaint = Paint(Paint.ANTI_ALIAS_FLAG).apply {
    color = 0xFF4A5260.toInt()
    style = Paint.Style.FILL
  }
  private val gripBarPaint = Paint(Paint.ANTI_ALIAS_FLAG).apply {
    color = 0xFF4A5260.toInt()
    style = Paint.Style.STROKE
    strokeWidth = dp(2.2f)
    strokeCap = Paint.Cap.ROUND
  }
  private val closeBgPaint = Paint(Paint.ANTI_ALIAS_FLAG).apply { color = 0xCC1E2026.toInt() }
  private val closeCrossPaint = Paint(Paint.ANTI_ALIAS_FLAG).apply {
    color = 0xFFFFFFFF.toInt()
    style = Paint.Style.STROKE
    strokeWidth = dp(2f)
    strokeCap = Paint.Cap.ROUND
  }
  private val cursorFill = Paint(Paint.ANTI_ALIAS_FLAG).apply { color = 0xFFFFFFFF.toInt() }
  private val cursorStroke = Paint(Paint.ANTI_ALIAS_FLAG).apply {
    style = Paint.Style.STROKE
    strokeWidth = dp(1.6f)
    strokeJoin = Paint.Join.ROUND
    color = 0xFF1F2430.toInt()
  }

  private val bodyRect = RectF()
  private val wheelRect = RectF()
  private val gripRect = RectF()
  private val clipPath = Path()
  private val arrowPath = Path()
  private val triPath = Path()

  private val cursorX: Float get() = bodyX - cursorOffsetX
  private val cursorY: Float get() = bodyY + cursorOffsetY

  fun setExpanded(open: Boolean) {
    if (expanded == open) return
    releaseActiveButton()
    expanded = open
    if (open) {
      ensureInitialized()
      // Position the mouse comfortably near center-right if off-screen.
      if (bodyX <= 0f && bodyY <= 0f) {
        bodyX = (width * 0.62f).coerceIn(cursorOffsetX + dp(12f), max(cursorOffsetX + dp(12f), width - mouseWidth - dp(48f)))
        bodyY = (height * 0.44f).coerceIn(dp(24f), max(dp(24f), height - mouseHeight - dp(24f)))
      }
      clampBodyAndUpdatePan(animatePan = true)
      onHoverScreen(cursorX, cursorY)
    } else {
      panX = 0f
      panY = 0f
      onViewportPan(0f, 0f, true)
    }
    onExpandedChanged(open)
    invalidate()
  }

  fun toggle() = setExpanded(!expanded)

  fun releaseAll() {
    releaseActiveButton()
    activeZone = Zone.NONE
    activePointerId = -1
    if (panX != 0f || panY != 0f) {
      panX = 0f
      panY = 0f
      onViewportPan(0f, 0f, false)
    }
  }

  override fun onSizeChanged(w: Int, h: Int, oldw: Int, oldh: Int) {
    super.onSizeChanged(w, h, oldw, oldh)
    if (w <= 0 || h <= 0) return
    if (!initialized) {
      initialized = true
      ballX = w - dp(92f)
      ballY = h * 0.52f
      bodyX = w * 0.60f
      bodyY = h * 0.42f
    } else {
      ballX = ballX.coerceIn(ballRadius + dp(8f), w - ballRadius - dp(8f))
      ballY = ballY.coerceIn(ballRadius + dp(8f), h - ballRadius - dp(8f))
      if (expanded) clampBodyAndUpdatePan(animatePan = false)
    }
  }

  private fun ensureInitialized() {
    if (!initialized && width > 0 && height > 0) {
      initialized = true
      ballX = width - dp(92f)
      ballY = height * 0.52f
      bodyX = width * 0.60f
      bodyY = height * 0.42f
    }
  }

  private fun updateRects() {
    bodyRect.set(bodyX, bodyY, bodyX + mouseWidth, bodyY + mouseHeight)
    val wheelW = mouseWidth * 0.27f
    val wheelH = mouseHeight * 0.30f
    val cx = bodyRect.centerX()
    wheelRect.set(
      cx - wheelW / 2f,
      bodyRect.top + mouseHeight * 0.08f,
      cx + wheelW / 2f,
      bodyRect.top + mouseHeight * 0.08f + wheelH,
    )
    val gripSize = mouseWidth * 0.28f
    gripRect.set(
      cx - gripSize / 2f,
      bodyRect.centerY() - gripSize / 2f,
      cx + gripSize / 2f,
      bodyRect.centerY() + gripSize / 2f,
    )
  }

  private fun closeCenter(): Pair<Float, Float> {
    val cx = bodyX + mouseWidth + closeGap + closeRadius
    val cy = bodyY + closeRadius + dp(2f)
    return if (cx + closeRadius > width - dp(6f)) {
      (bodyX - closeGap - closeRadius) to (bodyY + mouseHeight - closeRadius)
    } else {
      cx to cy
    }
  }

  private fun hitTest(x: Float, y: Float): Zone {
    if (!expanded) {
      if (!showBallWhenCollapsed) return Zone.NONE
      val dist = hypot((x - ballX).toDouble(), (y - ballY).toDouble()).toFloat()
      return if (dist <= ballRadius + dp(8f)) Zone.BALL else Zone.NONE
    }
    updateRects()
    val (ccx, ccy) = closeCenter()
    if (hypot((x - ccx).toDouble(), (y - ccy).toDouble()) <= closeRadius + dp(10f)) {
      return Zone.CLOSE
    }
    if (!bodyRect.contains(x, y)) return Zone.NONE

    if (gripRect.contains(x, y) || y >= bodyRect.centerY()) {
      return Zone.GRIP
    }
    if (wheelRect.contains(x, y)) {
      return if (y < wheelRect.centerY()) Zone.WHEEL_UP else Zone.WHEEL_DOWN
    }
    return if (x < bodyRect.centerX()) Zone.LEFT else Zone.RIGHT
  }

  private fun clampBodyAndUpdatePan(animatePan: Boolean) {
    if (width <= 0 || height <= 0) return
    val minBodyX = cursorOffsetX + dp(4f)
    val maxBodyX = max(minBodyX, width - mouseWidth - dp(10f))
    val minBodyY = dp(8f)
    val maxBodyY = max(minBodyY, height - mouseHeight - dp(8f))

    bodyX = bodyX.coerceIn(minBodyX, maxBodyX)
    bodyY = bodyY.coerceIn(minBodyY, maxBodyY)

    // Counter-pan vertically as the mouse enters the lower half so the cursor
    // arrow (near body top) can reach the very bottom of the game screen.
    val maxPanUp = (mouseHeight - cursorOffsetY + dp(16f)).coerceAtMost(height * 0.42f)
    val panStartY = height * 0.42f
    val verticalProgress = if (maxBodyY > panStartY) {
      ((bodyY - panStartY) / (maxBodyY - panStartY)).coerceIn(0f, 1f)
    } else {
      0f
    }
    val nextPanY = -verticalProgress * maxPanUp

    // Mild horizontal counter-pan near the right edge so the cursor can reach
    // the rightmost game pixels without the chassis clipping off screen.
    val maxPanLeft = (mouseWidth + cursorOffsetX + dp(12f)).coerceAtMost(width * 0.25f)
    val panStartX = width * 0.62f
    val horizontalProgress = if (maxBodyX > panStartX) {
      ((bodyX - panStartX) / (maxBodyX - panStartX)).coerceIn(0f, 1f)
    } else {
      0f
    }
    val nextPanX = -horizontalProgress * maxPanLeft

    if (nextPanX != panX || nextPanY != panY) {
      panX = nextPanX
      panY = nextPanY
      onViewportPan(panX, panY, animatePan)
    }
  }

  private fun releaseActiveButton() {
    if (activeMouseBtn != 0) {
      onMouseButton(activeMouseBtn, false, cursorX, cursorY)
      activeMouseBtn = 0
    }
  }

  override fun onTouchEvent(event: MotionEvent): Boolean {
    when (event.actionMasked) {
      MotionEvent.ACTION_DOWN -> {
        val zone = hitTest(event.x, event.y)
        if (zone == Zone.NONE) return false
        activeZone = zone
        activePointerId = event.getPointerId(0)
        downX = event.x
        downY = event.y
        lastX = event.x
        lastY = event.y
        moved = false
        wheelAccum = 0f

        when (zone) {
          Zone.LEFT -> {
            activeMouseBtn = 1
            onMouseButton(1, true, cursorX, cursorY)
          }
          Zone.RIGHT -> {
            activeMouseBtn = 2
            onMouseButton(2, true, cursorX, cursorY)
          }
          else -> Unit
        }
        invalidate()
        return true
      }

      MotionEvent.ACTION_MOVE -> {
        val idx = event.findPointerIndex(activePointerId)
        if (idx < 0) return false
        val x = event.getX(idx)
        val y = event.getY(idx)
        val dx = x - lastX
        val dy = y - lastY
        lastX = x
        lastY = y
        if (!moved && hypot((x - downX).toDouble(), (y - downY).toDouble()) > touchSlop) {
          moved = true
        }

        when (activeZone) {
          Zone.BALL -> {
            if (moved) {
              ballX = (ballX + dx).coerceIn(ballRadius + dp(8f), width - ballRadius - dp(8f))
              ballY = (ballY + dy).coerceIn(ballRadius + dp(8f), height - ballRadius - dp(8f))
              invalidate()
            }
          }
          Zone.GRIP -> {
            bodyX += dx
            bodyY += dy
            clampBodyAndUpdatePan(animatePan = false)
            onHoverScreen(cursorX, cursorY)
            invalidate()
          }
          Zone.LEFT -> {
            // Allow dragging the mouse while holding left button (selection/drag in games).
            if (moved) {
              bodyX += dx
              bodyY += dy
              clampBodyAndUpdatePan(animatePan = false)
              onMouseDragMove(1, cursorX, cursorY)
              invalidate()
            }
          }
          Zone.WHEEL_UP, Zone.WHEEL_DOWN -> {
            wheelAccum += dy
            val step = dp(18f)
            while (wheelAccum >= step) {
              wheelAccum -= step
              onWheel(-120)
            }
            while (wheelAccum <= -step) {
              wheelAccum += step
              onWheel(120)
            }
          }
          else -> Unit
        }
        return true
      }

      MotionEvent.ACTION_UP, MotionEvent.ACTION_CANCEL -> {
        val zone = activeZone
        val wasCancel = event.actionMasked == MotionEvent.ACTION_CANCEL
        activeZone = Zone.NONE
        activePointerId = -1

        when (zone) {
          Zone.BALL -> {
            if (!wasCancel && !moved) setExpanded(true)
          }
          Zone.CLOSE -> {
            if (!wasCancel && !moved) setExpanded(false)
          }
          Zone.LEFT, Zone.RIGHT -> {
            releaseActiveButton()
          }
          Zone.WHEEL_UP -> {
            if (!wasCancel && !moved) onWheel(120)
          }
          Zone.WHEEL_DOWN -> {
            if (!wasCancel && !moved) onWheel(-120)
          }
          else -> Unit
        }
        invalidate()
        return true
      }
    }
    return false
  }

  override fun onDraw(canvas: Canvas) {
    super.onDraw(canvas)
    if (!expanded) {
      if (showBallWhenCollapsed && initialized) {
        drawFloatingBall(canvas)
      }
      return
    }
    updateRects()
    drawMouseChassis(canvas)
    drawCursorArrow(canvas)
    drawCloseBadge(canvas)
  }

  private fun drawFloatingBall(canvas: Canvas) {
    canvas.drawCircle(ballX, ballY, ballRadius, ballFill)
    canvas.drawCircle(ballX, ballY, ballRadius, ballStroke)
    // Minimal mouse icon inside the ball.
    val mw = dp(15f)
    val mh = dp(21f)
    val rect = RectF(ballX - mw / 2f, ballY - mh / 2f, ballX + mw / 2f, ballY + mh / 2f)
    canvas.drawRoundRect(rect, mw / 2f, mw / 2f, whiteFill)
    // Scroll wheel dot.
    canvas.drawRoundRect(
      RectF(ballX - dp(1.5f), rect.top + dp(4f), ballX + dp(1.5f), rect.top + dp(9f)),
      dp(1.5f),
      dp(1.5f),
      ballWheelPaint,
    )
  }

  private fun drawMouseChassis(canvas: Canvas) {
    val corner = mouseWidth * 0.42f
    val midY = bodyRect.centerY()
    val midX = bodyRect.centerX()

    canvas.save()
    clipPath.reset()
    clipPath.addRoundRect(bodyRect, corner, corner, Path.Direction.CW)
    canvas.clipPath(clipPath)

    // Base body fill.
    canvas.drawRect(bodyRect, bodyFill)

    // Highlight left / right button when pressed.
    if (activeZone == Zone.LEFT) {
      canvas.drawRect(bodyRect.left, bodyRect.top, midX, midY, bodyPressedFill)
    } else if (activeZone == Zone.RIGHT) {
      canvas.drawRect(midX, bodyRect.top, bodyRect.right, midY, bodyPressedFill)
    }

    // Bottom drag half highlights blue when dragging (matching UU Remote screenshot 1).
    if (activeZone == Zone.GRIP) {
      canvas.drawRect(bodyRect.left, midY, bodyRect.right, bodyRect.bottom, bodyActiveFill)
    }

    // Center divider lines.
    canvas.drawLine(bodyRect.left, midY, bodyRect.right, midY, dividerPaint)
    canvas.drawLine(midX, bodyRect.top, midX, midY, dividerPaint)
    canvas.restore()

    // Outer chassis outline.
    canvas.drawRoundRect(bodyRect, corner, corner, bodyStroke)

    // Scroll wheel capsule (top center) with up/down triangles.
    val wheelRadius = wheelRect.width() / 2f
    canvas.drawRoundRect(wheelRect, wheelRadius, wheelRadius, wheelFill)
    canvas.drawRoundRect(wheelRect, wheelRadius, wheelRadius, bodyStroke)

    val triSize = dp(4.5f)
    val cx = wheelRect.centerX()
    // Up triangle.
    val upY = wheelRect.top + wheelRect.height() * 0.28f
    triPath.reset()
    triPath.moveTo(cx, upY - triSize * 0.7f)
    triPath.lineTo(cx - triSize, upY + triSize * 0.7f)
    triPath.lineTo(cx + triSize, upY + triSize * 0.7f)
    triPath.close()
    canvas.drawPath(triPath, iconPaint)

    // Down triangle.
    val downY = wheelRect.bottom - wheelRect.height() * 0.28f
    triPath.reset()
    triPath.moveTo(cx, downY + triSize * 0.7f)
    triPath.lineTo(cx - triSize, downY - triSize * 0.7f)
    triPath.lineTo(cx + triSize, downY - triSize * 0.7f)
    triPath.close()
    canvas.drawPath(triPath, iconPaint)

    // Center drag grip square (`=`).
    val gripCorner = dp(7f)
    canvas.drawRoundRect(gripRect, gripCorner, gripCorner, wheelFill)
    canvas.drawRoundRect(gripRect, gripCorner, gripCorner, bodyStroke)
    val barHalf = gripRect.width() * 0.22f
    val barOffset = dp(3f)
    canvas.drawLine(
      gripRect.centerX() - barHalf,
      gripRect.centerY() - barOffset,
      gripRect.centerX() + barHalf,
      gripRect.centerY() - barOffset,
      gripBarPaint,
    )
    canvas.drawLine(
      gripRect.centerX() - barHalf,
      gripRect.centerY() + barOffset,
      gripRect.centerX() + barHalf,
      gripRect.centerY() + barOffset,
      gripBarPaint,
    )
  }

  private fun drawCursorArrow(canvas: Canvas) {
    val x = cursorX
    val y = cursorY
    val s = dp(1.0f)
    arrowPath.reset()
    arrowPath.moveTo(x, y)
    arrowPath.lineTo(x, y + 18f * s)
    arrowPath.lineTo(x + 4.8f * s, y + 13.8f * s)
    arrowPath.lineTo(x + 8.4f * s, y + 20.4f * s)
    arrowPath.lineTo(x + 11.2f * s, y + 18.8f * s)
    arrowPath.lineTo(x + 7.6f * s, y + 12.2f * s)
    arrowPath.lineTo(x + 13.8f * s, y + 12.2f * s)
    arrowPath.close()
    canvas.drawPath(arrowPath, cursorFill)
    canvas.drawPath(arrowPath, cursorStroke)
  }

  private fun drawCloseBadge(canvas: Canvas) {
    val (cx, cy) = closeCenter()
    canvas.drawCircle(cx, cy, closeRadius, closeBgPaint)
    canvas.drawCircle(cx, cy, closeRadius, ballStroke)
    val r = dp(4.8f)
    canvas.drawLine(cx - r, cy - r, cx + r, cy + r, closeCrossPaint)
    canvas.drawLine(cx + r, cy - r, cx - r, cy + r, closeCrossPaint)
  }

  private fun dp(v: Float): Float = v * density
}
