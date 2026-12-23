import 'dart:convert';
import 'dart:io';

import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:path_provider/path_provider.dart';

enum LibrarySortField { addedAt, recentlyPlayed, name, company }

enum LibrarySortDirection { ascending, descending }

typedef LibrarySort = ({
  LibrarySortField field,
  LibrarySortDirection direction,
});

const defaultLibrarySort = (
  field: LibrarySortField.recentlyPlayed,
  direction: LibrarySortDirection.descending,
);

Future<File> librarySortFile() async =>
    File('${(await getApplicationSupportDirectory()).path}/library-sort.json');

Future<LibrarySort> loadLibrarySort(File file) async {
  try {
    if (await file.exists()) {
      final json = jsonDecode(await file.readAsString());
      if (json case {'field': String field, 'direction': String direction}) {
        return (
          field:
              LibrarySortField.values.asNameMap()[field] ??
              defaultLibrarySort.field,
          direction:
              LibrarySortDirection.values.asNameMap()[direction] ??
              defaultLibrarySort.direction,
        );
      }
    }
  } on IOException {
    return defaultLibrarySort;
  } on FormatException {
    return defaultLibrarySort;
  }
  return defaultLibrarySort;
}

Future<void> saveLibrarySort(File file, LibrarySort sort) async {
  await file.writeAsString(
    jsonEncode({'field': sort.field.name, 'direction': sort.direction.name}),
  );
}

final saveLibrarySortProvider = Provider<Future<void> Function(LibrarySort)>(
  (ref) =>
      (sort) async => saveLibrarySort(await librarySortFile(), sort),
);

final initialLibrarySortProvider = Provider((ref) => defaultLibrarySort);

final librarySortProvider =
    NotifierProvider<LibrarySortController, LibrarySort>(
      LibrarySortController.new,
    );

class LibrarySortController extends Notifier<LibrarySort> {
  Future<void> _pending = Future.value();

  @override
  LibrarySort build() => ref.watch(initialLibrarySortProvider);

  Future<void> setField(LibrarySortField field) =>
      _update((field: field, direction: state.direction));

  Future<void> setDirection(LibrarySortDirection direction) =>
      _update((field: state.field, direction: direction));

  Future<void> _update(LibrarySort next) {
    if (state == next) return _pending;
    state = next;
    final persist = ref.read(saveLibrarySortProvider);
    final save = _pending.then((_) => persist(next));
    _pending = save.catchError((Object _) {});
    return save;
  }
}
