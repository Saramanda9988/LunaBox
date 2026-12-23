import 'dart:io';

import 'package:http/http.dart' as http;
import 'package:path_provider/path_provider.dart';
import 'package:uuid/uuid.dart';

import '../../../stores/stores.dart';

class CoverCache {
  CoverCache(this.client, {this.directory = getApplicationSupportDirectory});
  final http.Client client;
  final Future<Directory> Function() directory;

  Future<String> download(String url) async {
    if (url.isEmpty) {
      return '';
    }
    final response = await client.get(Uri.parse(url));
    checkResponse(response);
    final dir = await Directory('${(await directory()).path}/covers')
        .create(recursive: true);
    final file = File('${dir.path}/${const Uuid().v4()}');
    try {
      await file.writeAsBytes(response.bodyBytes, flush: true);
      return file.path;
    } catch (_) {
      if (await file.exists()) {
        await file.delete();
      }
      rethrow;
    }
  }
}
