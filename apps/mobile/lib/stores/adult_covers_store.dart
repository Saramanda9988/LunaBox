import 'dart:io';

import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:path_provider/path_provider.dart';

Future<File> _adultCoverFlag() async =>
    File('${(await getApplicationSupportDirectory()).path}/show-adult-covers');

final adultCoversProvider = FutureProvider(
  (ref) async => (await _adultCoverFlag()).exists(),
);

Future<void> setAdultCovers(bool enabled) async {
  final file = await _adultCoverFlag();
  if (enabled) {
    await file.create(recursive: true);
  } else if (await file.exists()) {
    await file.delete();
  }
}
