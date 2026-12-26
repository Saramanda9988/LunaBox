package io.github.saramanda9988.lunabox.mobile.game

import android.annotation.SuppressLint
import android.content.Context
import android.graphics.Canvas
import android.graphics.Paint
import android.graphics.Typeface
import android.graphics.drawable.GradientDrawable
import android.util.TypedValue
import android.view.Gravity
import android.view.MotionEvent
import android.view.View
import android.view.ViewConfiguration
import android.view.WindowInsets
import android.view.animation.DecelerateInterpolator
import android.widget.FrameLayout
import android.widget.LinearLayout
import android.widget.ScrollView
import android.widget.TextView
import io.umeshu.runtime.FastForwardMode
import io.umeshu.runtime.ScalingMode
import io.umeshu.runtime.TouchMode
import io.umeshu.runtime.UpscalerMode
import kotlin.math.abs
import kotlin.math.max
import kotlin.math.roundToInt

/**
 * Right-edge floating action ball (matching UU Remote's sliders sphere),
 * expandable right-side control & performance HUD drawer, optional top-left
 * compact telemetry pill, and top edit-mode bar for virtual pad customization.
 */
@SuppressLint("ViewConstructor")
class GameSidebarDrawer(
  context: Context,
  private val gameTitle: String,
  private val onToggleMouse: () -> Unit,
  private val onTogglePad: () -> Unit,
  private val onTogglePadEdit: () -> Unit,
  private val onCyclePadPreset: () -> Unit,
  private val onResizePadSelected: (Float) -> Unit,
  private val onResetPad: () -> Unit,
  private val onToggleKeyboard: () -> Unit,
  private val onToggleFastForward: () -> Unit,
  private val onCycleTouchMode: () -> Unit,
  private val onCycleScaling: () -> Unit,
  private val onCycleUpscaler: () -> Unit,
  private val onCycleFpsCap: () -> Unit,
  private val onCycleFastForwardMode: () -> Unit,
  private val onToggleFrameDedup: () -> Unit,
  private val onToggleDamageOverlay: () -> Unit,
  private val onExitGame: () -> Unit,
) : FrameLayout(context) {

  private val density = resources.displayMetrics.density
  private val touchSlop = ViewConfiguration.get(context).scaledTouchSlop.toFloat().coerceAtLeast(dp(6f))
  private val drawerWidthPx = dp(288)

  private var drawerOpen = false
  private var miniHudVisible = true

  private val scrim: View
  private val drawerPanel: LinearLayout
  private val actionBall: ActionBallView
  private val miniHudText: TextView
  private val editBar: LinearLayout

  // Live telemetry labels inside drawer.
  private lateinit var fpsValue: TextView
  private lateinit var powerValue: TextView
  private lateinit var cpuValue: TextView
  private lateinit var memValue: TextView
  private lateinit var tempBadge: TextView
  private lateinit var hudToggleChip: TextView

  // Quick control tile buttons.
  private lateinit var mouseTile: TextView
  private lateinit var padTile: TextView
  private lateinit var keyboardTile: TextView
  private lateinit var ffTile: TextView
  private lateinit var padEditBtn: TextView
  private lateinit var padPresetBtn: TextView

  // Live in-game settings rows.
  private lateinit var touchModeValue: TextView
  private lateinit var scalingValue: TextView
  private lateinit var upscalerValue: TextView
  private lateinit var fpsCapValue: TextView
  private lateinit var ffModeValue: TextView
  private lateinit var frameDedupValue: TextView
  private lateinit var damageOverlayValue: TextView

  init {
    // 1. Compact top-left live performance HUD pill (visible when drawer is closed).
    miniHudText = TextView(context).apply {
      text = "-- FPS"
      setTextColor(0xE6F4F6FA.toInt())
      setTextSize(TypedValue.COMPLEX_UNIT_SP, 11f)
      typeface = Typeface.MONOSPACE
      setPadding(dp(10), dp(4), dp(10), dp(4))
      background = panelBg(0x99101218.toInt(), dp(999f), 0x26FFFFFF)
    }
    addView(
      miniHudText,
      LayoutParams(LayoutParams.WRAP_CONTENT, LayoutParams.WRAP_CONTENT, Gravity.TOP or Gravity.START).apply {
        leftMargin = dp(14)
        topMargin = dp(10)
      },
    )

    // 2. Top-center virtual pad edit bar (visible only while editing virtual pad).
    editBar = buildEditBar()
    editBar.visibility = GONE
    addView(
      editBar,
      LayoutParams(LayoutParams.WRAP_CONTENT, LayoutParams.WRAP_CONTENT, Gravity.TOP or Gravity.CENTER_HORIZONTAL).apply {
        topMargin = dp(10)
      },
    )

    // 3. Right-edge floating action ball (sliders icon, draggable vertically).
    actionBall = ActionBallView(context).apply {
      var downY = 0f
      var downRawY = 0f
      var dragging = false
      setOnTouchListener { v, event ->
        when (event.actionMasked) {
          MotionEvent.ACTION_DOWN -> {
            downY = v.y
            downRawY = event.rawY
            dragging = false
            true
          }
          MotionEvent.ACTION_MOVE -> {
            val dy = event.rawY - downRawY
            if (!dragging && abs(dy) > touchSlop) dragging = true
            if (dragging) {
              val maxY = (this@GameSidebarDrawer.height - v.height - dp(16)).toFloat().coerceAtLeast(dp(16f))
              v.y = (downY + dy).coerceIn(dp(16f), maxY)
            }
            true
          }
          MotionEvent.ACTION_UP -> {
            if (!dragging) {
              setDrawerOpen(true)
              v.performClick()
            }
            true
          }
          else -> false
        }
      }
    }
    addView(
      actionBall,
      LayoutParams(dp(48), dp(48), Gravity.END or Gravity.CENTER_VERTICAL).apply {
        rightMargin = dp(14)
      },
    )

    // 4. Dimmed scrim behind drawer.
    scrim = View(context).apply {
      setBackgroundColor(0x80000000.toInt())
      alpha = 0f
      visibility = GONE
      setOnClickListener { setDrawerOpen(false) }
    }
    addView(scrim, LayoutParams(LayoutParams.MATCH_PARENT, LayoutParams.MATCH_PARENT))

    // 5. Right-side sliding control & performance drawer.
    drawerPanel = buildDrawerPanel().apply {
      visibility = GONE
      translationX = drawerWidthPx.toFloat()
    }
    addView(
      drawerPanel,
      LayoutParams(drawerWidthPx, LayoutParams.MATCH_PARENT, Gravity.END),
    )

    setOnApplyWindowInsetsListener { _, insets ->
      val cutout = insets.getInsetsIgnoringVisibility(WindowInsets.Type.displayCutout())
      (miniHudText.layoutParams as LayoutParams).apply {
        leftMargin = max(dp(14), cutout.left + dp(8))
        topMargin = max(dp(10), cutout.top + dp(6))
      }
      (actionBall.layoutParams as LayoutParams).apply {
        rightMargin = max(dp(14), cutout.right + dp(8))
      }
      drawerPanel.setPadding(0, 0, cutout.right, 0)
      requestLayout()
      insets
    }
  }

  fun isDrawerOpen(): Boolean = drawerOpen

  fun setDrawerOpen(open: Boolean) {
    if (drawerOpen == open) return
    drawerOpen = open
    if (open) {
      actionBall.visibility = GONE
      scrim.visibility = VISIBLE
      drawerPanel.visibility = VISIBLE
      scrim.animate().alpha(1f).setDuration(180).start()
      drawerPanel.animate()
        .translationX(0f)
        .setDuration(220)
        .setInterpolator(DecelerateInterpolator(2.2f))
        .start()
    } else {
      scrim.animate().alpha(0f).setDuration(160).withEndAction {
        if (!drawerOpen) scrim.visibility = GONE
      }.start()
      drawerPanel.animate()
        .translationX(drawerWidthPx.toFloat())
        .setDuration(180)
        .setInterpolator(DecelerateInterpolator(1.8f))
        .withEndAction {
          if (!drawerOpen) {
            drawerPanel.visibility = GONE
            actionBall.visibility = VISIBLE
          }
        }
        .start()
    }
  }

  fun updatePerformance(perf: PerfSnapshot) {
    miniHudText.text = perf.compactHudLine()
    miniHudText.visibility = if (miniHudVisible) VISIBLE else GONE
    fpsValue.text = "${perf.fps}"
    powerValue.text = perf.powerText()
    cpuValue.text = perf.cpuPercent?.let { "${it}%" } ?: "--"
    memValue.text = if (perf.appMemMb > 0) {
      "${perf.appMemMb} MB"
    } else if (perf.sysMemTotalGb > 0) {
      "${String.format("%.1f", perf.sysMemUsedGb)}G"
    } else {
      "--"
    }
    val tempParts = mutableListOf<String>()
    perf.batteryTempC?.let { tempParts.add("${String.format("%.1f", it)}°C") }
    perf.batteryPercent?.let { tempParts.add("$it%") }
    tempBadge.text = tempParts.joinToString(" · ").ifEmpty { "--" }
  }

  fun syncControlState(
    mouseOpen: Boolean,
    padOpen: Boolean,
    padEditing: Boolean,
    padPreset: PadPreset,
    fastForwardActive: Boolean,
    touchMode: TouchMode,
    scaling: ScalingMode,
    upscaler: UpscalerMode,
    fpsCap: Int,
    ffMode: FastForwardMode,
    frameDedup: Boolean,
    damageOverlay: Boolean,
  ) {
    styleToggleTile(mouseTile, if (mouseOpen) "虚拟鼠标 · 开" else "虚拟鼠标", mouseOpen)
    styleToggleTile(padTile, if (padOpen) "按键浮层 · 开" else "按键浮层", padOpen)
    styleToggleTile(ffTile, if (fastForwardActive) "快进 Ctrl · 开" else "快进 Ctrl", fastForwardActive)
    padPresetBtn.text = "方案: ${padPreset.label}"
    padEditBtn.text = if (padEditing) "完成键位编辑" else "编辑键位"
    editBar.visibility = if (padEditing) VISIBLE else GONE

    touchModeValue.text = when (touchMode) {
      TouchMode.DIRECT -> "直接点击"
      TouchMode.TRACKPAD -> "触控板"
    }
    scalingValue.text = when (scaling) {
      ScalingMode.FIT -> "等比适应"
      ScalingMode.INTEGER -> "整数倍"
      ScalingMode.STRETCH -> "拉伸铺满"
      ScalingMode.FILL -> "裁切铺满"
    }
    upscalerValue.text = when (upscaler) {
      UpscalerMode.OFF -> "关闭"
      UpscalerMode.FSR1 -> "FSR 1.0 (2x)"
      UpscalerMode.ANIME4K_FAST -> "Anime4K Fast"
    }
    fpsCapValue.text = if (fpsCap == 0) "不限" else "$fpsCap FPS"
    ffModeValue.text = when (ffMode) {
      FastForwardMode.HOLD -> "按住"
      FastForwardMode.TOGGLE -> "切换"
    }
    frameDedupValue.text = if (frameDedup) "开启" else "关闭"
    damageOverlayValue.text = if (damageOverlay) "开启" else "关闭"
  }

  private fun buildEditBar(): LinearLayout = LinearLayout(context).apply {
    orientation = LinearLayout.HORIZONTAL
    gravity = Gravity.CENTER_VERTICAL
    setPadding(dp(10), dp(6), dp(10), dp(6))
    background = panelBg(0xE614161D.toInt(), dp(999f), 0x33FFFFFF)

    fun actionBtn(label: String, accent: Boolean = false, onClick: () -> Unit) = TextView(context).apply {
      text = label
      setTextColor(if (accent) 0xFF0A0D12.toInt() else 0xFFF4F6FA.toInt())
      setTextSize(TypedValue.COMPLEX_UNIT_SP, 12f)
      typeface = Typeface.create(Typeface.DEFAULT, Typeface.BOLD)
      setPadding(dp(10), dp(5), dp(10), dp(5))
      background = panelBg(
        if (accent) 0xFF60A5FA.toInt() else 0x24FFFFFF,
        dp(999f),
        0x22FFFFFF,
      )
      setOnClickListener { onClick() }
    }

    addView(TextView(context).apply {
      text = "拖动调整键位"
      setTextColor(0xFFB4BCC8.toInt())
      setTextSize(TypedValue.COMPLEX_UNIT_SP, 12f)
      setPadding(dp(4), 0, dp(8), 0)
    })
    addView(actionBtn("缩小") { onResizePadSelected(-3f) }, lpMargin(start = dp(4)))
    addView(actionBtn("放大") { onResizePadSelected(3f) }, lpMargin(start = dp(6)))
    addView(actionBtn("重置") { onResetPad() }, lpMargin(start = dp(6)))
    addView(actionBtn("完成", accent = true) { onTogglePadEdit() }, lpMargin(start = dp(8)))
  }

  private fun buildDrawerPanel(): LinearLayout {
    val root = LinearLayout(context).apply {
      orientation = LinearLayout.VERTICAL
      background = GradientDrawable().apply {
        setColor(0xEB101218.toInt())
        setStroke(dp(1), 0x24FFFFFF)
      }
      isClickable = true
      isFocusable = true
    }

    // Header.
    val header = LinearLayout(context).apply {
      orientation = LinearLayout.HORIZONTAL
      gravity = Gravity.CENTER_VERTICAL
      setPadding(dp(16), dp(14), dp(12), dp(12))
      addView(
        TextView(context).apply {
          text = gameTitle
          maxLines = 1
          setTextColor(0xFFF4F6FA.toInt())
          setTextSize(TypedValue.COMPLEX_UNIT_SP, 14f)
          typeface = Typeface.create(Typeface.DEFAULT, Typeface.BOLD)
        },
        LinearLayout.LayoutParams(0, LayoutParams.WRAP_CONTENT, 1f),
      )
      addView(
        TextView(context).apply {
          text = "✕"
          setTextColor(0xFFB4BCC8.toInt())
          setTextSize(TypedValue.COMPLEX_UNIT_SP, 15f)
          gravity = Gravity.CENTER
          setPadding(dp(10), dp(4), dp(10), dp(4))
          setOnClickListener { setDrawerOpen(false) }
        },
      )
    }
    root.addView(header)
    root.addView(hairline())

    // Scrollable body.
    val scroll = ScrollView(context).apply {
      isVerticalScrollBarEnabled = false
    }
    val content = LinearLayout(context).apply {
      orientation = LinearLayout.VERTICAL
      setPadding(dp(14), dp(12), dp(14), dp(16))
    }

    // Section 1: Performance telemetry card.
    val perfHeader = LinearLayout(context).apply {
      orientation = LinearLayout.HORIZONTAL
      gravity = Gravity.CENTER_VERTICAL
      addView(sectionLabel("实时性能"), LinearLayout.LayoutParams(0, LayoutParams.WRAP_CONTENT, 1f))
      tempBadge = TextView(context).apply {
        text = "--"
        setTextColor(0xFF94A3B8.toInt())
        setTextSize(TypedValue.COMPLEX_UNIT_SP, 11.5f)
        typeface = Typeface.MONOSPACE
      }
      addView(tempBadge)
    }
    content.addView(perfHeader)

    val perfCard = LinearLayout(context).apply {
      orientation = LinearLayout.VERTICAL
      setPadding(dp(12), dp(10), dp(12), dp(10))
      background = panelBg(0xFF171A22.toInt(), dp(12f), 0x22FFFFFF)
    }
    val row1 = LinearLayout(context).apply { orientation = LinearLayout.HORIZONTAL }
    fpsValue = metricCell(row1, "帧率 FPS", "--")
    powerValue = metricCell(row1, "实时功耗", "--")
    perfCard.addView(row1)

    val row2 = LinearLayout(context).apply {
      orientation = LinearLayout.HORIZONTAL
      setPadding(0, dp(8), 0, 0)
    }
    cpuValue = metricCell(row2, "CPU 占用", "--")
    memValue = metricCell(row2, "内存占用", "--")
    perfCard.addView(row2)

    hudToggleChip = TextView(context).apply {
      text = "左上角性能浮窗 · 开"
      setTextColor(0xFF93C5FD.toInt())
      setTextSize(TypedValue.COMPLEX_UNIT_SP, 11.5f)
      gravity = Gravity.CENTER
      setPadding(dp(8), dp(6), dp(8), dp(6))
      background = panelBg(0x1F3B82F6, dp(8f), 0x443B82F6)
      setOnClickListener {
        miniHudVisible = !miniHudVisible
        miniHudText.visibility = if (miniHudVisible) VISIBLE else GONE
        text = if (miniHudVisible) "左上角性能浮窗 · 开" else "左上角性能浮窗 · 关"
        setTextColor(if (miniHudVisible) 0xFF93C5FD.toInt() else 0xFF9CA3AF.toInt())
        background = panelBg(
          if (miniHudVisible) 0x1F3B82F6 else 0x14FFFFFF,
          dp(8f),
          if (miniHudVisible) 0x443B82F6 else 0x22FFFFFF,
        )
      }
    }
    perfCard.addView(
      hudToggleChip,
      LinearLayout.LayoutParams(LayoutParams.MATCH_PARENT, LayoutParams.WRAP_CONTENT).apply {
        topMargin = dp(10)
      },
    )
    content.addView(
      perfCard,
      LinearLayout.LayoutParams(LayoutParams.MATCH_PARENT, LayoutParams.WRAP_CONTENT).apply {
        topMargin = dp(6)
      },
    )

    // Section 2: Quick overlay controls.
    content.addView(
      sectionLabel("快捷操作"),
      LinearLayout.LayoutParams(LayoutParams.MATCH_PARENT, LayoutParams.WRAP_CONTENT).apply {
        topMargin = dp(14)
        bottomMargin = dp(6)
      },
    )
    val gridRow1 = LinearLayout(context).apply { orientation = LinearLayout.HORIZONTAL }
    mouseTile = quickTile("虚拟鼠标") {
      setDrawerOpen(false)
      onToggleMouse()
    }
    padTile = quickTile("按键浮层") { onTogglePad() }
    gridRow1.addView(mouseTile, LinearLayout.LayoutParams(0, LayoutParams.WRAP_CONTENT, 1f).apply { rightMargin = dp(6) })
    gridRow1.addView(padTile, LinearLayout.LayoutParams(0, LayoutParams.WRAP_CONTENT, 1f))
    content.addView(gridRow1)

    val gridRow2 = LinearLayout(context).apply { orientation = LinearLayout.HORIZONTAL }
    keyboardTile = quickTile("软键盘") {
      setDrawerOpen(false)
      onToggleKeyboard()
    }
    ffTile = quickTile("快进 Ctrl") { onToggleFastForward() }
    gridRow2.addView(keyboardTile, LinearLayout.LayoutParams(0, LayoutParams.WRAP_CONTENT, 1f).apply { rightMargin = dp(6) })
    gridRow2.addView(ffTile, LinearLayout.LayoutParams(0, LayoutParams.WRAP_CONTENT, 1f))
    content.addView(
      gridRow2,
      LinearLayout.LayoutParams(LayoutParams.MATCH_PARENT, LayoutParams.WRAP_CONTENT).apply {
        topMargin = dp(6)
      },
    )

    // Sub-row for virtual pad preset + edit mode.
    val padSubRow = LinearLayout(context).apply { orientation = LinearLayout.HORIZONTAL }
    padPresetBtn = subtleButton("方案: 键鼠全套") { onCyclePadPreset() }
    padEditBtn = subtleButton("编辑键位") {
      setDrawerOpen(false)
      onTogglePadEdit()
    }
    padSubRow.addView(padPresetBtn, LinearLayout.LayoutParams(0, LayoutParams.WRAP_CONTENT, 1f).apply { rightMargin = dp(6) })
    padSubRow.addView(padEditBtn, LinearLayout.LayoutParams(0, LayoutParams.WRAP_CONTENT, 1f))
    content.addView(
      padSubRow,
      LinearLayout.LayoutParams(LayoutParams.MATCH_PARENT, LayoutParams.WRAP_CONTENT).apply {
        topMargin = dp(6)
      },
    )

    // Section 3: In-game live settings (unified framed panel).
    content.addView(
      sectionLabel("游戏内设置"),
      LinearLayout.LayoutParams(LayoutParams.MATCH_PARENT, LayoutParams.WRAP_CONTENT).apply {
        topMargin = dp(14)
        bottomMargin = dp(6)
      },
    )
    val settingsCard = LinearLayout(context).apply {
      orientation = LinearLayout.VERTICAL
      background = panelBg(0xFF171A22.toInt(), dp(12f), 0x22FFFFFF)
    }
    touchModeValue = settingRow(settingsCard, "触控模式", "直接点击") { onCycleTouchMode() }
    settingsCard.addView(hairline())
    upscalerValue = settingRow(settingsCard, "超分辨率", "关闭") { onCycleUpscaler() }
    settingsCard.addView(hairline())
    scalingValue = settingRow(settingsCard, "画面缩放", "等比适应") { onCycleScaling() }
    settingsCard.addView(hairline())
    fpsCapValue = settingRow(settingsCard, "帧率上限", "60 FPS") { onCycleFpsCap() }
    settingsCard.addView(hairline())
    ffModeValue = settingRow(settingsCard, "快进模式", "按住") { onCycleFastForwardMode() }
    settingsCard.addView(hairline())
    frameDedupValue = settingRow(settingsCard, "静态帧去重", "开启") { onToggleFrameDedup() }
    settingsCard.addView(hairline())
    damageOverlayValue = settingRow(settingsCard, "脏区调试层", "关闭") { onToggleDamageOverlay() }
    content.addView(settingsCard)

    // Exit button.
    val exitBtn = TextView(context).apply {
      text = "退出游戏"
      setTextColor(0xFFFCA5A5.toInt())
      setTextSize(TypedValue.COMPLEX_UNIT_SP, 13f)
      typeface = Typeface.create(Typeface.DEFAULT, Typeface.BOLD)
      gravity = Gravity.CENTER
      setPadding(dp(12), dp(10), dp(12), dp(10))
      background = panelBg(0x33DC2626, dp(10f), 0x55EF4444)
      setOnClickListener {
        setDrawerOpen(false)
        onExitGame()
      }
    }
    content.addView(
      exitBtn,
      LinearLayout.LayoutParams(LayoutParams.MATCH_PARENT, LayoutParams.WRAP_CONTENT).apply {
        topMargin = dp(14)
      },
    )

    scroll.addView(content)
    root.addView(scroll, LinearLayout.LayoutParams(LayoutParams.MATCH_PARENT, 0, 1f))
    return root
  }

  private fun sectionLabel(title: String): TextView = TextView(context).apply {
    text = title
    setTextColor(0xFF94A3B8.toInt())
    setTextSize(TypedValue.COMPLEX_UNIT_SP, 11.5f)
    typeface = Typeface.create(Typeface.DEFAULT, Typeface.BOLD)
  }

  private fun metricCell(parent: LinearLayout, label: String, initial: String): TextView {
    val col = LinearLayout(context).apply { orientation = LinearLayout.VERTICAL }
    col.addView(TextView(context).apply {
      text = label
      setTextColor(0xFF8B95A5.toInt())
      setTextSize(TypedValue.COMPLEX_UNIT_SP, 10.5f)
    })
    val valueView = TextView(context).apply {
      text = initial
      setTextColor(0xFFF8FAFC.toInt())
      setTextSize(TypedValue.COMPLEX_UNIT_SP, 16f)
      typeface = Typeface.create(Typeface.MONOSPACE, Typeface.BOLD)
    }
    col.addView(valueView, LinearLayout.LayoutParams(LayoutParams.WRAP_CONTENT, LayoutParams.WRAP_CONTENT).apply {
      topMargin = dp(2)
    })
    parent.addView(col, LinearLayout.LayoutParams(0, LayoutParams.WRAP_CONTENT, 1f))
    return valueView
  }

  private fun quickTile(label: String, onClick: () -> Unit): TextView = TextView(context).apply {
    text = label
    setTextColor(0xFFE5E7EB.toInt())
    setTextSize(TypedValue.COMPLEX_UNIT_SP, 12.5f)
    typeface = Typeface.create(Typeface.DEFAULT, Typeface.BOLD)
    gravity = Gravity.CENTER
    setPadding(dp(8), dp(11), dp(8), dp(11))
    background = panelBg(0xFF171A22.toInt(), dp(10f), 0x22FFFFFF)
    setOnClickListener { onClick() }
  }

  private fun styleToggleTile(tile: TextView, label: String, active: Boolean) {
    tile.text = label
    tile.setTextColor(if (active) 0xFF93C5FD.toInt() else 0xFFE5E7EB.toInt())
    tile.background = panelBg(
      if (active) 0x293B82F6 else 0xFF171A22.toInt(),
      dp(10f),
      if (active) 0x6660A5FA else 0x22FFFFFF,
    )
  }

  private fun subtleButton(label: String, onClick: () -> Unit): TextView = TextView(context).apply {
    text = label
    setTextColor(0xFFCBD5E1.toInt())
    setTextSize(TypedValue.COMPLEX_UNIT_SP, 11.5f)
    gravity = Gravity.CENTER
    setPadding(dp(6), dp(8), dp(6), dp(8))
    background = panelBg(0x14FFFFFF, dp(8f), 0x20FFFFFF)
    setOnClickListener { onClick() }
  }

  private fun settingRow(
    parent: LinearLayout,
    label: String,
    initialValue: String,
    onClick: () -> Unit,
  ): TextView {
    val row = LinearLayout(context).apply {
      orientation = LinearLayout.HORIZONTAL
      gravity = Gravity.CENTER_VERTICAL
      setPadding(dp(12), dp(11), dp(12), dp(11))
      setOnClickListener { onClick() }
    }
    row.addView(
      TextView(context).apply {
        text = label
        setTextColor(0xFFE5E7EB.toInt())
        setTextSize(TypedValue.COMPLEX_UNIT_SP, 13f)
      },
      LinearLayout.LayoutParams(0, LayoutParams.WRAP_CONTENT, 1f),
    )
    val valView = TextView(context).apply {
      text = initialValue
      setTextColor(0xFF93C5FD.toInt())
      setTextSize(TypedValue.COMPLEX_UNIT_SP, 12.5f)
      typeface = Typeface.create(Typeface.DEFAULT, Typeface.BOLD)
    }
    row.addView(valView)
    parent.addView(row)
    return valView
  }

  private fun hairline(): View = View(context).apply {
    setBackgroundColor(0x1CFFFFFF)
    layoutParams = LinearLayout.LayoutParams(LayoutParams.MATCH_PARENT, maxOf(1, dp(0.75f).roundToInt()))
  }

  private fun panelBg(fill: Int, radius: Float, strokeColor: Int): GradientDrawable =
    GradientDrawable().apply {
      shape = GradientDrawable.RECTANGLE
      cornerRadius = radius
      setColor(fill)
      setStroke(maxOf(1, dp(0.75f).roundToInt()), strokeColor)
    }

  private fun lpMargin(start: Int = 0): LinearLayout.LayoutParams =
    LinearLayout.LayoutParams(LayoutParams.WRAP_CONTENT, LayoutParams.WRAP_CONTENT).apply {
      marginStart = start
    }

  private fun dp(v: Int): Int = (v * density).roundToInt()
  private fun dp(v: Float): Float = v * density

  /** Compact translucent floating ball with a sliders glyph (matching UU Remote screenshot 4). */
  private class ActionBallView(context: Context) : View(context) {
    private val d = resources.displayMetrics.density
    private val bgPaint = Paint(Paint.ANTI_ALIAS_FLAG).apply { color = 0xCC1E2028.toInt() }
    private val strokePaint = Paint(Paint.ANTI_ALIAS_FLAG).apply {
      style = Paint.Style.STROKE
      strokeWidth = 1.25f * d
      color = 0x55FFFFFF
    }
    private val iconPaint = Paint(Paint.ANTI_ALIAS_FLAG).apply {
      style = Paint.Style.STROKE
      strokeWidth = 2f * d
      strokeCap = Paint.Cap.ROUND
      color = 0xFFF4F6FA.toInt()
    }
    private val dotPaint = Paint(Paint.ANTI_ALIAS_FLAG).apply { color = 0xFF34D399.toInt() }

    override fun onDraw(canvas: Canvas) {
      val cx = width / 2f
      val cy = height / 2f
      val r = minOf(width, height) / 2f - 1.5f * d
      canvas.drawCircle(cx, cy, r, bgPaint)
      canvas.drawCircle(cx, cy, r, strokePaint)

      // Two horizontal slider tracks (UU Remote "操作" icon).
      val halfW = 9f * d
      val y1 = cy - 4.5f * d
      val y2 = cy + 4.5f * d
      canvas.drawLine(cx - halfW, y1, cx + halfW, y1, iconPaint)
      canvas.drawCircle(cx + 3.5f * d, y1, 2.6f * d, bgPaint)
      canvas.drawCircle(cx + 3.5f * d, y1, 2.6f * d, iconPaint)

      canvas.drawLine(cx - halfW, y2, cx + halfW, y2, iconPaint)
      canvas.drawCircle(cx - 3.5f * d, y2, 2.6f * d, bgPaint)
      canvas.drawCircle(cx - 3.5f * d, y2, 2.6f * d, iconPaint)

      // Subtle green live-session dot at top-right.
      canvas.drawCircle(cx + r * 0.62f, cy - r * 0.62f, 3.2f * d, dotPaint)
    }

    override fun performClick(): Boolean {
      super.performClick()
      return true
    }
  }
}
