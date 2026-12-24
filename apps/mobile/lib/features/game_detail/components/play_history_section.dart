import 'package:flutter/widgets.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:forui/forui.dart';
import 'package:intl/intl.dart';

import '../../../components/ui/ui.dart';
import '../../../db/db.dart';
import '../../../l10n/l10n.dart';

class PlayHistorySection extends StatelessWidget {
  const PlayHistorySection({
    required this.totalSeconds,
    required this.sessions,
    super.key,
  });

  final AsyncValue<int> totalSeconds;
  final AsyncValue<List<PlaySession>> sessions;

  @override
  Widget build(BuildContext context) {
    final t = context.strings;
    final colors = context.theme.colors;
    final typo = context.theme.typography;
    final dark = colors.brightness == Brightness.dark;
    final divider = dark ? const Color(0x1affffff) : const Color(0xffe4e4e7);

    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        SheetPanel(
          padding: const EdgeInsets.all(16),
          child: Row(
            children: [
              Expanded(
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Text(
                      t.total,
                      style: typo.body.xs.copyWith(
                        fontSize: 12.5,
                        color: colors.mutedForeground,
                      ),
                    ),
                    const SizedBox(height: 4),
                    AsyncBody(
                      totalSeconds,
                      (sec) => Text(
                        elapsed(sec, t),
                        style: typo.display.sm.copyWith(
                          fontWeight: FontWeight.w700,
                          color: colors.primary,
                        ),
                      ),
                    ),
                  ],
                ),
              ),
              Container(width: 0.75, height: 34, color: divider),
              const SizedBox(width: 16),
              Expanded(
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Text(
                      t.sessions,
                      style: typo.body.xs.copyWith(
                        fontSize: 12.5,
                        color: colors.mutedForeground,
                      ),
                    ),
                    const SizedBox(height: 4),
                    AsyncBody(
                      sessions,
                      (rows) => Text(
                        '${rows.length}',
                        style: typo.display.sm.copyWith(
                          fontWeight: FontWeight.w700,
                          color: colors.foreground,
                        ),
                      ),
                    ),
                  ],
                ),
              ),
            ],
          ),
        ),
        const SizedBox(height: 20),
        Text(
          t.recent,
          style: typo.body.sm.copyWith(
            fontSize: 15,
            fontWeight: FontWeight.w600,
            color: colors.foreground,
          ),
        ),
        const SizedBox(height: 10),
        AsyncBody(
          sessions,
          (rows) => rows.isEmpty
              ? SheetPanel(
                  padding: const EdgeInsets.symmetric(
                    horizontal: 14,
                    vertical: 16,
                  ),
                  child: Row(
                    children: [
                      Icon(
                        FLucideIcons.history,
                        size: 17,
                        color: colors.mutedForeground,
                      ),
                      const SizedBox(width: 12),
                      Text(
                        t.noSessions,
                        style: typo.body.sm.copyWith(
                          color: colors.mutedForeground,
                        ),
                      ),
                    ],
                  ),
                )
              : SheetPanel(
                  child: Column(
                    mainAxisSize: MainAxisSize.min,
                    children: [
                      for (final (index, s) in rows.indexed) ...[
                        if (index > 0) Container(height: 0.75, color: divider),
                        Padding(
                          padding: const EdgeInsets.symmetric(
                            horizontal: 14,
                            vertical: 13,
                          ),
                          child: Row(
                            children: [
                              Icon(
                                FLucideIcons.history,
                                size: 16,
                                color: colors.mutedForeground,
                              ),
                              const SizedBox(width: 12),
                              Expanded(
                                child: Text(
                                  DateFormat.yMMMd(
                                    Localizations.localeOf(context)
                                        .toLanguageTag(),
                                  ).add_Hm().format(s.startTime.toLocal()),
                                  style: typo.body.sm.copyWith(
                                    fontSize: 14,
                                    color: colors.foreground,
                                  ),
                                ),
                              ),
                              Text(
                                s.duration == null
                                    ? t.running
                                    : elapsed(s.duration!, t),
                                style: typo.body.xs.copyWith(
                                  fontSize: 13,
                                  color: colors.mutedForeground,
                                ),
                              ),
                            ],
                          ),
                        ),
                      ],
                    ],
                  ),
                ),
        ),
      ],
    );
  }
}
