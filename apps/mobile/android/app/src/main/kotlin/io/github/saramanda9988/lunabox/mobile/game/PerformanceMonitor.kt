package io.github.saramanda9988.lunabox.mobile.game

import android.app.ActivityManager
import android.content.Context
import android.content.Intent
import android.content.IntentFilter
import android.os.BatteryManager
import android.os.Handler
import android.os.Looper
import android.os.Process
import android.os.SystemClock
import android.system.Os
import android.system.OsConstants
import java.io.File
import java.util.concurrent.Executors
import kotlin.math.abs
import kotlin.math.roundToInt

data class PerfSnapshot(
  val fps: Int = 0,
  val powerWatts: Double? = null,
  val isCharging: Boolean = false,
  val batteryTempC: Double? = null,
  val batteryPercent: Int? = null,
  val cpuPercent: Int? = null,
  val appMemMb: Int = 0,
  val sysMemUsedGb: Double = 0.0,
  val sysMemTotalGb: Double = 0.0,
) {
  fun powerText(): String {
    val w = powerWatts ?: return "--"
    val prefix = if (isCharging) "+" else ""
    return "$prefix${String.format("%.1f", w)}W"
  }

  fun compactHudLine(): String {
    val parts = mutableListOf("${fps} FPS")
    powerWatts?.let { parts.add(powerText()) }
    cpuPercent?.let { parts.add("CPU ${it}%") }
    if (appMemMb > 0) parts.add("${appMemMb}MB")
    return parts.joinToString(" · ")
  }
}

/**
 * Samples live FPS, battery power draw (W), battery temperature, game/app CPU
 * usage, and memory usage off the UI thread at 1 Hz.
 */
class PerformanceMonitor(
  context: Context,
  private val frameCounter: () -> Long,
  private val gamePidProvider: () -> Int?,
  private val onUpdate: (PerfSnapshot) -> Unit,
) {
  private val appContext = context.applicationContext
  private val batteryManager = appContext.getSystemService(BatteryManager::class.java)
  private val activityManager = appContext.getSystemService(ActivityManager::class.java)
  private val mainHandler = Handler(Looper.getMainLooper())
  private val worker = Executors.newSingleThreadExecutor()

  private var running = false
  private var lastSampleMs = 0L
  private var lastFrameCount = 0L
  private var lastCpuTicks = -1L
  private val cpuCores = Runtime.getRuntime().availableProcessors().coerceAtLeast(1)
  private val clockTicksPerSec = runCatching {
    Os.sysconf(OsConstants._SC_CLK_TCK)
  }.getOrDefault(100L).coerceAtLeast(1L)

  private val ticker = object : Runnable {
    override fun run() {
      if (!running) return
      worker.execute {
        val snap = sample()
        mainHandler.post {
          if (running) onUpdate(snap)
        }
      }
      mainHandler.postDelayed(this, SAMPLE_INTERVAL_MS)
    }
  }

  fun start() {
    if (running) return
    running = true
    lastSampleMs = SystemClock.elapsedRealtime()
    lastFrameCount = frameCounter()
    lastCpuTicks = readOwnUidCpuTicks(gamePidProvider())
    mainHandler.postDelayed(ticker, 500L)
  }

  fun stop() {
    running = false
    mainHandler.removeCallbacks(ticker)
  }

  fun shutdown() {
    stop()
    worker.shutdownNow()
  }

  private fun sample(): PerfSnapshot {
    val nowMs = SystemClock.elapsedRealtime()
    val elapsedMs = (nowMs - lastSampleMs).coerceAtLeast(1L)
    lastSampleMs = nowMs

    // 1. FPS from frame delta.
    val currentFrame = frameCounter()
    val deltaFrames = (currentFrame - lastFrameCount).coerceAtLeast(0L)
    lastFrameCount = currentFrame
    val fps = ((deltaFrames * 1000.0) / elapsedMs).roundToInt().coerceIn(0, 240)

    // 2. Battery power (W), temperature, and level.
    val intent = runCatching {
      appContext.registerReceiver(null, IntentFilter(Intent.ACTION_BATTERY_CHANGED))
    }.getOrNull()
    val voltageMv = intent?.getIntExtra(BatteryManager.EXTRA_VOLTAGE, -1) ?: -1
    val tempTenths = intent?.getIntExtra(BatteryManager.EXTRA_TEMPERATURE, Int.MIN_VALUE) ?: Int.MIN_VALUE
    val level = intent?.getIntExtra(BatteryManager.EXTRA_LEVEL, -1) ?: -1
    val scale = intent?.getIntExtra(BatteryManager.EXTRA_SCALE, 100) ?: 100
    val status = intent?.getIntExtra(BatteryManager.EXTRA_STATUS, -1) ?: -1
    val charging = status == BatteryManager.BATTERY_STATUS_CHARGING ||
      status == BatteryManager.BATTERY_STATUS_FULL

    val rawCurrent = runCatching {
      batteryManager?.getIntProperty(BatteryManager.BATTERY_PROPERTY_CURRENT_NOW)
    }.getOrNull()
    val powerWatts = if (
      rawCurrent != null &&
      rawCurrent != Int.MIN_VALUE &&
      rawCurrent != 0 &&
      voltageMv > 0
    ) {
      val amps = if (abs(rawCurrent) > 20_000) {
        abs(rawCurrent) / 1_000_000.0
      } else {
        abs(rawCurrent) / 1_000.0
      }
      val volts = voltageMv / 1000.0
      (amps * volts).coerceIn(0.0, 60.0)
    } else {
      null
    }

    val batteryTempC = if (tempTenths != Int.MIN_VALUE && tempTenths > -400 && tempTenths < 1200) {
      tempTenths / 10.0
    } else {
      null
    }
    val batteryPercent = if (level >= 0 && scale > 0) (level * 100 / scale) else null

    // 3. CPU usage across our app + Wine game process (same UID -> readable without root).
    val gamePid = gamePidProvider()
    val curTicks = readOwnUidCpuTicks(gamePid)
    val cpuPercent = if (lastCpuTicks >= 0L && curTicks >= lastCpuTicks) {
      val deltaTicks = curTicks - lastCpuTicks
      val cpuSeconds = deltaTicks.toDouble() / clockTicksPerSec.toDouble()
      val wallSeconds = elapsedMs / 1000.0
      ((cpuSeconds / (wallSeconds * cpuCores)) * 100.0).roundToInt().coerceIn(0, 100)
    } else {
      null
    }
    lastCpuTicks = curTicks

    // 4. Memory usage (system + app/game RSS).
    val memInfo = ActivityManager.MemoryInfo()
    activityManager?.getMemoryInfo(memInfo)
    val totalGb = memInfo.totalMem / (1024.0 * 1024.0 * 1024.0)
    val usedGb = (memInfo.totalMem - memInfo.availMem).coerceAtLeast(0L) / (1024.0 * 1024.0 * 1024.0)

    val appRssMb = run {
      // Read VmRSS from /proc/<pid>/status instead of Debug.getMemoryInfo(),
      // which walks every VMA in /proc/self/smaps + memtrack IPC at 1 Hz.
      val selfKb = readProcessRssKb(Process.myPid())
      val wineKb = if (gamePid != null && gamePid > 0 && gamePid != Process.myPid()) {
        readProcessRssKb(gamePid)
      } else {
        0
      }
      ((selfKb + wineKb) / 1024).coerceAtLeast(0)
    }

    return PerfSnapshot(
      fps = fps,
      powerWatts = powerWatts,
      isCharging = charging,
      batteryTempC = batteryTempC,
      batteryPercent = batteryPercent,
      cpuPercent = cpuPercent,
      appMemMb = appRssMb,
      sysMemUsedGb = usedGb,
      sysMemTotalGb = totalGb,
    )
  }

  private fun readOwnUidCpuTicks(gamePid: Int?): Long {
    var total = readPidCpuTicks(Process.myPid())
    if (gamePid != null && gamePid > 0 && gamePid != Process.myPid()) {
      total += readPidCpuTicks(gamePid)
    }
    return total
  }

  private fun readPidCpuTicks(pid: Int): Long = runCatching {
    val text = File("/proc/$pid/stat").readText()
    val closeParen = text.lastIndexOf(')')
    if (closeParen < 0 || closeParen + 2 >= text.length) return@runCatching 0L
    val fields = text.substring(closeParen + 2).trim().split(' ')
    // After ')': index 0=state, ..., 11=utime, 12=stime, 13=cutime, 14=cstime.
    val utime = fields.getOrNull(11)?.toLongOrNull() ?: 0L
    val stime = fields.getOrNull(12)?.toLongOrNull() ?: 0L
    val cutime = fields.getOrNull(13)?.toLongOrNull() ?: 0L
    val cstime = fields.getOrNull(14)?.toLongOrNull() ?: 0L
    utime + stime + cutime + cstime
  }.getOrDefault(0L)

  private fun readProcessRssKb(pid: Int): Int = runCatching {
    File("/proc/$pid/status").bufferedReader().useLines { lines ->
      for (line in lines) {
        if (line.startsWith("VmRSS:")) {
          val kb = line.substringAfter("VmRSS:").trim().substringBefore(' ').toIntOrNull()
          if (kb != null) return@useLines kb
        }
      }
      0
    }
  }.getOrDefault(0)

  companion object {
    private const val SAMPLE_INTERVAL_MS = 1000L
  }
}
