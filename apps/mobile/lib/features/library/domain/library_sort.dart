import '../../../db/db.dart';
import '../../../stores/stores.dart';

List<Game> sortLibraryGames(
  List<Game> games,
  LibrarySort sort, {
  Map<String, DateTime> lastPlayed = const {},
}) {
  final direction = sort.direction == LibrarySortDirection.ascending ? 1 : -1;
  final sorted = [...games];
  sorted.sort((left, right) {
    final primary = _compareByField(left, right, sort.field, lastPlayed);
    if (primary != 0) {
      return primary * direction;
    }
    final byName = _compareStrings(left.name, right.name);
    if (byName != 0) return byName;
    final byCompany = _compareStrings(left.company, right.company);
    if (byCompany != 0) return byCompany;
    final byAdded = left.createdAt.compareTo(right.createdAt);
    if (byAdded != 0) return byAdded;
    return left.id.compareTo(right.id);
  });
  return sorted;
}

int _compareByField(
  Game left,
  Game right,
  LibrarySortField field,
  Map<String, DateTime> lastPlayed,
) => switch (field) {
  LibrarySortField.addedAt => left.createdAt.compareTo(right.createdAt),
  LibrarySortField.recentlyPlayed =>
    (lastPlayed[left.id] ?? left.createdAt).compareTo(
      lastPlayed[right.id] ?? right.createdAt,
    ),
  LibrarySortField.name => _compareStrings(left.name, right.name),
  LibrarySortField.company => _compareStrings(left.company, right.company),
};

int _compareStrings(String a, String b) =>
    a.toLowerCase().compareTo(b.toLowerCase());
