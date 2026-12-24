import 'dart:ui' show ImageFilter;

import 'package:flutter/widgets.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:forui/forui.dart';

import '../../../components/ui/ui.dart';
import '../../../db/db.dart';
import '../../../l10n/l10n.dart';
import '../../../stores/stores.dart';
import '../../../theme/theme.dart';
import '../../library/library.dart';

class GameOverviewTab extends ConsumerStatefulWidget {
  const GameOverviewTab({required this.game, super.key});

  final Game game;

  @override
  ConsumerState<GameOverviewTab> createState() => _GameOverviewTabState();
}

class _GameOverviewTabState extends ConsumerState<GameOverviewTab> {
  bool _expanded = false;

  String _sourceLabel(String sourceType, Strings t) => switch (sourceType) {
    'vndb' => 'VNDB',
    'bangumi' => 'Bangumi',
    _ => t.localGame,
  };

  void _openViewer(List<GameScreenshot> screenshots, int index) {
    final closeLabel = context.strings.close;
    showImageViewer(
      context: context,
      itemCount: screenshots.length,
      initialIndex: index,
      closeLabel: closeLabel,
      itemBuilder: (context, i) =>
          _ScreenshotViewerImage(screenshot: screenshots[i]),
    );
  }

  @override
  Widget build(BuildContext context) {
    final t = context.strings;
    final colors = context.theme.colors;
    final typo = context.theme.typography;
    final dark = colors.brightness == Brightness.dark;
    final divider = dark ? const Color(0x1affffff) : const Color(0xffe4e4e7);
    final summary = widget.game.summary.trim();
    final isLongSummary = summary.length > 180 || summary.contains('\n');
    final screenshots = GameScreenshot.decodeList(widget.game.screenshots);
    final showAdult = ref.watch(adultCoversProvider).asData?.value ?? false;

    final infoRows = <(String, String)>[
      if (widget.game.company.isNotEmpty) (t.company, widget.game.company),
      if (widget.game.releaseDate.isNotEmpty) (t.date, widget.game.releaseDate),
      (t.source, _sourceLabel(widget.game.sourceType, t)),
      (t.directory, widget.game.gameDirectory),
      if (widget.game.path.isNotEmpty) (t.executable, widget.game.path),
    ];

    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        if (summary.isNotEmpty) ...[
          Text(
            t.summary,
            style: typo.body.sm.copyWith(
              fontSize: 15,
              fontWeight: FontWeight.w600,
              color: colors.foreground,
            ),
          ),
          const SizedBox(height: 10),
          Text(
            summary,
            maxLines: _expanded ? null : 5,
            overflow: _expanded ? TextOverflow.visible : TextOverflow.ellipsis,
            style: typo.body.sm.copyWith(
              fontSize: 14,
              height: 1.65,
              color: colors.foreground.withValues(alpha: 0.9),
            ),
          ),
          if (isLongSummary) ...[
            const SizedBox(height: 8),
            GestureDetector(
              behavior: HitTestBehavior.opaque,
              onTap: () => setState(() => _expanded = !_expanded),
              child: Padding(
                padding: const EdgeInsets.symmetric(vertical: 4),
                child: Text(
                  _expanded ? t.collapse : t.expand,
                  style: typo.body.sm.copyWith(
                    fontSize: 13.5,
                    fontWeight: FontWeight.w500,
                    color: colors.mutedForeground,
                  ),
                ),
              ),
            ),
          ],
          const SizedBox(height: 20),
        ],
        if (screenshots.isNotEmpty) ...[
          Text(
            t.screenshots,
            style: typo.body.sm.copyWith(
              fontSize: 15,
              fontWeight: FontWeight.w600,
              color: colors.foreground,
            ),
          ),
          const SizedBox(height: 10),
          SizedBox(
            height: 140,
            child: ListView.separated(
              scrollDirection: Axis.horizontal,
              clipBehavior: Clip.none,
              itemCount: screenshots.length,
              separatorBuilder: (_, _) => const SizedBox(width: 10),
              itemBuilder: (context, index) => _ScreenshotThumb(
                screenshot: screenshots[index],
                blur: screenshots[index].nsfw && !showAdult,
                onTap: () => _openViewer(screenshots, index),
              ),
            ),
          ),
          const SizedBox(height: 20),
        ],
        Text(
          t.gameInfo,
          style: typo.body.sm.copyWith(
            fontSize: 15,
            fontWeight: FontWeight.w600,
            color: colors.foreground,
          ),
        ),
        const SizedBox(height: 10),
        SheetPanel(
          child: Column(
            mainAxisSize: MainAxisSize.min,
            children: [
              for (final (index, row) in infoRows.indexed) ...[
                if (index > 0) Container(height: 0.75, color: divider),
                Padding(
                  padding: const EdgeInsets.symmetric(
                    horizontal: 14,
                    vertical: 12,
                  ),
                  child: Row(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      SizedBox(
                        width: 84,
                        child: Text(
                          row.$1,
                          style: typo.body.xs.copyWith(
                            fontSize: 13,
                            color: colors.mutedForeground,
                          ),
                        ),
                      ),
                      const SizedBox(width: 12),
                      Expanded(
                        child: Text(
                          row.$2,
                          style: typo.body.sm.copyWith(
                            fontSize: 13.5,
                            height: 1.4,
                            color: colors.foreground,
                          ),
                        ),
                      ),
                    ],
                  ),
                ),
              ],
            ],
          ),
        ),
      ],
    );
  }
}

class _ScreenshotThumb extends ConsumerWidget {
  const _ScreenshotThumb({
    required this.screenshot,
    required this.blur,
    required this.onTap,
  });

  final GameScreenshot screenshot;
  final bool blur;
  final VoidCallback onTap;

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final colors = context.theme.colors;
    final dark = colors.brightness == Brightness.dark;
    final border = dark ? const Color(0x24ffffff) : const Color(0xffe4e4e7);
    final bytes = ref
        .watch(remoteImageProvider(screenshot.displayThumbnailUrl))
        .asData
        ?.value;

    final placeholder = DecoratedBox(
      decoration: BoxDecoration(color: colors.muted),
      child: Center(
        child: Icon(
          FLucideIcons.image,
          size: 22,
          color: colors.mutedForeground.withValues(alpha: 0.6),
        ),
      ),
    );

    Widget content = placeholder;
    if (bytes != null) {
      content = Image.memory(
        bytes,
        fit: BoxFit.cover,
        gaplessPlayback: true,
        frameBuilder: (context, child, frame, synchronous) {
          if (synchronous) return child;
          return AnimatedSwitcher(
            duration: motionDuration(context, feedbackDuration),
            child: frame == null ? placeholder : child,
          );
        },
        errorBuilder: (_, _, _) => placeholder,
      );
    }

    if (blur) {
      content = ImageFiltered(
        imageFilter: ImageFilter.blur(sigmaX: 20, sigmaY: 20),
        child: content,
      );
    }

    return Semantics(
      button: true,
      image: true,
      child: GestureDetector(
        behavior: HitTestBehavior.opaque,
        onTap: onTap,
        child: SizedBox(
          width: 232,
          height: 140,
          child: DecoratedBox(
            decoration: BoxDecoration(
              borderRadius: BorderRadius.circular(10),
              border: Border.all(color: border, width: 0.75),
            ),
            child: Padding(
              padding: const EdgeInsets.all(0.75),
              child: ClipRRect(
                borderRadius: BorderRadius.circular(9.25),
                child: content,
              ),
            ),
          ),
        ),
      ),
    );
  }
}

class _ScreenshotViewerImage extends ConsumerWidget {
  const _ScreenshotViewerImage({required this.screenshot});

  final GameScreenshot screenshot;

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final full = ref.watch(remoteImageProvider(screenshot.url));
    final thumbBytes = screenshot.thumbnailUrl != null
        ? ref.watch(remoteImageProvider(screenshot.thumbnailUrl!)).asData?.value
        : null;
    final bytes = full.asData?.value ?? thumbBytes;

    if (bytes != null) {
      return Image.memory(
        bytes,
        fit: BoxFit.contain,
        gaplessPlayback: true,
        errorBuilder: (_, _, _) => const Icon(
          FLucideIcons.imageOff,
          size: 32,
          color: Color(0x99ffffff),
        ),
      );
    }
    if (full.hasError) {
      return const Icon(
        FLucideIcons.imageOff,
        size: 32,
        color: Color(0x99ffffff),
      );
    }
    return const LoadingIndicator();
  }
}
