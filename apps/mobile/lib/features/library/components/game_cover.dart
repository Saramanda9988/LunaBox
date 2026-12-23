import 'dart:io';
import 'dart:typed_data';
import 'dart:ui' show ImageFilter;

import 'package:flutter/widgets.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:forui/forui.dart';

import '../../../db/db.dart';
import '../../../l10n/l10n.dart';
import '../../../stores/stores.dart';
import '../../../theme/theme.dart';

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
