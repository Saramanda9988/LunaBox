// ignore_for_file: deprecated_member_use

// ignore: unused_import
import 'package:intl/intl.dart' as intl;

import 'strings.dart';

// ignore_for_file: type=lint

/// The translations for English (`en`).
class StringsEn extends Strings {
  StringsEn([String locale = 'en']) : super(locale);

  @override
  String get library => 'Library';

  @override
  String get stats => 'Stats';

  @override
  String get settings => 'Settings';

  @override
  String get search => 'Search games';

  @override
  String get all => 'All';

  @override
  String get empty => 'Your library is empty';

  @override
  String get emptyHint => 'Import a folder containing a Windows game.';

  @override
  String get noMatches => 'No matching games';

  @override
  String get importFolder => 'Import folder';

  @override
  String get single => 'Single game folder';

  @override
  String get batch => 'Folder containing several games';

  @override
  String get permission => 'File access';

  @override
  String get permissionWhy =>
      'LunaBox needs access to the executable and assets in the game folder. Allow access to all files in system settings.';

  @override
  String get cancel => 'Cancel';

  @override
  String get allow => 'Continue';

  @override
  String get denied => 'Grant file access before importing.';

  @override
  String get imported => 'Games imported';

  @override
  String get status => 'Play status';

  @override
  String get remove => 'Remove from library';

  @override
  String get removeHint =>
      'This also removes its play history. Game files stay on the device.';

  @override
  String get notStarted => 'Not started';

  @override
  String get wantToPlay => 'Want to play';

  @override
  String get playing => 'Playing';

  @override
  String get completed => 'Completed';

  @override
  String get onHold => 'On hold';

  @override
  String get dropped => 'Dropped';

  @override
  String get play => 'Play';

  @override
  String get running => 'Running';

  @override
  String get unavailable =>
      'Launch requires an arm64 device running Android 13 or later.';

  @override
  String get metadata => 'Match metadata';

  @override
  String get recent => 'Recent sessions';

  @override
  String get noSessions => 'No sessions yet';

  @override
  String get total => 'Total playtime';

  @override
  String get gamesPlayed => 'Games played';

  @override
  String get sessions => 'Sessions';

  @override
  String get top => 'Most played';

  @override
  String get day7 => '7 days';

  @override
  String get day30 => '30 days';

  @override
  String get activity => 'Daily playtime';

  @override
  String get ready => 'Ready';

  @override
  String get missing => 'Missing components';

  @override
  String get component => 'Runtime component';

  @override
  String get install => 'Install from file or ZIP';

  @override
  String get granted => 'Granted';

  @override
  String get restricted => 'Access required';

  @override
  String get systemManaged => 'Managed by the folder picker';

  @override
  String get showNsfw => 'Show adult covers';

  @override
  String get about => 'About';

  @override
  String get retry => 'Retry';

  @override
  String get noResults => 'No results';

  @override
  String get searchMeta => 'Search by title';

  @override
  String get detail => 'Game details';

  @override
  String get directory => 'Game directory';

  @override
  String get rating => 'Rating';

  @override
  String get date => 'Release date';

  @override
  String get company => 'Developer';

  @override
  String get missingGame => 'Game removed';

  @override
  String get searchAction => 'Search';

  @override
  String get hour => 'h';

  @override
  String get minute => 'min';

  @override
  String get second => 's';

  @override
  String get runtime => 'Umeshu runtime';

  @override
  String get noCover => 'No cover';

  @override
  String get adultCover => 'Adult cover';

  @override
  String get installed => 'Component installed';

  @override
  String get loadError => 'Could not load';

  @override
  String get resultsHint => 'Enter a title to find metadata.';

  @override
  String get period => 'Period';
}
