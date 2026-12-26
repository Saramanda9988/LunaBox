package io.github.saramanda9988.lunabox.mobile.game

import android.content.Context
import android.system.Os
import org.json.JSONObject
import java.io.File
import java.io.FileOutputStream
import java.io.IOException
import java.io.RandomAccessFile
import java.net.HttpURLConnection
import java.net.URL
import java.net.URLEncoder
import java.util.concurrent.Callable
import java.util.concurrent.Executors
import java.util.concurrent.atomic.AtomicInteger
import java.util.concurrent.atomic.AtomicLong

/**
 * Materializes a lightweight local mirror of a PC-hosted game directory under
 * `files/umeshu/remote_cache/<gameId>`:
 * - Small files (`<= 8 MiB`: `.exe`, `.dll`, `.ini`, fonts, scripts) are fetched eagerly.
 * - Large archives (`> 8 MiB`: `.xp3`, `.pfs`, `.arc`, `.pak`, `.mp4`, etc.) are created
 *   as 0-block sparse files (`ftruncate`) with a shared chunk bitmap so
 *   `libumeshu_remote_vfs.so` streams only the 256 KiB chunks actually read at runtime.
 */
object RemoteGameMirror {
  private const val CHUNK_SIZE = 256L * 1024L
  private const val DEFAULT_CACHE_BUDGET_BYTES = 2L * 1024L * 1024L * 1024L // 2 GiB physical

  private fun cacheRoot(context: Context): File =
    File(context.filesDir, "umeshu/remote_cache").apply { mkdirs() }

  private fun safeId(raw: String): String =
    raw.replace(Regex("[^A-Za-z0-9._-]"), "_").ifBlank { "remote" }

  private fun encodeRelPath(relPath: String): String =
    relPath.split('/').joinToString("/") { segment ->
      URLEncoder.encode(segment, "UTF-8").replace("+", "%20")
    }

  private fun physicalBytes(file: File): Long {
    if (!file.exists()) return 0L
    if (file.isDirectory) {
      var sum = 0L
      file.listFiles()?.forEach { sum += physicalBytes(it) }
      return sum
    }
    return try {
      Os.lstat(file.path).st_blocks * 512L
    } catch (_: Throwable) {
      file.length()
    }
  }

  private fun virtualBytes(file: File): Long {
    if (!file.exists()) return 0L
    if (file.isDirectory) {
      if (file.name == ".umeshu_bitmaps") return 0L
      var sum = 0L
      file.listFiles()?.forEach { sum += virtualBytes(it) }
      return sum
    }
    if (file.name.startsWith(".umeshu_") || file.name == ".last_used") return 0L
    return file.length()
  }

  private fun evictIfNeeded(root: File, keepDirName: String, budgetBytes: Long) {
    val entries = root.listFiles()?.filter { it.isDirectory && it.name != keepDirName } ?: return
    if (entries.isEmpty()) return
    val sized = entries.map { dir ->
      val stamp = File(dir, ".last_used").takeIf { it.isFile }?.lastModified() ?: dir.lastModified()
      Triple(dir, stamp, physicalBytes(dir))
    }.sortedBy { it.second }

    var total = sized.sumOf { it.third } + physicalBytes(File(root, keepDirName))
    for ((dir, _, bytes) in sized) {
      if (total <= budgetBytes) break
      dir.deleteRecursively()
      total -= bytes
    }
  }

  private fun fetchText(urlString: String): String {
    val conn = (URL(urlString).openConnection() as HttpURLConnection).apply {
      connectTimeout = 8000
      readTimeout = 15000
      requestMethod = "GET"
    }
    try {
      val code = conn.responseCode
      if (code !in 200..299) {
        throw IOException("HTTP $code for $urlString")
      }
      return conn.inputStream.bufferedReader(Charsets.UTF_8).use { it.readText() }
    } finally {
      conn.disconnect()
    }
  }

  private fun downloadFile(urlString: String, target: File, mtimeMs: Long) {
    target.parentFile?.mkdirs()
    val tmp = File(target.parentFile, ".dl-${System.nanoTime()}-${target.name}")
    val conn = (URL(urlString).openConnection() as HttpURLConnection).apply {
      connectTimeout = 8000
      readTimeout = 30000
      requestMethod = "GET"
    }
    try {
      val code = conn.responseCode
      if (code !in 200..299) {
        throw IOException("HTTP $code downloading ${target.name}")
      }
      conn.inputStream.use { input ->
        FileOutputStream(tmp).use { out ->
          val buf = ByteArray(65536)
          while (true) {
            val n = input.read(buf)
            if (n <= 0) break
            out.write(buf, 0, n)
          }
        }
      }
      if (mtimeMs > 0) tmp.setLastModified(mtimeMs)
      if (!tmp.renameTo(target)) {
        target.delete()
        if (!tmp.renameTo(target)) {
          throw IOException("Failed to publish downloaded file $target")
        }
      }
    } catch (e: Throwable) {
      tmp.delete()
      throw e
    } finally {
      conn.disconnect()
    }
  }

  fun prepareMirror(
    context: Context,
    serverUrl: String,
    gameId: String,
    budgetBytes: Long = DEFAULT_CACHE_BUDGET_BYTES,
  ): JSONObject {
    val base = serverUrl.trim().trimEnd('/')
    val cleanId = safeId(gameId)
    val remoteGameUrl = "$base/api/v1/games/$gameId"
    val manifest = JSONObject(fetchText("$remoteGameUrl/manifest"))

    val root = cacheRoot(context)
    evictIfNeeded(root, cleanId, budgetBytes)

    val gameDir = File(root, cleanId).apply { mkdirs() }
    val bitmapDir = File(gameDir, ".umeshu_bitmaps").apply { mkdirs() }

    val dirs = manifest.optJSONArray("dirs")
    if (dirs != null) {
      for (i in 0 until dirs.length()) {
        val rel = dirs.getString(i)
        if (rel.isNotBlank() && !rel.contains("..")) {
          File(gameDir, rel).mkdirs()
        }
      }
    }

    val files = manifest.getJSONArray("files")
    val smallTasks = mutableListOf<Triple<String, File, Long>>()
    val sparseIndexLines = mutableListOf<String>()
    var sparseCount = 0
    var virtualTotal = 0L

    for (i in 0 until files.length()) {
      val item = files.getJSONObject(i)
      val rel = item.getString("path")
      if (rel.isBlank() || rel.contains("..")) continue
      val size = item.getLong("size")
      val mtimeMs = item.optLong("mtime_ns", 0L) / 1_000_000L
      val isSparse = item.optBoolean("sparse", false)
      val target = File(gameDir, rel)
      target.parentFile?.mkdirs()
      virtualTotal += size

      if (isSparse && size > 0L) {
        val entryId = sparseCount.toString()
        sparseCount++
        sparseIndexLines.add("$entryId\t$size\t$rel")

        val bmFile = File(bitmapDir, "$entryId.bm")
        val numChunks = ((size + CHUNK_SIZE - 1L) / CHUNK_SIZE).coerceAtLeast(1L)
        val sameSparse = target.isFile &&
          target.length() == size &&
          bmFile.isFile &&
          bmFile.length() == numChunks &&
          (mtimeMs <= 0L || kotlin.math.abs(target.lastModified() - mtimeMs) <= 2000L)

        if (!sameSparse) {
          if (target.exists()) target.delete()
          RandomAccessFile(target, "rw").use { it.setLength(size) }
          if (mtimeMs > 0L) target.setLastModified(mtimeMs)
          if (bmFile.exists()) bmFile.delete()
          RandomAccessFile(bmFile, "rw").use { it.setLength(numChunks) }
        }
      } else {
        val sameSmall = target.isFile &&
          target.length() == size &&
          (size == 0L || physicalBytes(target) >= size) &&
          (mtimeMs <= 0L || kotlin.math.abs(target.lastModified() - mtimeMs) <= 2000L)
        if (!sameSmall) {
          smallTasks.add(Triple(rel, target, mtimeMs))
        }
      }
    }

    val downloadedCount = AtomicInteger(0)
    val downloadedBytes = AtomicLong(0L)
    if (smallTasks.isNotEmpty()) {
      val pool = Executors.newFixedThreadPool(4)
      try {
        val futures = smallTasks.map { (rel, target, mtimeMs) ->
          pool.submit(
            Callable {
              downloadFile("$remoteGameUrl/file/${encodeRelPath(rel)}", target, mtimeMs)
              downloadedCount.incrementAndGet()
              downloadedBytes.addAndGet(target.length())
            },
          )
        }
        for (f in futures) f.get()
      } finally {
        pool.shutdownNow()
      }
    }

    val indexFile = File(gameDir, ".umeshu_sparse_index")
    val indexTmp = File(gameDir, ".umeshu_sparse_index.tmp")
    indexTmp.writeText(sparseIndexLines.joinToString("\n") + if (sparseIndexLines.isNotEmpty()) "\n" else "")
    if (!indexTmp.renameTo(indexFile)) {
      indexFile.delete()
      indexTmp.renameTo(indexFile)
    }

    File(gameDir, ".last_used").writeText(System.currentTimeMillis().toString())

    val vfsLib = File(context.applicationInfo.nativeLibraryDir, "libumeshu_remote_vfs.so")
    check(vfsLib.isFile) { "Missing native library: ${vfsLib.path}" }

    return JSONObject()
      .put("local_game_dir", gameDir.path)
      .put("remote_game_url", remoteGameUrl)
      .put("remote_vfs_lib", vfsLib.path)
      .put("virtual_bytes", virtualTotal)
      .put("physical_bytes", physicalBytes(gameDir))
      .put("sparse_files", sparseCount)
      .put("downloaded_files", downloadedCount.get())
      .put("downloaded_bytes", downloadedBytes.get())
  }

  fun cacheStats(context: Context): JSONObject {
    val root = cacheRoot(context)
    val dirs = root.listFiles()?.filter { it.isDirectory } ?: emptyList()
    var physical = 0L
    var virtual = 0L
    for (dir in dirs) {
      physical += physicalBytes(dir)
      virtual += virtualBytes(dir)
    }
    return JSONObject()
      .put("game_count", dirs.size)
      .put("physical_bytes", physical)
      .put("virtual_bytes", virtual)
  }

  fun clearCache(context: Context) {
    val root = cacheRoot(context)
    root.listFiles()?.forEach { it.deleteRecursively() }
  }
}
