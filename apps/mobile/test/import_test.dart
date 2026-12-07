import 'dart:io';

import 'package:drift/native.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:lunabox_mobile/data/db/database.dart';
import 'package:lunabox_mobile/data/repositories/games.dart';
import 'package:lunabox_mobile/import/folder_import.dart';
import 'package:umeshu/umeshu.dart';

class UnsupportedRuntime extends Umeshu {
  @override
  Future<bool> isSupported() async => false;
}

void main() {
  test(
    'single and batch import respect depth, links and directory identity',
    () async {
      final root = await Directory.systemTemp.createTemp('lunabox-library');
      final db = AppDatabase(NativeDatabase.memory());
      addTearDown(() async {
        await db.close();
        await root.delete(recursive: true);
      });
      for (final path in [
        'First/game.EXE',
        'Second/data/bin/game.exe',
        'TooDeep/a/b/c/game.exe',
        'Empty/readme.txt',
      ]) {
        await File('${root.path}/$path').create(recursive: true);
      }
      await Link('${root.path}/alias').create('${root.path}/First');
      final games = GamesRepository(db);
      final importer = FolderImporter(games, UnsupportedRuntime());
      expect(await importer.import('${root.path}/First', ImportMode.single), 1);
      expect(await importer.import(root.path, ImportMode.batch), 1);
      expect(await importer.import(root.path, ImportMode.batch), 0);
      final entries = await games.watchAll().first;
      expect(entries.map((g) => g.name), ['First', 'Second']);
      expect(entries.last.path, 'data/bin/game.exe');
    },
  );
}
