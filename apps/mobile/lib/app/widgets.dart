import 'dart:async';
import 'dart:io';
import 'dart:typed_data';
import 'dart:ui' show ImageFilter;

import 'package:flutter/widgets.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:forui/forui.dart';

import '../data/db/database.dart';
import '../data/repositories/games.dart';
import '../l10n/generated/strings.dart';
import '../metadata/clients.dart';
import 'providers.dart';
import 'theme.dart';

export 'package:flutter/widgets.dart';
export 'package:forui/forui.dart';

export '../l10n/generated/strings.dart';

extension LocalizedContext on BuildContext {
  Strings get strings => Strings.of(this);
}

String statusName(String status, Strings text) => switch (status) {
  'not_started' => text.notStarted,
  'want_to_play' => text.wantToPlay,
  'playing' => text.playing,
  'completed' => text.completed,
  'on_hold' => text.onHold,
  'dropped' => text.dropped,
  _ => status,
};

String elapsed(int seconds, Strings text) {
  if (seconds < 60) {
    return '$seconds ${text.second}';
  }
  final minutes = seconds ~/ 60;
  if (minutes < 60) {
    return '$minutes ${text.minute}';
  }
  return '${minutes ~/ 60} ${text.hour} ${minutes % 60} ${text.minute}';
}

void notify(BuildContext context, Object message) {
  showFToast(
    context: context,
    title: Text(message.toString()),
    duration: const Duration(seconds: 3),
  );
}

class AsyncBody<T> extends StatelessWidget {
  const AsyncBody(this.value, this.builder, {super.key});
  final AsyncValue<T> value;
  final Widget Function(T) builder;

  @override
  Widget build(BuildContext context) {
    final colors = context.theme.colors;
    final typo = context.theme.typography;
    return value.when(
      data: builder,
      loading: () => const Center(child: LoadingIndicator()),
      error: (e, _) => Center(
        child: Padding(
          padding: const EdgeInsets.all(24),
          child: Text(
            '${context.strings.loadError}\n$e',
            textAlign: TextAlign.center,
            style: typo.body.sm.copyWith(color: colors.mutedForeground),
          ),
        ),
      ),
    );
  }
}

class LoadingIndicator extends StatefulWidget {
  const LoadingIndicator({super.key});

  @override
  State<LoadingIndicator> createState() => _LoadingIndicatorState();
}

class _LoadingIndicatorState extends State<LoadingIndicator> {
  bool visible = false;
  late final Timer timer;

  @override
  void initState() {
    super.initState();
    timer = Timer(
      const Duration(milliseconds: 300),
      () => setState(() => visible = true),
    );
  }

  @override
  void dispose() {
    timer.cancel();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) => AnimatedOpacity(
    opacity: visible ? 1 : 0,
    duration: motionDuration(context, feedbackDuration),
    child: visible
        ? const FCircularProgress()
        : const SizedBox.square(dimension: 20),
  );
}

final _remoteCover = FutureProvider.autoDispose.family<Uint8List, String>((
  ref,
  url,
) async {
  final response = await ref.watch(httpProvider).get(Uri.parse(url));
  checkResponse(response);
  return response.bodyBytes;
});

class Cover extends ConsumerWidget {
  const Cover(this.game, {super.key});
  final Game game;

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final colors = context.theme.colors;
    final hide =
        game.isNsfw && !(ref.watch(adultCoversProvider).asData?.value ?? false);
    final placeholder = DecoratedBox(
      decoration: BoxDecoration(
        gradient: LinearGradient(
          begin: Alignment.topLeft,
          end: Alignment.bottomRight,
          colors: [
            Color.alphaBlend(
              colors.primary.withValues(alpha: .16),
              colors.card,
            ),
            colors.muted,
          ],
        ),
      ),
      child: Center(
        child: Icon(FLucideIcons.gamepad2, color: colors.primary, size: 32),
      ),
    );
    Widget fadeIn(
      BuildContext context,
      Widget child,
      int? frame,
      bool synchronous,
    ) {
      if (synchronous) return child;
      return AnimatedSwitcher(
        duration: motionDuration(context, feedbackDuration),
        layoutBuilder: (current, previous) =>
            Stack(fit: StackFit.expand, children: [...previous, ?current]),
        child: frame == null ? placeholder : child,
      );
    }

    Widget picture = placeholder;
    final url = game.coverUrl;
    if (url.startsWith('https://') || url.startsWith('http://')) {
      final bytes = ref.watch(_remoteCover(url)).asData?.value;
      if (bytes != null) {
        picture = Image.memory(
          bytes,
          fit: BoxFit.cover,
          frameBuilder: fadeIn,
          errorBuilder: (_, _, _) => placeholder,
        );
      }
    } else if (url.isNotEmpty) {
      picture = Image.file(
        File(url),
        fit: BoxFit.cover,
        frameBuilder: fadeIn,
        errorBuilder: (_, _, _) => placeholder,
      );
    }
    return Semantics(
      label: hide ? context.strings.adultCover : game.name,
      image: true,
      child: ClipRRect(
        borderRadius: context.theme.style.borderRadius.sm,
        child: hide
            ? ImageFiltered(
                imageFilter: ImageFilter.blur(sigmaX: 24, sigmaY: 24),
                child: picture,
              )
            : picture,
      ),
    );
  }
}

/// Shared bottom-sheet container with Forui surface styling and a drag handle.
class SheetContainer extends StatelessWidget {
  const SheetContainer({
    required this.child,
    this.padding = const EdgeInsets.fromLTRB(16, 10, 16, 16),
    super.key,
  });

  final Widget child;
  final EdgeInsetsGeometry padding;

  @override
  Widget build(BuildContext context) {
    final colors = context.theme.colors;
    return DecoratedBox(
      decoration: BoxDecoration(
        color: colors.card,
        borderRadius: BorderRadius.vertical(
          top: context.theme.style.borderRadius.lg.topLeft,
        ),
        border: Border(top: BorderSide(color: colors.border)),
      ),
      child: SafeArea(
        top: false,
        child: Padding(
          padding: padding,
          child: Column(
            mainAxisSize: MainAxisSize.min,
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              Center(
                child: Container(
                  width: 36,
                  height: 4,
                  margin: const EdgeInsets.only(bottom: 14),
                  decoration: BoxDecoration(
                    color: colors.border,
                    borderRadius: BorderRadius.circular(999),
                  ),
                ),
              ),
              Flexible(child: child),
            ],
          ),
        ),
      ),
    );
  }
}

/// Standard confirmation dialog built on [showFDialog] and [FDialog].
Future<bool> showConfirmDialog({
  required BuildContext context,
  required String title,
  required String body,
  required String cancelLabel,
  required String confirmLabel,
  bool destructive = false,
}) async {
  final result = await showFDialog<bool>(
    context: context,
    builder: (dialogContext, style, animation) => FDialog(
      animation: animation,
      builder: (context, style) => Padding(
        padding: const EdgeInsets.all(20),
        child: Column(
          mainAxisSize: MainAxisSize.min,
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            Text(title, style: style.titleTextStyle),
            const SizedBox(height: 8),
            Text(body, style: style.bodyTextStyle),
            const SizedBox(height: 20),
            Row(
              mainAxisAlignment: MainAxisAlignment.end,
              children: [
                FButton(
                  variant: .outline,
                  size: .sm,
                  mainAxisSize: .min,
                  onPress: () => Navigator.pop(dialogContext, false),
                  child: Text(cancelLabel),
                ),
                const SizedBox(width: 8),
                FButton(
                  variant: destructive ? .destructive : .primary,
                  size: .sm,
                  mainAxisSize: .min,
                  onPress: () => Navigator.pop(dialogContext, true),
                  child: Text(confirmLabel),
                ),
              ],
            ),
          ],
        ),
      ),
    ),
  );
  return result ?? false;
}

Future<void> chooseStatus(
  BuildContext context,
  WidgetRef ref,
  Game game,
) async {
  final status = await showFSheet<String>(
    context: context,
    side: FLayout.btt,
    mainAxisMaxRatio: 0.75,
    builder: (sheet) {
      final colors = sheet.theme.colors;
      final typo = sheet.theme.typography;
      return SheetContainer(
        child: SingleChildScrollView(
          child: Column(
            mainAxisSize: MainAxisSize.min,
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              Padding(
                padding: const EdgeInsets.fromLTRB(4, 0, 4, 12),
                child: Text(
                  sheet.strings.status,
                  style: typo.display.md.copyWith(
                    fontWeight: FontWeight.w600,
                    color: colors.foreground,
                  ),
                ),
              ),
              FTileGroup(
                children: [
                  for (final s in statuses)
                    FTile(
                      title: Text(statusName(s, sheet.strings)),
                      selected: s == game.status,
                      suffix: s == game.status
                          ? Icon(FLucideIcons.check, color: colors.primary)
                          : null,
                      onPress: () => Navigator.pop(sheet, s),
                    ),
                ],
              ),
            ],
          ),
        ),
      );
    },
  );
  if (status != null && context.mounted) {
    await ref.read(gamesProvider).setStatus(game.id, status);
  }
}
