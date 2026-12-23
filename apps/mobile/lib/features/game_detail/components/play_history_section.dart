import 'package:flutter/widgets.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:forui/forui.dart';
import 'package:intl/intl.dart';

import '../../../components/ui/ui.dart';
import '../../../db/db.dart';
import '../../../l10n/l10n.dart';

class PlayHistorySection extends StatelessWidget {
  const PlayHistorySection({required this.sessions, super.key});

  final AsyncValue<List<PlaySession>> sessions;

  @override
  Widget build(BuildContext context) {
    final t = context.strings;
    return AsyncBody(
      sessions,
      (rows) => rows.isEmpty
          ? FTileGroup(
              physics: const NeverScrollableScrollPhysics(),
              label: Text(t.recent),
              children: [
                FTile(
                  prefix: const Icon(FLucideIcons.history),
                  title: Text(t.noSessions),
                ),
              ],
            )
          : FTileGroup(
              physics: const NeverScrollableScrollPhysics(),
              label: Text(t.recent),
              children: [
                for (final s in rows)
                  FTile(
                    prefix: const Icon(FLucideIcons.history),
                    title: Text(
                      DateFormat.yMMMd(
                        Localizations.localeOf(context).toLanguageTag(),
                      ).add_Hm().format(s.startTime.toLocal()),
                    ),
                    details: Text(
                      s.duration == null ? t.running : elapsed(s.duration!, t),
                    ),
                  ),
              ],
            ),
    );
  }
}
