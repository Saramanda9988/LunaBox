package io.github.saramanda9988.lunabox.mobile

import android.content.ContentValues
import android.content.Intent
import android.media.MediaScannerConnection
import android.os.Build
import android.os.Environment
import android.os.Handler
import android.os.Looper
import android.provider.MediaStore
import io.flutter.embedding.android.FlutterActivity
import io.flutter.embedding.engine.FlutterEngine
import io.flutter.plugin.common.EventChannel
import io.flutter.plugin.common.MethodChannel
import io.github.saramanda9988.lunabox.mobile.game.LunaGameActivity
import io.github.saramanda9988.lunabox.mobile.game.LunaGameSessionBus
import io.github.saramanda9988.lunabox.mobile.game.RemoteGameMirror
import io.umeshu.runtime.ui.UmeshuLaunchRequest
import org.json.JSONObject
import java.io.File
import java.io.IOException
import java.util.UUID
import java.util.concurrent.Executors

class MainActivity : FlutterActivity() {
  private val ioExecutor = Executors.newSingleThreadExecutor()
  private val mainHandler = Handler(Looper.getMainLooper())
  private var pendingGameResult: MethodChannel.Result? = null

  override fun configureFlutterEngine(flutterEngine: FlutterEngine) {
    super.configureFlutterEngine(flutterEngine)
    val messenger = flutterEngine.dartExecutor.binaryMessenger

    MethodChannel(messenger, MEDIA_CHANNEL)
      .setMethodCallHandler { call, result ->
        if (call.method != "saveImage") {
          result.notImplemented()
          return@setMethodCallHandler
        }
        val bytes = call.argument<ByteArray>("bytes")
        val fileName = call.argument<String>("fileName")
        val mimeType = call.argument<String>("mimeType") ?: "image/jpeg"
        if (bytes == null || bytes.isEmpty() || fileName.isNullOrBlank()) {
          result.error("INVALID_ARGS", "Missing image bytes or file name", null)
          return@setMethodCallHandler
        }
        ioExecutor.execute {
          try {
            val savedPath = saveImageToGallery(bytes, fileName, mimeType)
            mainHandler.post { result.success(savedPath) }
          } catch (e: Exception) {
            mainHandler.post {
              result.error("SAVE_FAILED", e.message ?: "Failed to save image", null)
            }
          }
        }
      }

    EventChannel(messenger, GAME_EVENTS_CHANNEL).setStreamHandler(
      object : EventChannel.StreamHandler {
        override fun onListen(arguments: Any?, events: EventChannel.EventSink?) {
          LunaGameSessionBus.attachSink(events)
        }

        override fun onCancel(arguments: Any?) {
          LunaGameSessionBus.attachSink(null)
        }
      },
    )

    MethodChannel(messenger, GAME_SESSION_CHANNEL)
      .setMethodCallHandler { call, result ->
        if (call.method != "launch") {
          result.notImplemented()
          return@setMethodCallHandler
        }
        if (pendingGameResult != null) {
          result.error("invalid_argument", "A game launch is already pending", null)
          return@setMethodCallHandler
        }
        val requestJson = call.argument<String>("requestJson")
        if (requestJson.isNullOrBlank()) {
          result.error("invalid_argument", "Missing launch request JSON", null)
          return@setMethodCallHandler
        }
        try {
          val json = JSONObject(requestJson)
          fun optStr(key: String): String? = if (json.isNull(key)) null else json.optString(key).takeUnless { it.isBlank() }
          val request = UmeshuLaunchRequest(
            title = json.getString("title"),
            gameDir = json.getString("game_dir"),
            sessionId = optStr("session_id") ?: UUID.randomUUID().toString(),
            planJson = optStr("plan_json"),
            settingsJson = optStr("settings_json"),
            overridesJson = optStr("overrides_json"),
            showOverlay = json.optBoolean("show_overlay", true),
          )
          pendingGameResult = result
          @Suppress("DEPRECATION")
          startActivityForResult(LunaGameActivity.createIntent(this, request), GAME_LAUNCH_REQUEST)
        } catch (e: Exception) {
          pendingGameResult = null
          result.error("internal_error", e.message ?: e.javaClass.simpleName, null)
        }
      }

    MethodChannel(messenger, REMOTE_PC_CHANNEL)
      .setMethodCallHandler { call, result ->
        when (call.method) {
          "prepareMirror" -> {
            val serverUrl = call.argument<String>("serverUrl")
            val gameId = call.argument<String>("gameId")
            if (serverUrl.isNullOrBlank() || gameId.isNullOrBlank()) {
              result.error("INVALID_ARGS", "Missing serverUrl or gameId", null)
              return@setMethodCallHandler
            }
            ioExecutor.execute {
              try {
                val info = RemoteGameMirror.prepareMirror(applicationContext, serverUrl, gameId)
                mainHandler.post { result.success(info.toString()) }
              } catch (e: Exception) {
                mainHandler.post {
                  result.error("MIRROR_FAILED", e.message ?: e.javaClass.simpleName, null)
                }
              }
            }
          }
          "cacheStats" -> {
            ioExecutor.execute {
              try {
                val stats = RemoteGameMirror.cacheStats(applicationContext)
                mainHandler.post { result.success(stats.toString()) }
              } catch (e: Exception) {
                mainHandler.post {
                  result.error("CACHE_ERROR", e.message ?: e.javaClass.simpleName, null)
                }
              }
            }
          }
          "clearCache" -> {
            ioExecutor.execute {
              try {
                RemoteGameMirror.clearCache(applicationContext)
                mainHandler.post { result.success(null) }
              } catch (e: Exception) {
                mainHandler.post {
                  result.error("CACHE_ERROR", e.message ?: e.javaClass.simpleName, null)
                }
              }
            }
          }
          else -> result.notImplemented()
        }
      }
  }

  @Suppress("DEPRECATION")
  override fun onActivityResult(requestCode: Int, resultCode: Int, data: Intent?) {
    if (requestCode == GAME_LAUNCH_REQUEST) {
      val reply = pendingGameResult
      pendingGameResult = null
      val json = data?.getStringExtra(LunaGameActivity.EXTRA_RESULT_JSON)
      if (reply != null) {
        if (!json.isNullOrBlank()) {
          reply.success(json)
        } else {
          reply.error("internal_error", "Missing game session result", null)
        }
      }
      return
    }
    super.onActivityResult(requestCode, resultCode, data)
  }

  override fun onDestroy() {
    LunaGameSessionBus.attachSink(null)
    pendingGameResult?.error("unsupported", "Host activity destroyed", null)
    pendingGameResult = null
    ioExecutor.shutdown()
    super.onDestroy()
  }

  private fun saveImageToGallery(
    bytes: ByteArray,
    fileName: String,
    mimeType: String,
  ): String {
    if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.Q) {
      val resolver = applicationContext.contentResolver
      val values = ContentValues().apply {
        put(MediaStore.Images.Media.DISPLAY_NAME, fileName)
        put(MediaStore.Images.Media.MIME_TYPE, mimeType)
        put(MediaStore.Images.Media.RELATIVE_PATH, "${Environment.DIRECTORY_PICTURES}/LunaBox")
        put(MediaStore.Images.Media.IS_PENDING, 1)
      }
      val uri = resolver.insert(MediaStore.Images.Media.EXTERNAL_CONTENT_URI, values)
        ?: throw IOException("Failed to create MediaStore entry")
      try {
        resolver.openOutputStream(uri)?.use { stream ->
          stream.write(bytes)
          stream.flush()
        } ?: throw IOException("Failed to open MediaStore output stream")
        val publish = ContentValues().apply {
          put(MediaStore.Images.Media.IS_PENDING, 0)
        }
        resolver.update(uri, publish, null, null)
        return uri.toString()
      } catch (e: Exception) {
        resolver.delete(uri, null, null)
        throw e
      }
    }

    @Suppress("DEPRECATION")
    val picturesDir = File(
      Environment.getExternalStoragePublicDirectory(Environment.DIRECTORY_PICTURES),
      "LunaBox",
    )
    if (!picturesDir.exists() && !picturesDir.mkdirs()) {
      throw IOException("Failed to create Pictures/LunaBox directory")
    }
    val outFile = File(picturesDir, fileName)
    outFile.writeBytes(bytes)
    MediaScannerConnection.scanFile(
      applicationContext,
      arrayOf(outFile.absolutePath),
      arrayOf(mimeType),
      null,
    )
    return outFile.absolutePath
  }

  companion object {
    private const val MEDIA_CHANNEL = "io.github.saramanda9988.lunabox.mobile/media"
    private const val GAME_SESSION_CHANNEL = "io.github.saramanda9988.lunabox.mobile/game_session"
    private const val GAME_EVENTS_CHANNEL = "io.github.saramanda9988.lunabox.mobile/game_session_events"
    private const val REMOTE_PC_CHANNEL = "io.github.saramanda9988.lunabox.mobile/remote_pc"
    private const val GAME_LAUNCH_REQUEST = 0x554E
  }
}
