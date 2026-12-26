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

  /// No description provided for @appearance.
  ///
  /// In zh, this message translates to:
  /// **'外观'**
  String get appearance;

  /// No description provided for @theme.
  ///
  /// In zh, this message translates to:
  /// **'主题'**
  String get theme;

  /// No description provided for @selectTheme.
  ///
  /// In zh, this message translates to:
  /// **'选择主题'**
  String get selectTheme;

  /// No description provided for @language.
  ///
  /// In zh, this message translates to:
  /// **'语言'**
  String get language;

  /// No description provided for @selectLanguage.
  ///
  /// In zh, this message translates to:
  /// **'选择语言'**
  String get selectLanguage;

  /// No description provided for @chinese.
  ///
  /// In zh, this message translates to:
  /// **'简体中文'**
  String get chinese;

  /// No description provided for @english.
  ///
  /// In zh, this message translates to:
  /// **'English'**
  String get english;

  /// No description provided for @systemMode.
  ///
  /// In zh, this message translates to:
  /// **'跟随系统'**
  String get systemMode;

  /// No description provided for @lightMode.
  ///
  /// In zh, this message translates to:
  /// **'浅色'**
  String get lightMode;

  /// No description provided for @darkMode.
  ///
  /// In zh, this message translates to:
  /// **'深色'**
  String get darkMode;

  /// No description provided for @localGame.
  ///
  /// In zh, this message translates to:
  /// **'本地游戏'**
  String get localGame;

  /// No description provided for @clearFilters.
  ///
  /// In zh, this message translates to:
  /// **'清除筛选'**
  String get clearFilters;

  /// No description provided for @search.
  ///
  /// In zh, this message translates to:
  /// **'搜索游戏'**
  String get search;

  /// No description provided for @sortBy.
  ///
  /// In zh, this message translates to:
  /// **'排序依据'**
  String get sortBy;

  /// No description provided for @sortOrder.
  ///
  /// In zh, this message translates to:
  /// **'排列方向'**
  String get sortOrder;

  /// No description provided for @sortAddedAt.
  ///
  /// In zh, this message translates to:
  /// **'添加顺序'**
  String get sortAddedAt;

  /// No description provided for @sortRecentlyPlayed.
  ///
  /// In zh, this message translates to:
  /// **'最近游玩'**
  String get sortRecentlyPlayed;

  /// No description provided for @sortName.
  ///
  /// In zh, this message translates to:
  /// **'游戏名称'**
  String get sortName;

  /// No description provided for @sortCompany.
  ///
  /// In zh, this message translates to:
  /// **'开发商'**
  String get sortCompany;

  /// No description provided for @sortAscending.
  ///
  /// In zh, this message translates to:
  /// **'升序'**
  String get sortAscending;

  /// No description provided for @sortDescending.
  ///
  /// In zh, this message translates to:
  /// **'降序'**
  String get sortDescending;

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

  /// No description provided for @tabOverview.
  ///
  /// In zh, this message translates to:
  /// **'概览'**
  String get tabOverview;

  /// No description provided for @tabLaunchConfig.
  ///
  /// In zh, this message translates to:
  /// **'启动配置'**
  String get tabLaunchConfig;

  /// No description provided for @tabPlayData.
  ///
  /// In zh, this message translates to:
  /// **'游玩数据'**
  String get tabPlayData;

  /// No description provided for @summary.
  ///
  /// In zh, this message translates to:
  /// **'简介'**
  String get summary;

  /// No description provided for @screenshots.
  ///
  /// In zh, this message translates to:
  /// **'截图'**
  String get screenshots;

  /// No description provided for @close.
  ///
  /// In zh, this message translates to:
  /// **'关闭'**
  String get close;

  /// No description provided for @zoomIn.
  ///
  /// In zh, this message translates to:
  /// **'放大'**
  String get zoomIn;

  /// No description provided for @zoomOut.
  ///
  /// In zh, this message translates to:
  /// **'缩小'**
  String get zoomOut;

  /// No description provided for @resetZoom.
  ///
  /// In zh, this message translates to:
  /// **'还原'**
  String get resetZoom;

  /// No description provided for @saveToGallery.
  ///
  /// In zh, this message translates to:
  /// **'保存到相册'**
  String get saveToGallery;

  /// No description provided for @savedToGallery.
  ///
  /// In zh, this message translates to:
  /// **'已保存到相册'**
  String get savedToGallery;

  /// No description provided for @expand.
  ///
  /// In zh, this message translates to:
  /// **'展开'**
  String get expand;

  /// No description provided for @collapse.
  ///
  /// In zh, this message translates to:
  /// **'收起'**
  String get collapse;

  /// No description provided for @gameInfo.
  ///
  /// In zh, this message translates to:
  /// **'游戏信息'**
  String get gameInfo;

  /// No description provided for @executable.
  ///
  /// In zh, this message translates to:
  /// **'可执行文件'**
  String get executable;

  /// No description provided for @source.
  ///
  /// In zh, this message translates to:
  /// **'数据来源'**
  String get source;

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
  /// **'运行环境'**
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

  /// No description provided for @runtimeBundledHint.
  ///
  /// In zh, this message translates to:
  /// **'运行组件已内置于应用包，首次启动自动准备就绪。'**
  String get runtimeBundledHint;

  /// No description provided for @runtimeMissingHint.
  ///
  /// In zh, this message translates to:
  /// **'检测到部分运行组件缺失，可在下方手动补充安装。'**
  String get runtimeMissingHint;

  /// No description provided for @bundledComponents.
  ///
  /// In zh, this message translates to:
  /// **'内置组件状态'**
  String get bundledComponents;

  /// No description provided for @installComponentHint.
  ///
  /// In zh, this message translates to:
  /// **'点击组件右侧按钮，可从本地文件或 ZIP 覆盖安装单个组件。'**
  String get installComponentHint;

  /// No description provided for @replaceComponent.
  ///
  /// In zh, this message translates to:
  /// **'安装或覆盖组件'**
  String get replaceComponent;

  /// No description provided for @runtimeUnavailableShort.
  ///
  /// In zh, this message translates to:
  /// **'不可用'**
  String get runtimeUnavailableShort;

  /// No description provided for @overrideComponent.
  ///
  /// In zh, this message translates to:
  /// **'高级：覆盖单个组件'**
  String get overrideComponent;

  /// No description provided for @overrideComponentHint.
  ///
  /// In zh, this message translates to:
  /// **'仅在需要替换自定义 Turnip 驱动、MIDI 音色库或测试组件时使用。'**
  String get overrideComponentHint;

  /// No description provided for @launchSettings.
  ///
  /// In zh, this message translates to:
  /// **'启动与触控'**
  String get launchSettings;

  /// No description provided for @inputAndOverlay.
  ///
  /// In zh, this message translates to:
  /// **'触控与悬浮控制栏'**
  String get inputAndOverlay;

  /// No description provided for @showOverlay.
  ///
  /// In zh, this message translates to:
  /// **'游戏内悬浮控制栏'**
  String get showOverlay;

  /// No description provided for @showOverlayHint.
  ///
  /// In zh, this message translates to:
  /// **'在游戏画面顶部显示触控切换、快进、软键盘、缩放、FPS 与退出按钮。'**
  String get showOverlayHint;

  /// No description provided for @touchMode.
  ///
  /// In zh, this message translates to:
  /// **'触控模式'**
  String get touchMode;

  /// No description provided for @touchDirect.
  ///
  /// In zh, this message translates to:
  /// **'直接点击（触屏直达）'**
  String get touchDirect;

  /// No description provided for @touchTrackpad.
  ///
  /// In zh, this message translates to:
  /// **'触控板（相对光标）'**
  String get touchTrackpad;

  /// No description provided for @touchGesturesHint.
  ///
  /// In zh, this message translates to:
  /// **'通用手势：双指轻点 = 右键，双指上下滑动 = 鼠标滚轮。'**
  String get touchGesturesHint;

  /// No description provided for @fastForwardMode.
  ///
  /// In zh, this message translates to:
  /// **'快进键（Ctrl）模式'**
  String get fastForwardMode;

  /// No description provided for @ffHold.
  ///
  /// In zh, this message translates to:
  /// **'按住快进'**
  String get ffHold;

  /// No description provided for @ffToggle.
  ///
  /// In zh, this message translates to:
  /// **'点击开关'**
  String get ffToggle;

  /// No description provided for @displayAndCompat.
  ///
  /// In zh, this message translates to:
  /// **'画面与兼容'**
  String get displayAndCompat;

  /// No description provided for @scalingMode.
  ///
  /// In zh, this message translates to:
  /// **'画面缩放'**
  String get scalingMode;

  /// No description provided for @scaleFit.
  ///
  /// In zh, this message translates to:
  /// **'等比适应'**
  String get scaleFit;

  /// No description provided for @scaleInteger.
  ///
  /// In zh, this message translates to:
  /// **'整数倍像素'**
  String get scaleInteger;

  /// No description provided for @scaleStretch.
  ///
  /// In zh, this message translates to:
  /// **'拉伸铺满'**
  String get scaleStretch;

  /// No description provided for @scaleFill.
  ///
  /// In zh, this message translates to:
  /// **'裁切铺满'**
  String get scaleFill;

  /// No description provided for @frameRateCap.
  ///
  /// In zh, this message translates to:
  /// **'帧率上限'**
  String get frameRateCap;

  /// No description provided for @auto.
  ///
  /// In zh, this message translates to:
  /// **'自动'**
  String get auto;

  /// No description provided for @fpsUnlimited.
  ///
  /// In zh, this message translates to:
  /// **'不限帧'**
  String get fpsUnlimited;

  /// No description provided for @graphicsPath.
  ///
  /// In zh, this message translates to:
  /// **'图形后端'**
  String get graphicsPath;

  /// No description provided for @textLocale.
  ///
  /// In zh, this message translates to:
  /// **'文本编码'**
  String get textLocale;

  /// No description provided for @localeJa.
  ///
  /// In zh, this message translates to:
  /// **'日文 (Shift-JIS)'**
  String get localeJa;

  /// No description provided for @localeZhCn.
  ///
  /// In zh, this message translates to:
  /// **'简体中文 (GBK)'**
  String get localeZhCn;

  /// No description provided for @localeZhTw.
  ///
  /// In zh, this message translates to:
  /// **'繁体中文 (Big5)'**
  String get localeZhTw;

  /// No description provided for @localeUtf8.
  ///
  /// In zh, this message translates to:
  /// **'UTF-8'**
  String get localeUtf8;

  /// No description provided for @prefixMaintenance.
  ///
  /// In zh, this message translates to:
  /// **'运行环境维护'**
  String get prefixMaintenance;

  /// No description provided for @resetPrefix.
  ///
  /// In zh, this message translates to:
  /// **'重置 Wine 容器'**
  String get resetPrefix;

  /// No description provided for @resetPrefixConfirm.
  ///
  /// In zh, this message translates to:
  /// **'将清空此游戏的 Wine 容器并重新初始化（不会删除游戏目录本身，但保存在 C 盘用户目录中的存档会被清除）。'**
  String get resetPrefixConfirm;

  /// No description provided for @resetPrefixDone.
  ///
  /// In zh, this message translates to:
  /// **'Wine 容器已重置'**
  String get resetPrefixDone;

  /// No description provided for @restoreDefaults.
  ///
  /// In zh, this message translates to:
  /// **'恢复默认'**
  String get restoreDefaults;

  /// No description provided for @save.
  ///
  /// In zh, this message translates to:
  /// **'保存'**
  String get save;

  /// No description provided for @saved.
  ///
  /// In zh, this message translates to:
  /// **'设置已保存'**
  String get saved;

  /// No description provided for @fexTso.
  ///
  /// In zh, this message translates to:
  /// **'FEX 内存序 (TSO)'**
  String get fexTso;

  /// No description provided for @fexTsoOn.
  ///
  /// In zh, this message translates to:
  /// **'开启（推荐，防止多线程卡死）'**
  String get fexTsoOn;

  /// No description provided for @fexTsoOff.
  ///
  /// In zh, this message translates to:
  /// **'关闭（弱内存序）'**
  String get fexTsoOff;

  /// No description provided for @upscaler.
  ///
  /// In zh, this message translates to:
  /// **'超分辨率'**
  String get upscaler;

  /// No description provided for @upscalerOff.
  ///
  /// In zh, this message translates to:
  /// **'关闭'**
  String get upscalerOff;

  /// No description provided for @upscalerFsr1.
  ///
  /// In zh, this message translates to:
  /// **'FSR 1.0 (2x)'**
  String get upscalerFsr1;

  /// No description provided for @upscalerAnime4kFast.
  ///
  /// In zh, this message translates to:
  /// **'Anime4K Fast (2x)'**
  String get upscalerAnime4kFast;

  /// No description provided for @windowMode.
  ///
  /// In zh, this message translates to:
  /// **'窗口模式'**
  String get windowMode;

  /// No description provided for @windowFullscreen.
  ///
  /// In zh, this message translates to:
  /// **'全屏'**
  String get windowFullscreen;

  /// No description provided for @windowWindowed.
  ///
  /// In zh, this message translates to:
  /// **'窗口化'**
  String get windowWindowed;

  /// No description provided for @orientation.
  ///
  /// In zh, this message translates to:
  /// **'屏幕方向'**
  String get orientation;

  /// No description provided for @orientationLandscape.
  ///
  /// In zh, this message translates to:
  /// **'横屏'**
  String get orientationLandscape;

  /// No description provided for @orientationPortrait.
  ///
  /// In zh, this message translates to:
  /// **'竖屏'**
  String get orientationPortrait;

  /// No description provided for @virtualDesktop.
  ///
  /// In zh, this message translates to:
  /// **'虚拟桌面分辨率'**
  String get virtualDesktop;

  /// No description provided for @gameResolution.
  ///
  /// In zh, this message translates to:
  /// **'游戏渲染分辨率'**
  String get gameResolution;

  /// No description provided for @resolutionHint.
  ///
  /// In zh, this message translates to:
  /// **'留空为自动，如 1920x1080'**
  String get resolutionHint;

  /// No description provided for @runtimeAndFonts.
  ///
  /// In zh, this message translates to:
  /// **'运行与字体'**
  String get runtimeAndFonts;

  /// No description provided for @audioDriver.
  ///
  /// In zh, this message translates to:
  /// **'音频驱动'**
  String get audioDriver;

  /// No description provided for @audioAaudio.
  ///
  /// In zh, this message translates to:
  /// **'AAudio'**
  String get audioAaudio;

  /// No description provided for @audioDisabled.
  ///
  /// In zh, this message translates to:
  /// **'禁用音频'**
  String get audioDisabled;

  /// No description provided for @fontSmoothing.
  ///
  /// In zh, this message translates to:
  /// **'字体平滑'**
  String get fontSmoothing;

  /// No description provided for @fontSmoothingGame.
  ///
  /// In zh, this message translates to:
  /// **'跟随游戏默认'**
  String get fontSmoothingGame;

  /// No description provided for @fontSmoothingOn.
  ///
  /// In zh, this message translates to:
  /// **'强制开启'**
  String get fontSmoothingOn;

  /// No description provided for @fontSmoothingOff.
  ///
  /// In zh, this message translates to:
  /// **'强制关闭'**
  String get fontSmoothingOff;

  /// No description provided for @executableOverride.
  ///
  /// In zh, this message translates to:
  /// **'启动程序覆盖'**
  String get executableOverride;

  /// No description provided for @executableHint.
  ///
  /// In zh, this message translates to:
  /// **'留空使用自动识别的主程序，如 bin/game.exe'**
  String get executableHint;

  /// No description provided for @customValue.
  ///
  /// In zh, this message translates to:
  /// **'自定义…'**
  String get customValue;

  /// No description provided for @workingDir.
  ///
  /// In zh, this message translates to:
  /// **'工作目录'**
  String get workingDir;

  /// No description provided for @workingDirHint.
  ///
  /// In zh, this message translates to:
  /// **'相对游戏目录，留空为根目录 (.)'**
  String get workingDirHint;

  /// No description provided for @prefixId.
  ///
  /// In zh, this message translates to:
  /// **'自定义 Wine 容器 ID'**
  String get prefixId;

  /// No description provided for @prefixIdHint.
  ///
  /// In zh, this message translates to:
  /// **'留空使用当前游戏独立容器'**
  String get prefixIdHint;

  /// No description provided for @extraArgs.
  ///
  /// In zh, this message translates to:
  /// **'附加启动参数'**
  String get extraArgs;

  /// No description provided for @extraArgsHint.
  ///
  /// In zh, this message translates to:
  /// **'每行一个参数'**
  String get extraArgsHint;

  /// No description provided for @discImages.
  ///
  /// In zh, this message translates to:
  /// **'镜像文件列表'**
  String get discImages;

  /// No description provided for @discImagesHint.
  ///
  /// In zh, this message translates to:
  /// **'每行一个镜像路径'**
  String get discImagesHint;

  /// No description provided for @dllOverrides.
  ///
  /// In zh, this message translates to:
  /// **'DLL 覆盖 (WINEDLLOVERRIDES)'**
  String get dllOverrides;

  /// No description provided for @dllOverridesHint.
  ///
  /// In zh, this message translates to:
  /// **'每行一项，格式：dll名称=n,b'**
  String get dllOverridesHint;

  /// No description provided for @fontMap.
  ///
  /// In zh, this message translates to:
  /// **'字体替换映射'**
  String get fontMap;

  /// No description provided for @fontMapHint.
  ///
  /// In zh, this message translates to:
  /// **'每行一项，如 MS Gothic=Noto Sans CJK JP'**
  String get fontMapHint;

  /// No description provided for @driverAndCompat.
  ///
  /// In zh, this message translates to:
  /// **'驱动与翻译器'**
  String get driverAndCompat;

  /// No description provided for @turnipDriver.
  ///
  /// In zh, this message translates to:
  /// **'Mesa Turnip 驱动'**
  String get turnipDriver;

  /// No description provided for @triStateOn.
  ///
  /// In zh, this message translates to:
  /// **'开启'**
  String get triStateOn;

  /// No description provided for @triStateOff.
  ///
  /// In zh, this message translates to:
  /// **'关闭'**
  String get triStateOff;

  /// No description provided for @turnipDebug.
  ///
  /// In zh, this message translates to:
  /// **'Turnip 调试开关 (TU_DEBUG)'**
  String get turnipDebug;

  /// No description provided for @turnipDebugHint.
  ///
  /// In zh, this message translates to:
  /// **'留空默认 sysmem,noubwc'**
  String get turnipDebugHint;

  /// No description provided for @fexX87ReducedPrecision.
  ///
  /// In zh, this message translates to:
  /// **'FEX x87 低精度模式'**
  String get fexX87ReducedPrecision;

  /// No description provided for @advancedSettings.
  ///
  /// In zh, this message translates to:
  /// **'高级设置'**
  String get advancedSettings;

  /// No description provided for @graphicsAndDriver.
  ///
  /// In zh, this message translates to:
  /// **'图形与驱动'**
  String get graphicsAndDriver;

  /// No description provided for @windowsVersion.
  ///
  /// In zh, this message translates to:
  /// **'Windows 版本'**
  String get windowsVersion;

  /// No description provided for @pcRemoteLibrary.
  ///
  /// In zh, this message translates to:
  /// **'PC 远程游戏库'**
  String get pcRemoteLibrary;

  /// No description provided for @pcRemoteUsbPreset.
  ///
  /// In zh, this message translates to:
  /// **'Type-C 直连'**
  String get pcRemoteUsbPreset;

  /// No description provided for @pcRemoteLanPreset.
  ///
  /// In zh, this message translates to:
  /// **'局域网'**
  String get pcRemoteLanPreset;

  /// No description provided for @pcRemoteServerHint.
  ///
  /// In zh, this message translates to:
  /// **'如 http://127.0.0.1:17321 或 http://192.168.x.x:17321'**
  String get pcRemoteServerHint;

  /// No description provided for @pcRemoteConnect.
  ///
  /// In zh, this message translates to:
  /// **'连接'**
  String get pcRemoteConnect;

  /// No description provided for @pcRemoteImport.
  ///
  /// In zh, this message translates to:
  /// **'导入库'**
  String get pcRemoteImport;

  /// No description provided for @pcRemoteOpenDetail.
  ///
  /// In zh, this message translates to:
  /// **'打开详情'**
  String get pcRemoteOpenDetail;

  /// No description provided for @pcRemoteImported.
  ///
  /// In zh, this message translates to:
  /// **'已添加到游戏库：{name}'**
  String pcRemoteImported(String name);

  /// No description provided for @pcRemoteImporting.
  ///
  /// In zh, this message translates to:
  /// **'导入中…'**
  String get pcRemoteImporting;

  /// No description provided for @pcRemoteClearCache.
  ///
  /// In zh, this message translates to:
  /// **'清理缓存'**
  String get pcRemoteClearCache;

  /// No description provided for @pcRemoteCacheCleared.
  ///
  /// In zh, this message translates to:
  /// **'远程缓存已清理'**
  String get pcRemoteCacheCleared;

  /// No description provided for @pcRemoteCacheUsage.
  ///
  /// In zh, this message translates to:
  /// **'本地缓存 {physical}（对应 {virtual}）'**
  String pcRemoteCacheUsage(String physical, String virtual);

  /// No description provided for @pcRemoteEmptyHint.
  ///
  /// In zh, this message translates to:
  /// **'在电脑终端运行以下命令后点击连接：\npython tools/pc_game_bridge.py --root \"游戏目录\" --adb-reverse'**
  String get pcRemoteEmptyHint;

  /// No description provided for @resolutionAndPaths.
  ///
  /// In zh, this message translates to:
  /// **'分辨率与路径'**
  String get resolutionAndPaths;

  /// No description provided for @done.
  ///
  /// In zh, this message translates to:
  /// **'完成'**
  String get done;

  /// No description provided for @advancedOverrides.
  ///
  /// In zh, this message translates to:
  /// **'覆盖与调试'**
  String get advancedOverrides;

  /// No description provided for @advancedOverridesCount.
  ///
  /// In zh, this message translates to:
  /// **'已设置 {count} 项'**
  String advancedOverridesCount(int count);

  /// No description provided for @dxvkConfOverrides.
  ///
  /// In zh, this message translates to:
  /// **'DXVK 配置覆盖'**
  String get dxvkConfOverrides;

  /// No description provided for @dxvkConfHint.
  ///
  /// In zh, this message translates to:
  /// **'每行一项，如 dxvk.enableAsync=True'**
  String get dxvkConfHint;

  /// No description provided for @wineDebug.
  ///
  /// In zh, this message translates to:
  /// **'WINEDEBUG 过滤'**
  String get wineDebug;

  /// No description provided for @wineDebugHint.
  ///
  /// In zh, this message translates to:
  /// **'留空默认 -all,err+all'**
  String get wineDebugHint;

  /// No description provided for @envOverrides.
  ///
  /// In zh, this message translates to:
  /// **'自定义环境变量'**
  String get envOverrides;

  /// No description provided for @envOverridesHint.
  ///
  /// In zh, this message translates to:
  /// **'每行一项，格式：KEY=VALUE'**
  String get envOverridesHint;

  /// No description provided for @redetectGame.
  ///
  /// In zh, this message translates to:
  /// **'重新识别游戏'**
  String get redetectGame;

  /// No description provided for @redetectGameHint.
  ///
  /// In zh, this message translates to:
  /// **'重新扫描游戏目录以刷新架构与推荐图形后端'**
  String get redetectGameHint;

  /// No description provided for @redetectGameDone.
  ///
  /// In zh, this message translates to:
  /// **'已重新识别游戏信息（{arch} / {graphics}）'**
  String redetectGameDone(String arch, String graphics);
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
