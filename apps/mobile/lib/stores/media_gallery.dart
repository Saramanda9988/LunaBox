import 'dart:io';

import 'package:flutter/services.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:path_provider/path_provider.dart';

const _mediaChannel = MethodChannel(
  'io.github.saramanda9988.lunabox.mobile/media',
);

typedef GalleryImageSaver = Future<String> Function(
  Uint8List bytes, {
  String? baseName,
});

final gallerySaverProvider = Provider<GalleryImageSaver>(
  (_) => saveImageToGallery,
);

({String mimeType, String extension}) detectImageFormat(Uint8List bytes) {
  if (bytes.length >= 4 &&
      bytes[0] == 0x89 &&
      bytes[1] == 0x50 &&
      bytes[2] == 0x4E &&
      bytes[3] == 0x47) {
    return (mimeType: 'image/png', extension: 'png');
  }
  if (bytes.length >= 12 &&
      bytes[0] == 0x52 &&
      bytes[1] == 0x49 &&
      bytes[2] == 0x46 &&
      bytes[3] == 0x46 &&
      bytes[8] == 0x57 &&
      bytes[9] == 0x45 &&
      bytes[10] == 0x42 &&
      bytes[11] == 0x50) {
    return (mimeType: 'image/webp', extension: 'webp');
  }
  if (bytes.length >= 4 &&
      bytes[0] == 0x47 &&
      bytes[1] == 0x49 &&
      bytes[2] == 0x46 &&
      bytes[3] == 0x38) {
    return (mimeType: 'image/gif', extension: 'gif');
  }
  return (mimeType: 'image/jpeg', extension: 'jpg');
}

String _sanitizeFileName(String? raw) {
  final cleaned = (raw ?? '')
      .replaceAll(RegExp(r'[^\w\u4e00-\u9fff-]+'), '_')
      .replaceAll(RegExp(r'_+'), '_')
      .replaceAll(RegExp(r'^_|_$'), '');
  final prefix = cleaned.isEmpty ? 'lunabox' : cleaned;
  return prefix.length > 48 ? prefix.substring(0, 48) : prefix;
}

/// Saves original image bytes to the system gallery on Android (via MediaStore)
/// or to the local downloads/documents directory on desktop platforms.
Future<String> saveImageToGallery(Uint8List bytes, {String? baseName}) async {
  final format = detectImageFormat(bytes);
  final stamp = DateTime.now().millisecondsSinceEpoch;
  final fileName = '${_sanitizeFileName(baseName)}_$stamp.${format.extension}';

  if (Platform.isAndroid) {
    final saved = await _mediaChannel.invokeMethod<String>('saveImage', {
      'bytes': bytes,
      'fileName': fileName,
      'mimeType': format.mimeType,
    });
    return saved ?? fileName;
  }

  final dir =
      await getDownloadsDirectory() ?? await getApplicationDocumentsDirectory();
  final outDir = await Directory('${dir.path}/LunaBox').create(recursive: true);
  final file = File('${outDir.path}/$fileName');
  await file.writeAsBytes(bytes, flush: true);
  return file.path;
}
