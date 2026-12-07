// ignore_for_file: deprecated_member_use
import 'dart:async';

import 'package:flutter/foundation.dart';
import 'package:flutter/widgets.dart';
import 'package:flutter_localizations/flutter_localizations.dart';
import 'package:intl/intl.dart' as intl;

import 'strings_en.dart';
import 'strings_zh.dart';

// ignore_for_file: type=lint

/// Callers can lookup localized strings with an instance of Strings
/// returned by `Strings.of(context)`.
///
/// Applications need to include `Strings.delegate()` in their app's
/// `localizationDelegates` list, and the locales they support in the app's
/// `supportedLocales` list. For example:
///
/// ```dart
/// import 'generated/strings.dart';
///
/// return MaterialApp(
///   localizationsDelegates: Strings.localizationsDelegates,
///   supportedLocales: Strings.supportedLocales,
///   home: MyApplicationHome(),
/// );
/// ```
///
/// ## Update pubspec.yaml
///
/// Please make sure to update your pubspec.yaml to include the following
/// packages:
///
/// ```yaml
/// dependencies:
///   # Internationalization support.
///   flutter_localizations:
///     sdk: flutter
///   intl: any # Use the pinned version from flutter_localizations
///
///   # Rest of dependencies
/// ```
///
/// ## iOS Applications
///
/// iOS applications define key application metadata, including supported
/// locales, in an Info.plist file that is built into the application bundle.
/// To configure the locales supported by your app, you’ll need to edit this
/// file.
///
/// First, open your project’s ios/Runner.xcworkspace Xcode workspace file.
/// Then, in the Project Navigator, open the Info.plist file under the Runner
/// project’s Runner folder.
///
/// Next, select the Information Property List item, select Add Item from the
/// Editor menu, then select Localizations from the pop-up menu.
///
/// Select and expand the newly-created Localizations item then, for each
/// locale your application supports, add a new item and select the locale
/// you wish to add from the pop-up menu in the Value field. This list should
/// be consistent with the languages listed in the Strings.supportedLocales
/// property.
abstract class Strings {
  Strings(String locale)
    : localeName = intl.Intl.canonicalizedLocale(locale.toString());

  final String localeName;

  static Strings of(BuildContext context) {
    return Localizations.of<Strings>(context, Strings)!;
  }

  static const LocalizationsDelegate<Strings> delegate = _StringsDelegate();

  /// A list of this localizations delegate along with the default localizations
  /// delegates.
  ///
  /// Returns a list of localizations delegates containing this delegate along with
  /// GlobalMaterialLocalizations.delegate, GlobalCupertinoLocalizations.delegate,
  /// and GlobalWidgetsLocalizations.delegate.
  ///
  /// Additional delegates can be added by appending to this list in
  /// MaterialApp. This list does not have to be used at all if a custom list
  /// of delegates is preferred or required.
  static const List<LocalizationsDelegate<dynamic>> localizationsDelegates =
      <LocalizationsDelegate<dynamic>>[
        delegate,
        GlobalMaterialLocalizations.delegate,
        GlobalCupertinoLocalizations.delegate,
        GlobalWidgetsLocalizations.delegate,
      ];

  /// A list of this localizations delegate's supported locales.
  static const List<Locale> supportedLocales = <Locale>[
    Locale('en'),
    Locale('zh'),
  ];

  /// No description provided for @library.
  ///
  /// In zh, this message translates to:
  /// **'游戏库'**
  String get library;

  /// No description provided for @stats.
  ///
  /// In zh, this message translates to:
  /// **'统计'**
  String get stats;

  /// No description provided for @settings.
  ///
  /// In zh, this message translates to:
  /// **'设置'**
  String get settings;

  /// No description provided for @search.
  ///
  /// In zh, this message translates to:
  /// **'搜索游戏'**
  String get search;

  /// No description provided for @all.
  ///
  /// In zh, this message translates to:
  /// **'全部'**
  String get all;

  /// No description provided for @empty.
  ///
  /// In zh, this message translates to:
  /// **'游戏库为空'**
  String get empty;

  /// No description provided for @emptyHint.
  ///
  /// In zh, this message translates to:
  /// **'导入含有 Windows 游戏的文件夹。'**
  String get emptyHint;

  /// No description provided for @noMatches.
  ///
  /// In zh, this message translates to:
  /// **'没有符合条件的游戏'**
  String get noMatches;

  /// No description provided for @importFolder.
  ///
  /// In zh, this message translates to:
  /// **'导入文件夹'**
  String get importFolder;

  /// No description provided for @single.
  ///
  /// In zh, this message translates to:
  /// **'单个游戏文件夹'**
  String get single;

  /// No description provided for @batch.
  ///
  /// In zh, this message translates to:
  /// **'包含多个游戏的文件夹'**
  String get batch;

  /// No description provided for @permission.
  ///
  /// In zh, this message translates to:
  /// **'文件访问权限'**
  String get permission;

  /// No description provided for @permissionWhy.
  ///
  /// In zh, this message translates to:
  /// **'LunaBox 需要读取所选游戏目录的可执行文件和资源。请在系统设置中允许访问所有文件。'**
  String get permissionWhy;

  /// No description provided for @cancel.
  ///
  /// In zh, this message translates to:
  /// **'取消'**
  String get cancel;

  /// No description provided for @allow.
  ///
  /// In zh, this message translates to:
  /// **'继续'**
  String get allow;

  /// No description provided for @denied.
  ///
  /// In zh, this message translates to:
  /// **'请授予文件访问权限后再次导入。'**
  String get denied;

  /// No description provided for @imported.
  ///
  /// In zh, this message translates to:
  /// **'导入游戏数'**
  String get imported;

  /// No description provided for @status.
  ///
  /// In zh, this message translates to:
  /// **'游玩状态'**
  String get status;

  /// No description provided for @remove.
  ///
  /// In zh, this message translates to:
  /// **'从游戏库移除'**
  String get remove;

  /// No description provided for @removeHint.
  ///
  /// In zh, this message translates to:
  /// **'同时删除此游戏的游玩记录，游戏文件保留在设备上。'**
  String get removeHint;

  /// No description provided for @notStarted.
  ///
  /// In zh, this message translates to:
  /// **'未开始'**
  String get notStarted;

  /// No description provided for @wantToPlay.
  ///
  /// In zh, this message translates to:
  /// **'想玩'**
  String get wantToPlay;

  /// No description provided for @playing.
  ///
  /// In zh, this message translates to:
  /// **'游玩中'**
  String get playing;

  /// No description provided for @completed.
  ///
  /// In zh, this message translates to:
  /// **'已通关'**
  String get completed;

  /// No description provided for @onHold.
  ///
  /// In zh, this message translates to:
  /// **'搁置'**
  String get onHold;

  /// No description provided for @dropped.
  ///
  /// In zh, this message translates to:
  /// **'放弃'**
  String get dropped;

  /// No description provided for @play.
  ///
  /// In zh, this message translates to:
  /// **'启动游戏'**
  String get play;

  /// No description provided for @running.
  ///
  /// In zh, this message translates to:
  /// **'正在运行'**
  String get running;

  /// No description provided for @unavailable.
  ///
  /// In zh, this message translates to:
  /// **'本机无法启动游戏。启动功能需要 Android 13 或更高版本的 arm64 设备。'**
  String get unavailable;

  /// No description provided for @metadata.
  ///
  /// In zh, this message translates to:
  /// **'关联元数据'**
  String get metadata;

  /// No description provided for @recent.
  ///
  /// In zh, this message translates to:
  /// **'最近游玩'**
  String get recent;

  /// No description provided for @noSessions.
  ///
  /// In zh, this message translates to:
  /// **'暂无游玩记录'**
  String get noSessions;

  /// No description provided for @total.
  ///
  /// In zh, this message translates to:
  /// **'总游玩时长'**
  String get total;

  /// No description provided for @gamesPlayed.
  ///
  /// In zh, this message translates to:
  /// **'玩过的游戏'**
  String get gamesPlayed;

  /// No description provided for @sessions.
  ///
  /// In zh, this message translates to:
  /// **'游玩次数'**
  String get sessions;

  /// No description provided for @top.
  ///
  /// In zh, this message translates to:
  /// **'游玩时长排行'**
  String get top;

  /// No description provided for @day7.
  ///
  /// In zh, this message translates to:
  /// **'近 7 天'**
  String get day7;

  /// No description provided for @day30.
  ///
  /// In zh, this message translates to:
  /// **'近 30 天'**
  String get day30;

  /// No description provided for @activity.
  ///
  /// In zh, this message translates to:
  /// **'每日游玩时长'**
  String get activity;

  /// No description provided for @ready.
  ///
  /// In zh, this message translates to:
  /// **'就绪'**
  String get ready;

  /// No description provided for @missing.
  ///
  /// In zh, this message translates to:
  /// **'缺少组件'**
  String get missing;

  /// No description provided for @component.
  ///
  /// In zh, this message translates to:
  /// **'运行组件'**
  String get component;

  /// No description provided for @install.
  ///
  /// In zh, this message translates to:
  /// **'从文件或 ZIP 安装'**
  String get install;

  /// No description provided for @granted.
  ///
  /// In zh, this message translates to:
  /// **'允许访问'**
  String get granted;

  /// No description provided for @restricted.
  ///
  /// In zh, this message translates to:
  /// **'尚未授权'**
  String get restricted;

  /// No description provided for @systemManaged.
  ///
  /// In zh, this message translates to:
  /// **'由文件选择器管理'**
  String get systemManaged;

  /// No description provided for @showNsfw.
  ///
  /// In zh, this message translates to:
  /// **'显示成人内容封面'**
  String get showNsfw;

  /// No description provided for @about.
  ///
  /// In zh, this message translates to:
  /// **'关于'**
  String get about;

  /// No description provided for @retry.
  ///
  /// In zh, this message translates to:
  /// **'重试'**
  String get retry;

  /// No description provided for @noResults.
  ///
  /// In zh, this message translates to:
  /// **'没有搜索结果'**
  String get noResults;

  /// No description provided for @searchMeta.
  ///
  /// In zh, this message translates to:
  /// **'搜索作品名称'**
  String get searchMeta;

  /// No description provided for @detail.
  ///
  /// In zh, this message translates to:
  /// **'游戏详情'**
  String get detail;

  /// No description provided for @directory.
  ///
  /// In zh, this message translates to:
  /// **'游戏目录'**
  String get directory;

  /// No description provided for @rating.
  ///
  /// In zh, this message translates to:
  /// **'评分'**
  String get rating;

  /// No description provided for @date.
  ///
  /// In zh, this message translates to:
  /// **'发行日期'**
  String get date;

  /// No description provided for @company.
  ///
  /// In zh, this message translates to:
  /// **'开发商'**
  String get company;

  /// No description provided for @missingGame.
  ///
  /// In zh, this message translates to:
  /// **'游戏已移除'**
  String get missingGame;

  /// No description provided for @searchAction.
  ///
  /// In zh, this message translates to:
  /// **'搜索'**
  String get searchAction;

  /// No description provided for @hour.
  ///
  /// In zh, this message translates to:
  /// **'小时'**
  String get hour;

  /// No description provided for @minute.
  ///
  /// In zh, this message translates to:
  /// **'分钟'**
  String get minute;

  /// No description provided for @second.
  ///
  /// In zh, this message translates to:
  /// **'秒'**
  String get second;

  /// No description provided for @runtime.
  ///
  /// In zh, this message translates to:
  /// **'Umeshu 运行环境'**
  String get runtime;

  /// No description provided for @noCover.
  ///
  /// In zh, this message translates to:
  /// **'暂无封面'**
  String get noCover;

  /// No description provided for @adultCover.
  ///
  /// In zh, this message translates to:
  /// **'成人内容封面'**
  String get adultCover;

  /// No description provided for @installed.
  ///
  /// In zh, this message translates to:
  /// **'组件安装完成'**
  String get installed;

  /// No description provided for @loadError.
  ///
  /// In zh, this message translates to:
  /// **'读取失败'**
  String get loadError;

  /// No description provided for @resultsHint.
  ///
  /// In zh, this message translates to:
  /// **'输入名称以搜索元数据。'**
  String get resultsHint;

  /// No description provided for @period.
  ///
  /// In zh, this message translates to:
  /// **'统计周期'**
  String get period;
}

class _StringsDelegate extends LocalizationsDelegate<Strings> {
  const _StringsDelegate();

  @override
  Future<Strings> load(Locale locale) {
    return SynchronousFuture<Strings>(lookupStrings(locale));
  }

  @override
  bool isSupported(Locale locale) =>
      <String>['en', 'zh'].contains(locale.languageCode);

  @override
  bool shouldReload(_StringsDelegate old) => false;
}

Strings lookupStrings(Locale locale) {
  // Lookup logic when only language code is specified.
  switch (locale.languageCode) {
    case 'en':
      return StringsEn();
    case 'zh':
      return StringsZh();
  }

  throw FlutterError(
    'Strings.delegate failed to load unsupported locale "$locale". This is likely '
    'an issue with the localizations generation tool. Please file an issue '
    'on GitHub with a reproducible sample app and the gen-l10n configuration '
    'that was used.',
  );
}
