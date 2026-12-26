package io.github.saramanda9988.lunabox.mobile.game

import android.app.Activity
import android.app.AlertDialog
import android.content.Context
import android.content.Intent
import android.content.pm.ActivityInfo
import android.graphics.Color
import android.graphics.Typeface
import android.graphics.drawable.GradientDrawable
import android.os.Bundle
import android.os.SystemClock
import android.util.Log
import android.util.TypedValue
import android.view.Gravity
import android.view.InputDevice
import android.view.MotionEvent
import android.view.View
import android.view.ViewGroup.LayoutParams
import android.view.WindowInsets
import android.view.WindowInsetsController
import android.view.WindowManager
import android.view.animation.DecelerateInterpolator
import android.widget.FrameLayout
import android.widget.LinearLayout
import android.widget.ProgressBar
import android.widget.TextView
import android.widget.Toast
import android.window.OnBackInvokedCallback
import android.window.OnBackInvokedDispatcher
import io.umeshu.runtime.FastForwardMode
import io.umeshu.runtime.GameHandle
import io.umeshu.runtime.GameSettings
import io.umeshu.runtime.GameState
import io.umeshu.runtime.LaunchOverrides
import io.umeshu.runtime.LaunchPlan
import io.umeshu.runtime.LiveSettingsPatch
import io.umeshu.runtime.ScalingMode
import io.umeshu.runtime.SurfaceSnapshot
import io.umeshu.runtime.TouchMode
import io.umeshu.runtime.UmeshuHooks
import io.umeshu.runtime.UmeshuSurfaceView
import io.umeshu.runtime.UpscalerMode
import io.umeshu.runtime.ui.UmeshuLaunchRequest
import io.umeshu.runtime.ui.UmeshuSessionResult
import io.umeshu.runtime.ui.UmeshuSessions
import java.io.File
import java.io.FileNotFoundException
import java.util.concurrent.Executors
import java.util.concurrent.Future
import kotlin.math.roundToInt

/**
 * LunaBox landscape-first game host Activity with UU Remote style floating
 * draggable virtual mouse (with viewport counter-panning), Tyranor-Next style
 * editable virtual key mapping overlay, and a right-side control & live
 * performance HUD drawer.
 */
class LunaGameActivity : Activity() {
  private val executor = Executors.newSingleThreadExecutor()
  private val runtime get() = UmeshuSessions.runtime(this)

  private lateinit var root: FrameLayout
  private lateinit var surfaceView: UmeshuSurfaceView
  private var loadingView: View? = null
  private var loadingStatus: TextView? = null
  private var virtualPad: VirtualPadOverlay? = null
  private var virtualMouse: VirtualMouseOverlay? = null
  private var sidebar: GameSidebarDrawer? = null
  private var perfMonitor: PerformanceMonitor? = null
  private var exitDialog: AlertDialog? = null

  private var sessionId: String? = null
  private var sessionTitle: String = ""
  private var sessionState: GameState = GameState.Idle
  private var sessionHandle: GameHandle? = null
  private var sessionFinished = false
  private var planning: Future<*>? = null
  private var lastFrameEmitMs = -500L
  private var fpsCap: Int = 60
  private var activeMouseDownTime = 0L

  private val backCallback = OnBackInvokedCallback {
    when {
      sidebar?.isDrawerOpen() == true -> sidebar?.setDrawerOpen(false)
      virtualPad?.editMode == true -> virtualPad?.setEditMode(false)
      else -> confirmStop()
    }
  }

  override fun onCreate(savedInstanceState: Bundle?) {
    super.onCreate(savedInstanceState)
    requestedOrientation = ActivityInfo.SCREEN_ORIENTATION_SENSOR_LANDSCAPE
    window.addFlags(WindowManager.LayoutParams.FLAG_KEEP_SCREEN_ON)
    window.attributes = window.attributes.apply {
      layoutInDisplayCutoutMode =
        WindowManager.LayoutParams.LAYOUT_IN_DISPLAY_CUTOUT_MODE_ALWAYS
    }

    surfaceView = UmeshuSurfaceView(this)
    root = FrameLayout(this).apply { setBackgroundColor(Color.BLACK) }
    root.addView(
      surfaceView,
      FrameLayout.LayoutParams(LayoutParams.MATCH_PARENT, LayoutParams.MATCH_PARENT),
    )
    setContentView(root)
    window.setDecorFitsSystemWindows(false)
    window.insetsController?.systemBarsBehavior =
      WindowInsetsController.BEHAVIOR_SHOW_TRANSIENT_BARS_BY_SWIPE
    onBackInvokedDispatcher.registerOnBackInvokedCallback(
      OnBackInvokedDispatcher.PRIORITY_DEFAULT,
      backCallback,
    )
    startGame(intent)
  }

  override fun onNewIntent(intent: Intent) {
    super.onNewIntent(intent)
    setIntent(intent)
    startGame(intent)
  }

  private fun startGame(intent: Intent) {
    val request = UmeshuLaunchRequest.fromIntent(intent)
    if (sessionId == request.sessionId && !sessionFinished) return

    teardownOverlays()
    exitDialog?.dismiss()
    loadingView?.let(root::removeView)
    loadingView = null
    loadingStatus = null
    planning?.cancel(true)
    sessionHandle?.stop()

    sessionId = request.sessionId
    sessionTitle = request.title
    sessionState = GameState.Preparing("Resolving launch plan")
    sessionHandle = null
    sessionFinished = false
    lastFrameEmitMs = -500L

    val dir = File(request.gameDir)
    val currentId = request.sessionId
    val title = request.title

    LunaGameSessionBus.emitLifecycle(currentId, sessionState)
    showLoading(title, "正在准备启动...")
    surfaceView.requestFocus()

    planning = executor.submit {
      val result = runCatching {
        require(request.gameDir.isNotBlank()) { "Missing game directory" }
        if (!dir.exists()) throw FileNotFoundException(dir.path)
        require(dir.isDirectory) { "Expected a game directory: $dir" }
        val planJson = request.planJson
        val plan = if (planJson == null) {
          val settings = request.settingsJson?.let(GameSettings::fromJson) ?: GameSettings()
          runtime.plan(runtime.detect(dir).getOrThrow(), settings).getOrThrow()
        } else {
          LaunchPlan.fromJson(planJson)
        }
        val overridesJson = request.overridesJson
        val effective = if (overridesJson == null) {
          plan
        } else {
          runtime.applyOverrides(plan, LaunchOverrides.fromJson(overridesJson)).getOrThrow()
        }
        runtime.validatePlan(effective).getOrThrow()
        effective
      }

      runOnUiThread {
        if (sessionId != currentId || sessionFinished || isFinishing || isDestroyed) {
          return@runOnUiThread
        }
        planning = null
        result.mapCatching { plan ->
          requestedOrientation = when (plan.presentation.orientation) {
            "portrait" -> ActivityInfo.SCREEN_ORIENTATION_SENSOR_PORTRAIT
            "landscape" -> ActivityInfo.SCREEN_ORIENTATION_SENSOR_LANDSCAPE
            else -> if (plan.display.virtualHeight > plan.display.virtualWidth) {
              ActivityInfo.SCREEN_ORIENTATION_SENSOR_PORTRAIT
            } else {
              ActivityInfo.SCREEN_ORIENTATION_SENSOR_LANDSCAPE
            }
          }
          surfaceView.setScalingMode(plan.presentation.scaling)
          surfaceView.setUpscalerMode(plan.presentation.upscalerMode)
          surfaceView.setTouchMode(plan.presentation.touchMode)
          surfaceView.setFastForwardMode(plan.presentation.fastForwardMode)
          surfaceView.setDamageOverlay(plan.env["UMESHU_DAMAGE_OVERLAY"] == "1")
          val dedup = plan.env["UMESHU_VK_DEDUP"]?.lowercase()
          surfaceView.setFrameDedupEnabled(dedup !in listOf("0", "off", "false"))

          fpsCap = plan.liveControls.initialTargetFps ?: 0
          sessionHandle = runtime.launch(title, dir, plan, surfaceView, hooks(currentId, title))
          if (request.showOverlay) {
            setupOverlays(title, plan)
          }
        }.onFailure { error ->
          hideLoading()
          sessionHandle?.stop()
          val message = error.message ?: error.javaClass.simpleName
          val failed = GameState.Failed(title, message, null)
          sessionState = failed
          LunaGameSessionBus.emitLifecycle(currentId, failed)
          complete(currentId, title, null, true, null, message)
        }
      }
    }
  }

  private fun hooks(ownerId: String, title: String) = object : UmeshuHooks {
    override fun onLifecycle(state: GameState) {
      if (sessionId != ownerId || sessionFinished) return
      sessionState = state
      LunaGameSessionBus.emitLifecycle(ownerId, state)
      when (state) {
        is GameState.Preparing -> updateLoading(state.message)
        is GameState.Running -> updateLoading("正在启动 ${state.title}...")
        is GameState.Exited, is GameState.Failed -> hideLoading()
        GameState.Idle -> Unit
      }
    }

    override fun onFrame(snapshot: SurfaceSnapshot) {
      if (sessionId != ownerId || sessionFinished) return
      if (snapshot.width > 0 && snapshot.height > 0) {
        hideLoading()
      }
      val now = SystemClock.elapsedRealtime()
      if (now - lastFrameEmitMs >= 500L) {
        lastFrameEmitMs = now
        LunaGameSessionBus.emitFrame(ownerId, snapshot)
      }
    }

    override fun onExit(title: String, exitCode: Int?, abnormal: Boolean, logDir: File?) {
      val summary = when (val state = sessionState) {
        is GameState.Exited -> state.summary
        is GameState.Failed -> state.error
        else -> "$title exited"
      }
      complete(ownerId, title, exitCode, abnormal, logDir, summary)
    }
  }

  private fun setupOverlays(title: String, plan: LaunchPlan) {
    val profileKey = plan.prefixId.ifBlank { title }

    val pad = VirtualPadOverlay(
      context = this,
      profileKey = profileKey,
      onKey = { vk, down -> surfaceView.sendKeyEvent(vk, down) },
      onMouseClick = { button -> surfaceView.sendMouseClick(button) },
      onWheel = { delta -> surfaceView.sendMouseWheel(delta) },
      onEditModeChanged = { syncOverlayStates() },
    )
    virtualPad = pad
    root.addView(
      pad,
      FrameLayout.LayoutParams(LayoutParams.MATCH_PARENT, LayoutParams.MATCH_PARENT),
    )

    val mouse = VirtualMouseOverlay(
      context = this,
      onHoverScreen = { sx, sy -> dispatchSyntheticMouse(MotionEvent.ACTION_HOVER_MOVE, 0, sx, sy) },
      onMouseButton = { button, down, sx, sy ->
        val action = if (down) MotionEvent.ACTION_DOWN else MotionEvent.ACTION_UP
        dispatchSyntheticMouse(action, button, sx, sy)
      },
      onMouseDragMove = { button, sx, sy ->
        dispatchSyntheticMouse(MotionEvent.ACTION_MOVE, button, sx, sy)
      },
      onWheel = { delta -> surfaceView.sendMouseWheel(delta) },
      onViewportPan = { tx, ty, animate -> applyViewportPan(tx, ty, animate) },
      onExpandedChanged = { syncOverlayStates() },
    )
    virtualMouse = mouse
    root.addView(
      mouse,
      FrameLayout.LayoutParams(LayoutParams.MATCH_PARENT, LayoutParams.MATCH_PARENT),
    )

    val drawer = GameSidebarDrawer(
      context = this,
      gameTitle = title,
      onToggleMouse = {
        mouse.toggle()
        syncOverlayStates()
      },
      onTogglePad = {
        val next = !pad.padEnabled
        pad.padEnabled = next
        // Hide the collapsed mouse ball when full virtual key overlay is open,
        // matching UU Remote screenshots 3 & 4 (mouse can still be toggled from sidebar).
        mouse.showBallWhenCollapsed = !next
        syncOverlayStates()
      },
      onTogglePadEdit = {
        pad.setEditMode(!pad.editMode)
        syncOverlayStates()
      },
      onCyclePadPreset = {
        val presets = PadPreset.entries
        val next = presets[(pad.preset.ordinal + 1) % presets.size]
        pad.setPreset(next)
        if (!pad.padEnabled) {
          pad.padEnabled = true
          mouse.showBallWhenCollapsed = false
        }
        syncOverlayStates()
      },
      onResizePadSelected = { deltaDp -> pad.resizeSelected(deltaDp) },
      onResetPad = { pad.resetToDefaults() },
      onToggleKeyboard = { surfaceView.toggleSoftKeyboard() },
      onToggleFastForward = {
        surfaceView.toggleFastForward()
        syncOverlayStates()
      },
      onCycleTouchMode = {
        val modes = TouchMode.entries
        val next = modes[(surfaceView.snapshot.touchMode.ordinal + 1) % modes.size]
        applyLivePatch(LiveSettingsPatch(touchMode = next))
      },
      onCycleScaling = {
        val modes = ScalingMode.entries
        val next = modes[(surfaceView.snapshot.scalingMode.ordinal + 1) % modes.size]
        applyLivePatch(LiveSettingsPatch(scaling = next))
      },
      onCycleUpscaler = {
        val modes = UpscalerMode.entries
        val next = modes[(surfaceView.snapshot.upscalerMode.ordinal + 1) % modes.size]
        applyLivePatch(LiveSettingsPatch(upscaler = next))
      },
      onCycleFpsCap = {
        val caps = listOf(0, 30, 45, 60, 90, 120)
        val idx = caps.indexOf(fpsCap)
        val next = caps[if (idx < 0) 0 else (idx + 1) % caps.size]
        sessionHandle?.updateLiveSettings(LiveSettingsPatch(frameRateCap = next))
          ?.onSuccess {
            fpsCap = next
            syncOverlayStates()
          }
          ?.onFailure { Toast.makeText(this, it.message, Toast.LENGTH_SHORT).show() }
      },
      onCycleFastForwardMode = {
        val modes = FastForwardMode.entries
        val next = modes[(surfaceView.snapshot.fastForwardMode.ordinal + 1) % modes.size]
        applyLivePatch(LiveSettingsPatch(fastForwardMode = next))
      },
      onToggleFrameDedup = {
        val next = !surfaceView.snapshot.frameDedupEnabled
        applyLivePatch(LiveSettingsPatch(frameDedup = next))
      },
      onToggleDamageOverlay = {
        val next = !surfaceView.snapshot.damageOverlay
        applyLivePatch(LiveSettingsPatch(damageOverlay = next))
      },
      onExitGame = { confirmStop() },
    )
    sidebar = drawer
    root.addView(
      drawer,
      FrameLayout.LayoutParams(LayoutParams.MATCH_PARENT, LayoutParams.MATCH_PARENT),
    )

    syncOverlayStates()

    val monitor = PerformanceMonitor(
      context = this,
      frameCounter = { surfaceView.snapshot.frame },
      gamePidProvider = { sessionHandle?.pid },
      onUpdate = { perf -> drawer.updatePerformance(perf) },
    )
    perfMonitor = monitor
    monitor.start()
  }

  private fun applyLivePatch(patch: LiveSettingsPatch) {
    sessionHandle?.updateLiveSettings(patch)
      ?.onSuccess { syncOverlayStates() }
      ?.onFailure { Toast.makeText(this, it.message, Toast.LENGTH_SHORT).show() }
  }

  private fun syncOverlayStates() {
    val snap = surfaceView.snapshot
    val mouse = virtualMouse
    val pad = virtualPad
    sidebar?.syncControlState(
      mouseOpen = mouse?.expanded == true,
      padOpen = pad?.padEnabled == true,
      padEditing = pad?.editMode == true,
      padPreset = pad?.preset ?: PadPreset.STANDARD,
      fastForwardActive = snap.fastForwardActive,
      touchMode = snap.touchMode,
      scaling = snap.scalingMode,
      upscaler = snap.upscalerMode,
      fpsCap = fpsCap,
      ffMode = snap.fastForwardMode,
      frameDedup = snap.frameDedupEnabled,
      damageOverlay = snap.damageOverlay,
    )
  }

  private fun applyViewportPan(tx: Float, ty: Float, animate: Boolean) {
    surfaceView.animate().cancel()
    if (animate) {
      surfaceView.animate()
        .translationX(tx)
        .translationY(ty)
        .setDuration(220L)
        .setInterpolator(DecelerateInterpolator(2.0f))
        .start()
    } else {
      surfaceView.translationX = tx
      surfaceView.translationY = ty
    }
  }

  private fun dispatchSyntheticMouse(action: Int, button: Int, screenX: Float, screenY: Float) {
    val localX = (screenX - surfaceView.translationX).coerceIn(0f, surfaceView.width.toFloat())
    val localY = (screenY - surfaceView.translationY).coerceIn(0f, surfaceView.height.toFloat())
    val now = SystemClock.uptimeMillis()
    if (action == MotionEvent.ACTION_DOWN) {
      activeMouseDownTime = now
    }
    val downTime = if (activeMouseDownTime == 0L) now else activeMouseDownTime
    val buttonState = when (button) {
      1 -> MotionEvent.BUTTON_PRIMARY
      2 -> MotionEvent.BUTTON_SECONDARY
      3 -> MotionEvent.BUTTON_TERTIARY
      else -> 0
    }
    val props = arrayOf(
      MotionEvent.PointerProperties().apply {
        id = 0
        toolType = MotionEvent.TOOL_TYPE_MOUSE
      },
    )
    val coords = arrayOf(
      MotionEvent.PointerCoords().apply {
        x = localX
        y = localY
        pressure = if (action == MotionEvent.ACTION_UP || action == MotionEvent.ACTION_HOVER_MOVE) 0f else 1f
        size = 1f
      },
    )
    val event = MotionEvent.obtain(
      downTime,
      now,
      action,
      1,
      props,
      coords,
      0,
      buttonState,
      1f,
      1f,
      0,
      0,
      InputDevice.SOURCE_MOUSE,
      0,
    )
    try {
      if (action == MotionEvent.ACTION_HOVER_MOVE) {
        surfaceView.onGenericMotionEvent(event)
      } else {
        surfaceView.onTouchEvent(event)
      }
    } finally {
      event.recycle()
    }
  }

  private fun teardownOverlays() {
    perfMonitor?.shutdown()
    perfMonitor = null
    virtualPad?.releaseAllInputs()
    virtualPad?.let(root::removeView)
    virtualPad = null
    virtualMouse?.releaseAll()
    virtualMouse?.let(root::removeView)
    virtualMouse = null
    sidebar?.let(root::removeView)
    sidebar = null
    surfaceView.translationX = 0f
    surfaceView.translationY = 0f
  }

  private fun showLoading(title: String, initialStatus: String) {
    val statusView = TextView(this).apply {
      text = initialStatus
      setTextColor(0xFFC8D0DC.toInt())
      setTextSize(TypedValue.COMPLEX_UNIT_SP, 13f)
      gravity = Gravity.CENTER
    }
    val card = LinearLayout(this).apply {
      orientation = LinearLayout.VERTICAL
      gravity = Gravity.CENTER_HORIZONTAL
      setPadding(dp(24), dp(20), dp(24), dp(20))
      background = GradientDrawable().apply {
        shape = GradientDrawable.RECTANGLE
        cornerRadius = dp(16).toFloat()
        setColor(0xCC141820.toInt())
        setStroke(dp(1), 0x33FFFFFF)
      }
      addView(
        ProgressBar(this@LunaGameActivity).apply { isIndeterminate = true },
        LinearLayout.LayoutParams(dp(36), dp(36)),
      )
      addView(
        TextView(this@LunaGameActivity).apply {
          text = title
          setTextColor(0xFFF4F6FA.toInt())
          setTextSize(TypedValue.COMPLEX_UNIT_SP, 15f)
          setTypeface(typeface, Typeface.BOLD)
          gravity = Gravity.CENTER
        },
        LinearLayout.LayoutParams(LayoutParams.WRAP_CONTENT, LayoutParams.WRAP_CONTENT).apply {
          topMargin = dp(12)
        },
      )
      addView(
        statusView,
        LinearLayout.LayoutParams(LayoutParams.WRAP_CONTENT, LayoutParams.WRAP_CONTENT).apply {
          topMargin = dp(6)
        },
      )
    }
    loadingView = card
    loadingStatus = statusView
    root.addView(
      card,
      FrameLayout.LayoutParams(LayoutParams.WRAP_CONTENT, LayoutParams.WRAP_CONTENT, Gravity.CENTER),
    )
  }

  private fun updateLoading(status: String) {
    if (status.isBlank()) return
    loadingStatus?.text = status
  }

  private fun hideLoading() {
    loadingView?.visibility = View.GONE
  }

  private fun stopCurrentSession() {
    val currentId = sessionId ?: return
    val handle = sessionHandle
    if (handle != null) {
      handle.stop()
    } else {
      planning?.cancel(true)
      val summary = "Stopped $sessionTitle before launch"
      val exited = GameState.Exited(sessionTitle, null, false, summary, null)
      sessionState = exited
      LunaGameSessionBus.emitLifecycle(currentId, exited)
      complete(currentId, sessionTitle, null, false, null, summary)
    }
  }

  private fun complete(
    ownerId: String,
    title: String,
    exitCode: Int?,
    abnormal: Boolean,
    logDir: File?,
    summary: String,
  ) {
    if (sessionId != ownerId || sessionFinished) return
    sessionFinished = true
    logExitDiagnostics(title, exitCode, abnormal, logDir, summary)
    val result = UmeshuSessionResult(ownerId, title, exitCode, abnormal, logDir?.path, summary)
    LunaGameSessionBus.emitExit(ownerId, result)
    if (isDestroyed) return
    hideLoading()
    teardownOverlays()
    setResult(
      RESULT_OK,
      Intent().apply {
        putExtra(EXTRA_RESULT_JSON, result.toJson().toString())
      },
    )
    if (abnormal) Toast.makeText(this, summary, Toast.LENGTH_LONG).show()
    finish()
  }

  private fun logExitDiagnostics(
    title: String,
    exitCode: Int?,
    abnormal: Boolean,
    logDir: File?,
    summary: String,
  ) {
    val tag = "LunaGameExit"
    Log.i(tag, "title=$title exitCode=$exitCode abnormal=$abnormal logDir=${logDir?.path} summary=$summary")
    try {
      if (logDir != null && logDir.isDirectory) {
        for (name in listOf("stderr.log", "stdout.log")) {
          val f = File(logDir, name)
          if (f.isFile && f.length() > 0L) {
            val all = f.readLines()
            val lines = if (all.size <= 260) all else all.take(160) + listOf("... (${all.size - 240} lines omitted) ...") + all.takeLast(80)
            Log.i(tag, "--- $name (${f.length()} bytes, ${all.size} lines) ---")
            lines.forEach { Log.i(tag, it) }
          }
        }
      }
      val prefixesDir = File(filesDir, "umeshu/prefixes")
      val cutoff = System.currentTimeMillis() - 10 * 60 * 1000L
      val unityLogs = (prefixesDir.listFiles() ?: emptyArray())
        .map { File(it, "drive_c/users") }
        .filter { it.isDirectory }
        .flatMap { usersDir ->
          usersDir.walkTopDown()
            .maxDepth(10)
            .filter { it.isFile && (it.name == "Player.log" || it.name == "output_log.txt" || it.name == "error.log") && it.lastModified() >= cutoff }
            .toList()
        }
        .sortedByDescending { it.lastModified() }
        .take(2)
      for (unityLog in unityLogs) {
        val all = unityLog.readLines()
        val lines = if (all.size <= 160) all else all.take(90) + listOf("... (${all.size - 150} lines omitted) ...") + all.takeLast(60)
        Log.i(tag, "--- ${unityLog.name} (${unityLog.path}, ${all.size} lines) ---")
        lines.forEach { Log.i(tag, it) }
      }
    } catch (t: Throwable) {
      Log.w(tag, "Failed to collect exit diagnostics", t)
    }
  }

  private fun confirmStop() {
    if (sessionId == null || sessionFinished) return
    if (exitDialog?.isShowing == true) return
    exitDialog = AlertDialog.Builder(this)
      .setMessage("确定退出 $sessionTitle？")
      .setNegativeButton("取消", null)
      .setPositiveButton("退出") { _, _ -> stopCurrentSession() }
      .show()
  }

  private fun dp(value: Int): Int = (value * resources.displayMetrics.density).roundToInt()

  override fun onResume() {
    super.onResume()
    window.insetsController?.hide(WindowInsets.Type.systemBars())
    surfaceView.onForeground()
    perfMonitor?.start()
  }

  override fun onPause() {
    perfMonitor?.stop()
    virtualPad?.releaseAllInputs()
    virtualMouse?.releaseAll()
    surfaceView.onBackground()
    super.onPause()
  }

  override fun onDestroy() {
    stopCurrentSession()
    teardownOverlays()
    exitDialog?.dismiss()
    onBackInvokedDispatcher.unregisterOnBackInvokedCallback(backCallback)
    executor.shutdownNow()
    surfaceView.close()
    super.onDestroy()
  }

  companion object {
    const val EXTRA_RESULT_JSON = "lunabox_session_result_json"

    fun createIntent(context: Context, request: UmeshuLaunchRequest): Intent =
      request.toIntent(context).apply {
        setClass(context, LunaGameActivity::class.java)
      }
  }
}
