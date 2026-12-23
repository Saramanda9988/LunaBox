import 'dart:io';

import 'package:umeshu/umeshu.dart';

import '../repositories/games_repository.dart';

enum ImportMode { single, batch }

class FolderImporter {
  FolderImporter(this.games, this.runtime);
  final GamesRepository games;
  final Umeshu runtime;

  Future<int> import(String root, ImportMode mode) async {
    final directory = Directory(await Directory(root).resolveSymbolicLinks());
    final supported = await runtime.isSupported();
    final candidates = mode == ImportMode.single
        ? [directory]
        : await directory
              .list(followLinks: false)
              .where((e) => e is Directory)
              .cast<Directory>()
              .toList();
    var added = 0;
    for (final folder in candidates) {
      if (await games.byDirectory(folder.path) != null) {
        continue;
      }
      final candidate = await _executable(folder, 2);
      if (candidate == null) {
        continue;
      }
      String executable = candidate;
      String? facts;
      if (supported) {
        try {
          final detected = await runtime.detect(folder.path);
          facts = detected.rawJson;
          if (detected.primaryExecutable.isNotEmpty) {
            executable = detected.primaryExecutable;
          }
        } on UmeshuException {
          // Preserve the library entry. Launch retries detection after runtime setup.
        }
      }
      final name = folder.uri.pathSegments.lastWhere(
        (part) => part.isNotEmpty,
        orElse: () => folder.path,
      );
      if (await games.importFolder(
            folder.path,
            name,
            executable,
            facts: facts,
          ) !=
          null) {
        added++;
      }
    }
    return added;
  }

  Future<String?> _executable(Directory directory, int depth) async {
    final files = await directory.list(followLinks: false).toList()
      ..sort((a, b) => a.path.compareTo(b.path));
    for (final entry in files.whereType<File>()) {
      if (entry.path.toLowerCase().endsWith('.exe')) {
        return entry.path.substring(directory.path.length + 1);
      }
    }
    if (depth > 0) {
      for (final child in files.whereType<Directory>()) {
        final nested = await _executable(child, depth - 1);
        if (nested != null) {
          return '${child.path.substring(directory.path.length + 1)}/$nested';
        }
      }
    }
    return null;
  }
}
