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
  String get appearance => 'Appearance';

  @override
  String get theme => 'Theme';

  @override
  String get selectTheme => 'Choose theme';

  @override
  String get language => 'Language';

  @override
  String get selectLanguage => 'Choose language';

  @override
  String get chinese => '简体中文';

  @override
  String get english => 'English';

  @override
  String get systemMode => 'System';

  @override
  String get lightMode => 'Light';

  @override
  String get darkMode => 'Dark';

  @override
  String get localGame => 'Local game';

  @override
  String get clearFilters => 'Clear filters';

  @override
  String get search => 'Search games';

  @override
  String get sortBy => 'Sort by';

  @override
  String get sortOrder => 'Order';

  @override
  String get sortAddedAt => 'Date added';

  @override
  String get sortRecentlyPlayed => 'Recently played';

  @override
  String get sortName => 'Title';

  @override
  String get sortCompany => 'Developer';

  @override
  String get sortAscending => 'Ascending';

  @override
  String get sortDescending => 'Descending';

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
  String get tabOverview => 'Overview';

  @override
  String get tabLaunchConfig => 'Launch';

  @override
  String get tabPlayData => 'Play data';

  @override
  String get summary => 'Summary';

  @override
  String get screenshots => 'Screenshots';

  @override
  String get close => 'Close';

  @override
  String get zoomIn => 'Zoom in';

  @override
  String get zoomOut => 'Zoom out';

  @override
  String get resetZoom => 'Reset zoom';

  @override
  String get saveToGallery => 'Save to gallery';

  @override
  String get savedToGallery => 'Saved to gallery';

  @override
  String get expand => 'Show more';

  @override
  String get collapse => 'Show less';

  @override
  String get gameInfo => 'Game info';

  @override
  String get executable => 'Executable';

  @override
  String get source => 'Source';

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
  String get runtime => 'Runtime';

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

  @override
  String get runtimeBundledHint =>
      'Runtime components are bundled in the app and ready automatically.';

  @override
  String get runtimeMissingHint =>
      'Some runtime components are missing. You can install them below.';

  @override
  String get bundledComponents => 'Bundled components';

  @override
  String get installComponentHint =>
      'Tap the action button on any component to install or override it from a local file or ZIP.';

  @override
  String get replaceComponent => 'Install or replace component';

  @override
  String get runtimeUnavailableShort => 'Unavailable';

  @override
  String get overrideComponent => 'Advanced: Override component';

  @override
  String get overrideComponentHint =>
      'Only needed to override a custom Turnip driver, MIDI SoundFont, or test package.';

  @override
  String get launchSettings => 'Launch & touch';

  @override
  String get inputAndOverlay => 'Touch & overlay';

  @override
  String get showOverlay => 'In-game overlay bar';

  @override
  String get showOverlayHint =>
      'Show touch mode, fast-forward, keyboard, scaling, FPS, and exit controls in-game.';

  @override
  String get touchMode => 'Touch mode';

  @override
  String get touchDirect => 'Direct touch';

  @override
  String get touchTrackpad => 'Trackpad (relative cursor)';

  @override
  String get touchGesturesHint =>
      'Gestures: two-finger tap = right-click, two-finger drag = scroll wheel.';

  @override
  String get fastForwardMode => 'Fast-forward (Ctrl) mode';

  @override
  String get ffHold => 'Hold to fast-forward';

  @override
  String get ffToggle => 'Tap to toggle';

  @override
  String get displayAndCompat => 'Display & compatibility';

  @override
  String get scalingMode => 'Scaling';

  @override
  String get scaleFit => 'Fit';

  @override
  String get scaleInteger => 'Integer';

  @override
  String get scaleStretch => 'Stretch';

  @override
  String get scaleFill => 'Fill (crop)';

  @override
  String get frameRateCap => 'Frame rate cap';

  @override
  String get auto => 'Auto';

  @override
  String get fpsUnlimited => 'Unlimited';

  @override
  String get graphicsPath => 'Graphics backend';

  @override
  String get textLocale => 'Text locale';

  @override
  String get localeJa => 'Japanese (Shift-JIS)';

  @override
  String get localeZhCn => 'Simplified Chinese (GBK)';

  @override
  String get localeZhTw => 'Traditional Chinese (Big5)';

  @override
  String get localeUtf8 => 'UTF-8';

  @override
  String get prefixMaintenance => 'Prefix maintenance';

  @override
  String get resetPrefix => 'Reset Wine prefix';

  @override
  String get resetPrefixConfirm =>
      'This clears and re-initializes the Wine prefix for this game. Game files stay intact, but saves inside C: user folders will be removed.';

  @override
  String get resetPrefixDone => 'Wine prefix reset';

  @override
  String get restoreDefaults => 'Restore defaults';

  @override
  String get save => 'Save';

  @override
  String get saved => 'Settings saved';

  @override
  String get fexTso => 'FEX memory ordering (TSO)';

  @override
  String get fexTsoOn => 'On (recommended, prevents lock stalls)';

  @override
  String get fexTsoOff => 'Off (weak ordering)';

  @override
  String get upscaler => 'Upscaler';

  @override
  String get upscalerOff => 'Off';

  @override
  String get upscalerFsr1 => 'FSR 1.0 (2x)';

  @override
  String get upscalerAnime4kFast => 'Anime4K Fast (2x)';

  @override
  String get windowMode => 'Window mode';

  @override
  String get windowFullscreen => 'Fullscreen';

  @override
  String get windowWindowed => 'Windowed';

  @override
  String get orientation => 'Screen orientation';

  @override
  String get orientationLandscape => 'Landscape';

  @override
  String get orientationPortrait => 'Portrait';

  @override
  String get virtualDesktop => 'Virtual desktop resolution';

  @override
  String get gameResolution => 'Game resolution';

  @override
  String get resolutionHint => 'Auto if empty, e.g. 1920x1080';

  @override
  String get runtimeAndFonts => 'Runtime & fonts';

  @override
  String get audioDriver => 'Audio driver';

  @override
  String get audioAaudio => 'AAudio';

  @override
  String get audioDisabled => 'Disabled';

  @override
  String get fontSmoothing => 'Font smoothing';

  @override
  String get fontSmoothingGame => 'Game default';

  @override
  String get fontSmoothingOn => 'Force on';

  @override
  String get fontSmoothingOff => 'Force off';

  @override
  String get executableOverride => 'Executable override';

  @override
  String get executableHint => 'Leave blank to use auto-detected executable';

  @override
  String get customValue => 'Custom…';

  @override
  String get workingDir => 'Working directory';

  @override
  String get workingDirHint => 'Relative to game folder (defaults to \'.\')';

  @override
  String get prefixId => 'Custom Wine prefix ID';

  @override
  String get prefixIdHint => 'Leave blank for per-game prefix';

  @override
  String get extraArgs => 'Extra arguments';

  @override
  String get extraArgsHint => 'One argument per line';

  @override
  String get discImages => 'Disc images';

  @override
  String get discImagesHint => 'One disc image path per line';

  @override
  String get dllOverrides => 'DLL overrides (WINEDLLOVERRIDES)';

  @override
  String get dllOverridesHint => 'One per line: name=n,b';

  @override
  String get fontMap => 'Font substitution map';

  @override
  String get fontMapHint => 'One per line, e.g. MS Gothic=Noto Sans CJK JP';

  @override
  String get driverAndCompat => 'Driver & translator';

  @override
  String get turnipDriver => 'Mesa Turnip driver';

  @override
  String get triStateOn => 'On';

  @override
  String get triStateOff => 'Off';

  @override
  String get turnipDebug => 'Turnip debug flags (TU_DEBUG)';

  @override
  String get turnipDebugHint =>
      'Defaults to sysmem,noubwc when Turnip is active';

  @override
  String get fexX87ReducedPrecision => 'FEX x87 reduced precision';

  @override
  String get advancedSettings => 'Advanced settings';

  @override
  String get graphicsAndDriver => 'Graphics & driver';

  @override
  String get windowsVersion => 'Windows version';

  @override
  String get pcRemoteLibrary => 'PC remote library';

  @override
  String get pcRemoteUsbPreset => 'USB Type-C';

  @override
  String get pcRemoteLanPreset => 'LAN';

  @override
  String get pcRemoteServerHint =>
      'e.g. http://127.0.0.1:17321 or http://192.168.x.x:17321';

  @override
  String get pcRemoteConnect => 'Connect';

  @override
  String get pcRemoteImport => 'Add to library';

  @override
  String get pcRemoteOpenDetail => 'Open';

  @override
  String pcRemoteImported(String name) {
    return 'Added to library: $name';
  }

  @override
  String get pcRemoteImporting => 'Importing…';

  @override
  String get pcRemoteClearCache => 'Clear cache';

  @override
  String get pcRemoteCacheCleared => 'Remote cache cleared';

  @override
  String pcRemoteCacheUsage(String physical, String virtual) {
    return 'Local cache $physical (of $virtual)';
  }

  @override
  String get pcRemoteEmptyHint =>
      'Start the bridge on your PC, then tap Connect:\npython tools/pc_game_bridge.py --root \"<games_dir>\" --adb-reverse';

  @override
  String get resolutionAndPaths => 'Resolution & paths';

  @override
  String get done => 'Done';

  @override
  String get advancedOverrides => 'Overrides & debug';

  @override
  String advancedOverridesCount(int count) {
    return '$count customized';
  }

  @override
  String get dxvkConfOverrides => 'DXVK config overrides';

  @override
  String get dxvkConfHint => 'One per line, e.g. dxvk.enableAsync=True';

  @override
  String get wineDebug => 'WINEDEBUG filter';

  @override
  String get wineDebugHint => 'Defaults to -all,err+all';

  @override
  String get envOverrides => 'Environment overrides';

  @override
  String get envOverridesHint => 'One per line: KEY=VALUE';

  @override
  String get redetectGame => 'Re-detect game';

  @override
  String get redetectGameHint =>
      'Rescan the game folder to refresh architecture and recommended graphics backend';

  @override
  String redetectGameDone(String arch, String graphics) {
    return 'Game info refreshed ($arch / $graphics)';
  }
}
