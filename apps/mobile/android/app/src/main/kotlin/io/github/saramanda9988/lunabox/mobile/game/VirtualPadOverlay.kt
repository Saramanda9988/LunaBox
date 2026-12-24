package io.github.saramanda9988.lunabox.mobile.game

import android.annotation.SuppressLint
import android.content.Context
import android.graphics.Canvas
import android.graphics.Paint
import android.graphics.Path
import android.graphics.RectF
import android.graphics.Typeface
import android.view.MotionEvent
import android.view.View
import org.json.JSONArray
import org.json.JSONObject
import kotlin.math.abs
import kotlin.math.hypot
import kotlin.math.min

enum class PadPreset(val id: String, val label: String) {
  STANDARD("standard", "键鼠全套"),
  GALGAME("galgame", "视觉小说"),
}

enum class PadControlKind { KEY, DPAD_WASD, SCROLL_WHEEL, MOUSE_LEFT, MOUSE_RIGHT }

data class PadControl(
  val id: String,
  val label: String,
  val kind: PadControlKind,
  val vk: Int = 0,
  var nx: Float, // normalized center X (0..1)
  var ny: Float, // normalized center Y (0..1)
  var radiusDp: Float = 26f,
) {
  fun toJson(): JSONObject = JSONObject()
    .put("id", id)
    .put("label", label)
    .put("kind", kind.name)
    .put("vk", vk)
    .put("nx", nx.toDouble())
    .put("ny", ny.toDouble())
    .put("radiusDp", radiusDp.toDouble())

  companion object {
    fun fromJson(obj: JSONObject): PadControl = PadControl(
      id = obj.getString("id"),
      label = obj.getString("label"),
      kind = runCatching { PadControlKind.valueOf(obj.getString("kind")) }
        .getOrDefault(PadControlKind.KEY),
      vk = obj.optInt("vk", 0),
      nx = obj.optDouble("nx", 0.5).toFloat().coerceIn(0.03f, 0.97f),
      ny = obj.optDouble("ny", 0.5).toFloat().coerceIn(0.05f, 0.95f),
      radiusDp = obj.optDouble("radiusDp", 26.0).toFloat().coerceIn(18f, 96f),
    )
  }
}

/**
 * Tyranor-Next inspired normalized-coordinate virtual key-mapping overlay
 * styled after UU Remote's translucent dark circular buttons, WASD directional
 * pad, mouse L/R triggers, and scroll wheel pill.
 *
 * Supports multi-touch simultaneous inputs and an interactive Edit Mode to
 * reposition or resize controls and persist layouts per game.
 */
@SuppressLint("ViewConstructor")
class VirtualPadOverlay(
  context: Context,
  private val profileKey: String,
  private val onKey: (vk: Int, down: Boolean) -> Unit,
  private val onMouseClick: (button: Int) -> Unit,
  private val onWheel: (delta: Int) -> Unit,
  private val onEditModeChanged: (Boolean) -> Unit = {},
) : View(context) {

  private val density = resources.displayMetrics.density
  private val prefs = context.getSharedPreferences(PREFS_NAME, Context.MODE_PRIVATE)

  var preset: PadPreset = loadPreset()
    private set

  private var controls: MutableList<PadControl> = loadControls(preset)

  var padEnabled: Boolean = false
    set(value) {
      if (field == value) return
      if (!value) {
        releaseAllInputs()
        setEditMode(false)
      }
      field = value
      visibility = if (value) VISIBLE else GONE
      invalidate()
    }

  var editMode: Boolean = false
    private set

  private var selectedControlId: String? = null
  private var dragPointerId = -1
  private var dragLastX = 0f
  private var dragLastY = 0f

  // Active multi-touch pointer -> control ID mapping.
  private val pointerBindings = HashMap<Int, String>()
  private val wheelLastY = HashMap<Int, Float>()
  private val wheelAccum = HashMap<Int, Float>()
  private val dpadActiveKeys = HashSet<Int>()
  private val pressedControlIds = HashSet<String>()

  // Paints.
  private val btnFill = Paint(Paint.ANTI_ALIAS_FLAG).apply { color = 0x9912141A.toInt() }
  private val btnPressedFill = Paint(Paint.ANTI_ALIAS_FLAG).apply { color = 0xCC3B82F6.toInt() }
  private val btnStroke = Paint(Paint.ANTI_ALIAS_FLAG).apply {
    style = Paint.Style.STROKE
    strokeWidth = dp(1.25f)
    color = 0x66FFFFFF
  }
  private val btnEditStroke = Paint(Paint.ANTI_ALIAS_FLAG).apply {
    style = Paint.Style.STROKE
    strokeWidth = dp(2f)
    color = 0xFF60A5FA.toInt()
  }
  private val dpadRingFill = Paint(Paint.ANTI_ALIAS_FLAG).apply { color = 0x7A12141A.toInt() }
  private val dpadCenterFill = Paint(Paint.ANTI_ALIAS_FLAG).apply { color = 0x80282C36.toInt() }
  private val labelPaint = Paint(Paint.ANTI_ALIAS_FLAG).apply {
    color = 0xFFF4F6FA.toInt()
    textAlign = Paint.Align.CENTER
    typeface = Typeface.create(Typeface.DEFAULT, Typeface.BOLD)
  }
  private val mouseIconWhite = Paint(Paint.ANTI_ALIAS_FLAG).apply { color = 0xFFF4F6FA.toInt() }
  private val mouseIconAccent = Paint(Paint.ANTI_ALIAS_FLAG).apply { color = 0xFF60A5FA.toInt() }
  private val mouseIconOutline = Paint(Paint.ANTI_ALIAS_FLAG).apply {
    style = Paint.Style.STROKE
    strokeWidth = dp(1.4f)
    color = 0xFF2B303A.toInt()
  }
  private val triPaint = Paint(Paint.ANTI_ALIAS_FLAG).apply {
    color = 0xFF1A1D24.toInt()
    style = Paint.Style.FILL
  }
  private val clipPath = Path()
  private val triPath = Path()

  init {
    visibility = GONE
  }

  fun setPreset(next: PadPreset) {
    if (preset == next) return
    releaseAllInputs()
    preset = next
    prefs.edit().putString("${profileKey}_preset", next.id).apply()
    controls = loadControls(next)
    selectedControlId = null
    invalidate()
  }

  fun setEditMode(editing: Boolean) {
    if (editMode == editing) return
    releaseAllInputs()
    editMode = editing
    if (!editing) {
      selectedControlId = null
      saveControls()
    } else if (!padEnabled) {
      padEnabled = true
    }
    onEditModeChanged(editing)
    invalidate()
  }

  fun resizeSelected(deltaDp: Float) {
    val id = selectedControlId ?: return
    val ctrl = controls.firstOrNull { it.id == id } ?: return
    val minR = if (ctrl.kind == PadControlKind.DPAD_WASD) 52f else 18f
    val maxR = if (ctrl.kind == PadControlKind.DPAD_WASD) 104f else 44f
    ctrl.radiusDp = (ctrl.radiusDp + deltaDp).coerceIn(minR, maxR)
    saveControls()
    invalidate()
  }

  fun resetToDefaults() {
    releaseAllInputs()
    controls = defaultControls(preset)
    selectedControlId = null
    saveControls()
    invalidate()
  }

  fun releaseAllInputs() {
    for (ctrlId in pressedControlIds.toList()) {
      val ctrl = controls.firstOrNull { it.id == ctrlId } ?: continue
      if (ctrl.kind == PadControlKind.KEY && ctrl.vk != 0) {
        onKey(ctrl.vk, false)
      }
    }
    pressedControlIds.clear()
    for (vk in dpadActiveKeys.toList()) {
      onKey(vk, false)
    }
    dpadActiveKeys.clear()
    pointerBindings.clear()
    wheelLastY.clear()
    wheelAccum.clear()
    invalidate()
  }

  private fun centerOf(c: PadControl): Pair<Float, Float> = (c.nx * width) to (c.ny * height)

  private fun hitTestControl(x: Float, y: Float): PadControl? {
    for (c in controls.asReversed()) {
      val (cx, cy) = centerOf(c)
      val r = dp(c.radiusDp)
      val hit = if (c.kind == PadControlKind.SCROLL_WHEEL) {
        abs(x - cx) <= r * 0.72f + dp(6f) && abs(y - cy) <= r * 1.15f + dp(6f)
      } else {
        hypot((x - cx).toDouble(), (y - cy).toDouble()) <= r + dp(6f)
      }
      if (hit) return c
    }
    return null
  }

  override fun onTouchEvent(event: MotionEvent): Boolean {
    if (!padEnabled || width <= 0 || height <= 0) return false
    if (editMode) return handleEditTouch(event)
    return handlePlayTouch(event)
  }

  private fun handleEditTouch(event: MotionEvent): Boolean {
    when (event.actionMasked) {
      MotionEvent.ACTION_DOWN -> {
        val hit = hitTestControl(event.x, event.y)
        selectedControlId = hit?.id
        if (hit != null) {
          dragPointerId = event.getPointerId(0)
          dragLastX = event.x
          dragLastY = event.y
        }
        invalidate()
        return true
      }
      MotionEvent.ACTION_MOVE -> {
        val id = selectedControlId ?: return true
        val idx = event.findPointerIndex(dragPointerId)
        if (idx < 0) return true
        val x = event.getX(idx)
        val y = event.getY(idx)
        val dx = x - dragLastX
        val dy = y - dragLastY
        dragLastX = x
        dragLastY = y
        val ctrl = controls.firstOrNull { it.id == id } ?: return true
        ctrl.nx = ((ctrl.nx * width + dx) / width).coerceIn(0.04f, 0.96f)
        ctrl.ny = ((ctrl.ny * height + dy) / height).coerceIn(0.06f, 0.94f)
        invalidate()
        return true
      }
      MotionEvent.ACTION_UP, MotionEvent.ACTION_CANCEL -> {
        dragPointerId = -1
        saveControls()
        return true
      }
    }
    return true
  }

  private fun handlePlayTouch(event: MotionEvent): Boolean {
    when (event.actionMasked) {
      MotionEvent.ACTION_DOWN, MotionEvent.ACTION_POINTER_DOWN -> {
        val idx = event.actionIndex
        val pid = event.getPointerId(idx)
        val x = event.getX(idx)
        val y = event.getY(idx)
        val hit = hitTestControl(x, y) ?: return pointerBindings.isNotEmpty()
        pointerBindings[pid] = hit.id
        pressedControlIds.add(hit.id)
        when (hit.kind) {
          PadControlKind.KEY -> if (hit.vk != 0) onKey(hit.vk, true)
          PadControlKind.DPAD_WASD -> updateDpadFromPoint(hit, x, y)
          PadControlKind.SCROLL_WHEEL -> {
            wheelLastY[pid] = y
            wheelAccum[pid] = 0f
          }
          PadControlKind.MOUSE_LEFT -> onMouseClick(1)
          PadControlKind.MOUSE_RIGHT -> onMouseClick(2)
        }
        invalidate()
        return true
      }

      MotionEvent.ACTION_MOVE -> {
        if (pointerBindings.isEmpty()) return false
        for (i in 0 until event.pointerCount) {
          val pid = event.getPointerId(i)
          val ctrlId = pointerBindings[pid] ?: continue
          val ctrl = controls.firstOrNull { it.id == ctrlId } ?: continue
          val x = event.getX(i)
          val y = event.getY(i)
          when (ctrl.kind) {
            PadControlKind.DPAD_WASD -> updateDpadFromPoint(ctrl, x, y)
            PadControlKind.SCROLL_WHEEL -> {
              val prevY = wheelLastY[pid] ?: y
              wheelLastY[pid] = y
              var acc = (wheelAccum[pid] ?: 0f) + (y - prevY)
              val step = dp(18f)
              while (acc >= step) {
                acc -= step
                onWheel(-120)
              }
              while (acc <= -step) {
                acc += step
                onWheel(120)
              }
              wheelAccum[pid] = acc
            }
            else -> Unit
          }
        }
        invalidate()
        return true
      }

      MotionEvent.ACTION_POINTER_UP, MotionEvent.ACTION_UP -> {
        val idx = event.actionIndex
        val pid = event.getPointerId(idx)
        val ctrlId = pointerBindings.remove(pid) ?: return pointerBindings.isNotEmpty()
        val ctrl = controls.firstOrNull { it.id == ctrlId }
        val stillHeld = pointerBindings.values.contains(ctrlId)
        if (!stillHeld) {
          pressedControlIds.remove(ctrlId)
          when (ctrl?.kind) {
            PadControlKind.KEY -> if (ctrl.vk != 0) onKey(ctrl.vk, false)
            PadControlKind.DPAD_WASD -> clearDpadKeys()
            PadControlKind.SCROLL_WHEEL -> {
              val prevAccum = abs(wheelAccum.remove(pid) ?: 0f)
              wheelLastY.remove(pid)
              if (prevAccum < dp(8f)) {
                val (_, cy) = centerOf(ctrl)
                onWheel(if (event.getY(idx) < cy) 120 else -120)
              }
            }
            else -> Unit
          }
        }
        invalidate()
        return true
      }

      MotionEvent.ACTION_CANCEL -> {
        releaseAllInputs()
        return true
      }
    }
    return pointerBindings.isNotEmpty()
  }

  private fun updateDpadFromPoint(ctrl: PadControl, x: Float, y: Float) {
    val (cx, cy) = centerOf(ctrl)
    val dx = x - cx
    val dy = y - cy
    val deadzone = dp(ctrl.radiusDp) * 0.22f
    val desired = HashSet<Int>(2)
    if (hypot(dx.toDouble(), dy.toDouble()) >= deadzone) {
      if (dy < -deadzone * 0.6f) desired.add(VK_W)
      if (dy > deadzone * 0.6f) desired.add(VK_S)
      if (dx < -deadzone * 0.6f) desired.add(VK_A)
      if (dx > deadzone * 0.6f) desired.add(VK_D)
    }
    for (vk in dpadActiveKeys.toList()) {
      if (vk !in desired) {
        dpadActiveKeys.remove(vk)
        onKey(vk, false)
      }
    }
    for (vk in desired) {
      if (dpadActiveKeys.add(vk)) {
        onKey(vk, true)
      }
    }
  }

  private fun clearDpadKeys() {
    for (vk in dpadActiveKeys.toList()) {
      onKey(vk, false)
    }
    dpadActiveKeys.clear()
  }

  override fun onDraw(canvas: Canvas) {
    super.onDraw(canvas)
    if (!padEnabled || width <= 0 || height <= 0) return

    for (ctrl in controls) {
      val (cx, cy) = centerOf(ctrl)
      val r = dp(ctrl.radiusDp)
      val pressed = ctrl.id in pressedControlIds
      val selected = editMode && ctrl.id == selectedControlId

      when (ctrl.kind) {
        PadControlKind.DPAD_WASD -> drawDpad(canvas, cx, cy, r, selected)
        PadControlKind.SCROLL_WHEEL -> drawScrollWheel(canvas, cx, cy, r, pressed, selected)
        PadControlKind.MOUSE_LEFT -> drawMouseKey(canvas, cx, cy, r, isRight = false, pressed = pressed, selected = selected)
        PadControlKind.MOUSE_RIGHT -> drawMouseKey(canvas, cx, cy, r, isRight = true, pressed = pressed, selected = selected)
        PadControlKind.KEY -> drawCircleKey(canvas, cx, cy, r, ctrl.label, pressed, selected)
      }
    }
  }

  private fun drawCircleKey(
    canvas: Canvas,
    cx: Float,
    cy: Float,
    r: Float,
    label: String,
    pressed: Boolean,
    selected: Boolean,
  ) {
    canvas.drawCircle(cx, cy, r, if (pressed) btnPressedFill else btnFill)
    canvas.drawCircle(cx, cy, r, if (selected) btnEditStroke else btnStroke)
    val fontSize = when {
      label.length <= 2 -> r * 0.62f
      label.length <= 4 -> r * 0.50f
      else -> r * 0.42f
    }.coerceIn(dp(10f), dp(18f))
    labelPaint.textSize = fontSize
    val baseline = cy - (labelPaint.descent() + labelPaint.ascent()) / 2f
    canvas.drawText(label, cx, baseline, labelPaint)
  }

  private fun drawDpad(canvas: Canvas, cx: Float, cy: Float, r: Float, selected: Boolean) {
    canvas.drawCircle(cx, cy, r, dpadRingFill)
    canvas.drawCircle(cx, cy, r, if (selected) btnEditStroke else btnStroke)
    canvas.drawCircle(cx, cy, r * 0.30f, dpadCenterFill)
    canvas.drawCircle(cx, cy, r * 0.30f, btnStroke)

    val offset = r * 0.64f
    val textSize = (r * 0.25f).coerceIn(dp(12f), dp(19f))
    labelPaint.textSize = textSize
    val dyMid = -(labelPaint.descent() + labelPaint.ascent()) / 2f

    fun drawDir(text: String, vk: Int, x: Float, y: Float) {
      if (vk in dpadActiveKeys) {
        canvas.drawCircle(x, y, r * 0.23f, btnPressedFill)
      }
      canvas.drawText(text, x, y + dyMid, labelPaint)
    }
    drawDir("W", VK_W, cx, cy - offset)
    drawDir("S", VK_S, cx, cy + offset)
    drawDir("A", VK_A, cx - offset, cy)
    drawDir("D", VK_D, cx + offset, cy)
  }

  private fun drawScrollWheel(
    canvas: Canvas,
    cx: Float,
    cy: Float,
    r: Float,
    pressed: Boolean,
    selected: Boolean,
  ) {
    canvas.drawCircle(cx, cy, r, if (pressed) btnPressedFill else btnFill)
    canvas.drawCircle(cx, cy, r, if (selected) btnEditStroke else btnStroke)

    val pw = r * 0.58f
    val ph = r * 1.12f
    val pill = RectF(cx - pw / 2f, cy - ph / 2f, cx + pw / 2f, cy + ph / 2f)
    canvas.drawRoundRect(pill, pw / 2f, pw / 2f, mouseIconWhite)

    val tri = dp(3.6f)
    // Up triangle.
    val upY = pill.top + ph * 0.28f
    triPath.reset()
    triPath.moveTo(cx, upY - tri * 0.7f)
    triPath.lineTo(cx - tri, upY + tri * 0.7f)
    triPath.lineTo(cx + tri, upY + tri * 0.7f)
    triPath.close()
    canvas.drawPath(triPath, triPaint)

    // Down triangle.
    val downY = pill.bottom - ph * 0.28f
    triPath.reset()
    triPath.moveTo(cx, downY + tri * 0.7f)
    triPath.lineTo(cx - tri, downY - tri * 0.7f)
    triPath.lineTo(cx + tri, downY - tri * 0.7f)
    triPath.close()
    canvas.drawPath(triPath, triPaint)
  }

  private fun drawMouseKey(
    canvas: Canvas,
    cx: Float,
    cy: Float,
    r: Float,
    isRight: Boolean,
    pressed: Boolean,
    selected: Boolean,
  ) {
    canvas.drawCircle(cx, cy, r, if (pressed) btnPressedFill else btnFill)
    canvas.drawCircle(cx, cy, r, if (selected) btnEditStroke else btnStroke)

    val mw = r * 0.88f
    val mh = r * 1.18f
    val rect = RectF(cx - mw / 2f, cy - mh / 2f, cx + mw / 2f, cy + mh / 2f)
    val corner = mw * 0.44f

    canvas.save()
    clipPath.reset()
    clipPath.addRoundRect(rect, corner, corner, Path.Direction.CW)
    canvas.clipPath(clipPath)
    canvas.drawRect(rect, mouseIconWhite)
    // Highlight left or right half in soft blue (matching UU Remote screenshots 3 & 4).
    if (!isRight) {
      canvas.drawRect(rect.left, rect.top, rect.centerX(), rect.centerY(), mouseIconAccent)
    } else {
      canvas.drawRect(rect.centerX(), rect.top, rect.right, rect.centerY(), mouseIconAccent)
    }
    canvas.drawLine(rect.left, rect.centerY(), rect.right, rect.centerY(), mouseIconOutline)
    canvas.drawLine(rect.centerX(), rect.top, rect.centerX(), rect.centerY(), mouseIconOutline)
    canvas.restore()
    canvas.drawRoundRect(rect, corner, corner, mouseIconOutline)
  }

  private fun loadPreset(): PadPreset {
    val raw = prefs.getString("${profileKey}_preset", null)
    return PadPreset.entries.firstOrNull { it.id == raw } ?: PadPreset.STANDARD
  }

  private fun loadControls(targetPreset: PadPreset): MutableList<PadControl> {
    val raw = prefs.getString("${profileKey}_layout_${targetPreset.id}", null)
    if (!raw.isNullOrBlank()) {
      runCatching {
        val arr = JSONArray(raw)
        if (arr.length() > 0) {
          return MutableList(arr.length()) { PadControl.fromJson(arr.getJSONObject(it)) }
        }
      }
    }
    return defaultControls(targetPreset)
  }

  private fun saveControls() {
    val arr = JSONArray()
    controls.forEach { arr.put(it.toJson()) }
    prefs.edit().putString("${profileKey}_layout_${preset.id}", arr.toString()).apply()
  }

  private fun defaultControls(targetPreset: PadPreset): MutableList<PadControl> =
    when (targetPreset) {
      PadPreset.STANDARD -> mutableListOf(
        PadControl("esc", "Esc", PadControlKind.KEY, 0x1B, 0.11f, 0.09f, 24f),
        PadControl("wheel", "↕", PadControlKind.SCROLL_WHEEL, 0, 0.11f, 0.45f, 22f),
        PadControl("wasd", "WASD", PadControlKind.DPAD_WASD, 0, 0.20f, 0.74f, 68f),
        PadControl("alt", "Alt", PadControlKind.KEY, 0xA4, 0.32f, 0.89f, 21f),
        PadControl("ctrl", "Ctrl", PadControlKind.KEY, 0x11, 0.38f, 0.89f, 21f),
        PadControl("m_left", "L", PadControlKind.MOUSE_LEFT, 0, 0.77f, 0.75f, 22f),
        PadControl("m_right", "R", PadControlKind.MOUSE_RIGHT, 0, 0.83f, 0.75f, 22f),
        PadControl("space", "Space", PadControlKind.KEY, 0x20, 0.79f, 0.88f, 25f),
        PadControl("enter", "Enter", PadControlKind.KEY, 0x0D, 0.86f, 0.88f, 25f),
        PadControl("k1", "1", PadControlKind.KEY, '1'.code, 0.88f, 0.28f, 21f),
        PadControl("k2", "2", PadControlKind.KEY, '2'.code, 0.88f, 0.38f, 21f),
        PadControl("k3", "3", PadControlKind.KEY, '3'.code, 0.88f, 0.48f, 21f),
        PadControl("k4", "4", PadControlKind.KEY, '4'.code, 0.88f, 0.58f, 21f),
      )
      PadPreset.GALGAME -> mutableListOf(
        PadControl("esc", "Esc", PadControlKind.KEY, 0x1B, 0.10f, 0.10f, 24f),
        PadControl("wheel", "↕", PadControlKind.SCROLL_WHEEL, 0, 0.10f, 0.46f, 23f),
        PadControl("ctrl", "Ctrl", PadControlKind.KEY, 0x11, 0.12f, 0.85f, 26f),
        PadControl("hide", "H", PadControlKind.KEY, 'H'.code, 0.21f, 0.85f, 23f),
        PadControl("auto", "A", PadControlKind.KEY, 'A'.code, 0.29f, 0.85f, 23f),
        PadControl("m_left", "L", PadControlKind.MOUSE_LEFT, 0, 0.77f, 0.72f, 24f),
        PadControl("m_right", "R", PadControlKind.MOUSE_RIGHT, 0, 0.85f, 0.72f, 24f),
        PadControl("space", "Space", PadControlKind.KEY, 0x20, 0.77f, 0.86f, 26f),
        PadControl("enter", "Enter", PadControlKind.KEY, 0x0D, 0.86f, 0.86f, 26f),
      )
    }

  private fun dp(v: Float): Float = v * density

  companion object {
    private const val PREFS_NAME = "lunabox_virtual_pad_profiles"
    private const val VK_W = 'W'.code
    private const val VK_A = 'A'.code
    private const val VK_S = 'S'.code
    private const val VK_D = 'D'.code
  }
}
