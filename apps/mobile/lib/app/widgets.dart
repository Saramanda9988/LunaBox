import 'dart:io';
import 'dart:typed_data';
import 'dart:ui' show ImageFilter;

// Flutter's SDK localization delegates and fl_chart use the SDK Material types.
// ignore: deprecated_member_use
import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../data/db/database.dart';
import '../data/repositories/games.dart';
import '../l10n/generated/strings.dart';
import '../metadata/clients.dart';
import 'providers.dart';

// ignore: deprecated_member_use
export 'package:flutter/material.dart';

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
  ScaffoldMessenger.of(context)
      .showSnackBar(SnackBar(content: Text(message.toString())));
}

class AsyncBody<T> extends StatelessWidget {
  const AsyncBody(this.value, this.builder, {super.key});
  final AsyncValue<T> value;
  final Widget Function(T) builder;
  @override
  Widget build(BuildContext context) => value.when(
    data: builder,
    loading: () => const Center(child: CircularProgressIndicator()),
    error: (e, _) => Center(child: Text('${context.strings.loadError}\n$e')),
  );
}

final _remoteCover = FutureProvider.autoDispose.family<List<int>, String>((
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
    final colors = Theme.of(context).colorScheme;
    final hide =
        game.isNsfw && !(ref.watch(adultCoversProvider).asData?.value ?? false);
    final placeholder = ColoredBox(
      color: colors.secondaryContainer,
      child: Center(
        child: Icon(
          Icons.menu_book_outlined,
          color: colors.onSecondaryContainer,
          size: 32,
        ),
      ),
    );
    Widget picture = placeholder;
    final url = game.coverUrl;
    if (url.startsWith('https://') || url.startsWith('http://')) {
      final bytes = ref.watch(_remoteCover(url)).asData?.value;
      if (bytes != null) {
        picture = Image.memory(
          Uint8List.fromList(bytes),
          fit: BoxFit.cover,
          errorBuilder: (_, _, _) => placeholder,
        );
      }
    } else if (url.isNotEmpty) {
      picture = Image.file(
        File(url),
        fit: BoxFit.cover,
        errorBuilder: (_, _, _) => placeholder,
      );
    }
    return Semantics(
      label: hide ? context.strings.adultCover : game.name,
      image: true,
      child: ClipRect(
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

Future<void> chooseStatus(
  BuildContext context,
  WidgetRef ref,
  Game game,
) async {
  final status = await showModalBottomSheet<String>(
    context: context,
    showDragHandle: true,
    builder: (sheet) => SafeArea(
      child: ListView(
        shrinkWrap: true,
        children: [
          for (final s in statuses)
            ListTile(
              title: Text(statusName(s, sheet.strings)),
              trailing: s == game.status ? const Icon(Icons.check) : null,
              onTap: () => Navigator.pop(sheet, s),
            ),
        ],
      ),
    ),
  );
  if (status != null && context.mounted) {
    await ref.read(gamesProvider).setStatus(game.id, status);
  }
}
