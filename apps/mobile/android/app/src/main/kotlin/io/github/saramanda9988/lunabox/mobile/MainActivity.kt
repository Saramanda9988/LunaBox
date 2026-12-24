package io.github.saramanda9988.lunabox.mobile

import android.content.ContentValues
import android.media.MediaScannerConnection
import android.os.Build
import android.os.Environment
import android.os.Handler
import android.os.Looper
import android.provider.MediaStore
import io.flutter.embedding.android.FlutterActivity
import io.flutter.embedding.engine.FlutterEngine
import io.flutter.plugin.common.MethodChannel
import java.io.File
import java.io.IOException
import java.util.concurrent.Executors

class MainActivity : FlutterActivity() {
  private val ioExecutor = Executors.newSingleThreadExecutor()
  private val mainHandler = Handler(Looper.getMainLooper())

  override fun configureFlutterEngine(flutterEngine: FlutterEngine) {
    super.configureFlutterEngine(flutterEngine)
    MethodChannel(flutterEngine.dartExecutor.binaryMessenger, MEDIA_CHANNEL)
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
  }

  override fun onDestroy() {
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
  }
}
