package io.github.saramanda9988.lunabox.mobile.game

import android.os.Handler
import android.os.Looper
import io.flutter.plugin.common.EventChannel
import io.umeshu.runtime.GameState
import io.umeshu.runtime.SurfaceSnapshot
import io.umeshu.runtime.ui.UmeshuSessionResult
import org.json.JSONObject

/**
 * Process-local event bridge delivering session lifecycle, frame, and exit
 * events from [LunaGameActivity] to Flutter's PlaytimeTracker.
 */
object LunaGameSessionBus {
  private val main = Handler(Looper.getMainLooper())
  @Volatile private var sink: EventChannel.EventSink? = null

  fun attachSink(eventSink: EventChannel.EventSink?) {
    sink = eventSink
  }

  fun emitLifecycle(sessionId: String, state: GameState) {
    val payload = JSONObject()
    val name = when (state) {
      GameState.Idle -> "idle"
      is GameState.Preparing -> {
        payload.put("message", state.message)
        "preparing"
      }
      is GameState.Running -> {
        payload.put("wine_pid", state.winePid)
        "running"
      }
      is GameState.Exited -> {
        payload.put("message", state.summary)
        "exited"
      }
      is GameState.Failed -> {
        payload.put("message", state.error)
        "failed"
      }
    }
    emit(sessionId, "lifecycle", payload.put("state", name))
  }

  fun emitFrame(sessionId: String, snapshot: SurfaceSnapshot) {
    val payload = JSONObject()
      .put("frame", snapshot.frame)
      .put("width", snapshot.width)
      .put("height", snapshot.height)
      .put("content_width", snapshot.contentWidth)
      .put("content_height", snapshot.contentHeight)
      .put("scaling", snapshot.scalingMode.wire)
    emit(sessionId, "frame", payload)
  }

  fun emitExit(sessionId: String, result: UmeshuSessionResult) {
    emit(sessionId, "exit", JSONObject().put("result", result.toJson()))
  }

  private fun emit(sessionId: String, type: String, payload: JSONObject) {
    val json = payload
      .put("type", type)
      .put("session_id", sessionId)
      .toString()
    main.post {
      try {
        sink?.success(json)
      } catch (_: Exception) {
        // Ignore if Dart listener detached during activity teardown.
      }
    }
  }
}
