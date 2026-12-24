import 'dart:async';
import 'dart:collection';
import 'dart:convert';
import 'dart:io';
import 'dart:typed_data';

import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:http/http.dart' as http;
import 'package:path_provider/path_provider.dart';

import '../../../stores/stores.dart';

/// Persistent disk + bounded in-memory LRU image cache with in-flight request
/// deduplication and controlled background prefetching.
class RemoteImageCache {
  RemoteImageCache(
    this.client, {
    this.directory,
    this.useDiskCache = true,
    this.maxMemoryBytes = 48 * 1024 * 1024,
    this.maxMemoryEntries = 48,
  });

  final http.Client client;
  final Future<Directory> Function()? directory;
  final bool useDiskCache;
  final int maxMemoryBytes;
  final int maxMemoryEntries;

  final LinkedHashMap<String, Uint8List> _memory = LinkedHashMap();
  final Map<String, Future<Uint8List>> _inflight = {};
  int _memoryBytes = 0;
  Directory? _cacheDir;
  bool _diskUnavailable = false;

  /// Synchronously returns cached bytes if already resident in memory.
  Uint8List? peek(String url) {
    final hit = _memory.remove(url);
    if (hit != null) {
      _memory[url] = hit;
    }
    return hit;
  }

  /// Loads image bytes from memory cache -> disk cache -> HTTP, deduplicating
  /// concurrent requests for the same URL.
  Future<Uint8List> get(String url) {
    final cached = peek(url);
    if (cached != null) {
      return Future.value(cached);
    }
    final existing = _inflight[url];
    if (existing != null) {
      return existing;
    }
    final future = _fetchAndCache(url);
    _inflight[url] = future;
    future.whenComplete(() {
      if (identical(_inflight[url], future)) {
        _inflight.remove(url);
      }
    });
    return future;
  }

  /// Prefetches [urls] in the background with bounded concurrency, silently
  /// ignoring failures.
  Future<void> prefetch(Iterable<String> urls, {int concurrency = 2}) async {
    final queue = <String>[
      for (final url in urls)
        if (url.isNotEmpty && !_memory.containsKey(url)) url,
    ];
    if (queue.isEmpty) return;

    var cursor = 0;
    Future<void> worker() async {
      while (cursor < queue.length) {
        final url = queue[cursor++];
        try {
          await get(url);
        } catch (_) {
          // Prefetch is best-effort.
        }
      }
    }

    final workerCount = concurrency.clamp(1, queue.length);
    await Future.wait([for (var i = 0; i < workerCount; i++) worker()]);
  }

  Future<Uint8List> _fetchAndCache(String url) async {
    final diskFile = await _fileFor(url);
    if (diskFile != null) {
      try {
        if (await diskFile.exists()) {
          final bytes = await diskFile.readAsBytes();
          if (bytes.isNotEmpty) {
            _putMemory(url, bytes);
            return bytes;
          }
        }
      } catch (_) {
        // Fall through to network fetch if disk read fails.
      }
    }

    final response = await client.get(Uri.parse(url));
    checkResponse(response);
    final bytes = response.bodyBytes;
    _putMemory(url, bytes);

    if (diskFile != null) {
      unawaited(_writeDisk(diskFile, bytes));
    }
    return bytes;
  }

  void _putMemory(String url, Uint8List bytes) {
    final prev = _memory.remove(url);
    if (prev != null) {
      _memoryBytes -= prev.lengthInBytes;
    }
    if (bytes.lengthInBytes > maxMemoryBytes) {
      return;
    }
    _memory[url] = bytes;
    _memoryBytes += bytes.lengthInBytes;
    while (_memory.length > maxMemoryEntries || _memoryBytes > maxMemoryBytes) {
      final oldestKey = _memory.keys.first;
      final removed = _memory.remove(oldestKey);
      if (removed != null) {
        _memoryBytes -= removed.lengthInBytes;
      }
    }
  }

  Future<File?> _fileFor(String url) async {
    if (!useDiskCache || _diskUnavailable) return null;
    try {
      _cacheDir ??= await Directory(
        '${(await (directory ?? getApplicationSupportDirectory)()).path}/image_cache',
      ).create(recursive: true);
      return File('${_cacheDir!.path}/${_cacheKey(url)}');
    } catch (_) {
      // In unit tests without path_provider platform channels, fall back to
      // memory-only caching seamlessly.
      _diskUnavailable = true;
      return null;
    }
  }

  Future<void> _writeDisk(File target, Uint8List bytes) async {
    final tmp = File('${target.path}.tmp');
    try {
      await tmp.writeAsBytes(bytes, flush: true);
      await tmp.rename(target.path);
    } catch (_) {
      try {
        if (await tmp.exists()) {
          await tmp.delete();
        }
      } catch (_) {}
    }
  }

  static String _cacheKey(String url) {
    // 64-bit FNV-1a hash + length suffix for compact, filesystem-safe keys.
    var hash = BigInt.parse('cbf29ce484222325', radix: 16);
    final prime = BigInt.parse('100000001b3', radix: 16);
    final mask = (BigInt.one << 64) - BigInt.one;
    for (final byte in utf8.encode(url)) {
      hash = ((hash ^ BigInt.from(byte)) * prime) & mask;
    }
    return '${hash.toRadixString(16).padLeft(16, '0')}_${url.length}';
  }
}

final imageCacheProvider = Provider<RemoteImageCache>(
  (ref) => RemoteImageCache(ref.watch(httpProvider)),
);
