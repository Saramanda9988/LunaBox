import 'dart:convert';

import 'package:flutter/widgets.dart';
import 'package:forui/forui.dart';

import '../../../db/db.dart';
import '../../../l10n/l10n.dart';
import '../../library/library.dart';

class GameHeroHeader extends StatelessWidget {
  const GameHeroHeader({
    required this.game,
    required this.running,
    required this.canLaunch,
    required this.onLaunch,
    required this.onChangeStatus,
    required this.onOpenMetadata,
    required this.onRemove,
    this.unavailableReason,
    this.errorText,
    super.key,
  });

  final Game game;
  final bool running;
  final bool canLaunch;
  final VoidCallback onLaunch;
  final VoidCallback onChangeStatus;
  final VoidCallback onOpenMetadata;
  final VoidCallback onRemove;
  final String? unavailableReason;
  final String? errorText;

  List<String> _parseAliases(String raw) {
    if (raw.trim().isEmpty) return const [];
    try {
      final decoded = jsonDecode(raw);
      if (decoded is List) {
        return [
          for (final item in decoded)
            if (item is String && item.trim().isNotEmpty) item.trim(),
        ];
      }
    } on FormatException {
      return const [];
    }
    return const [];
  }

  @override
  Widget build(BuildContext context) {
    final t = context.strings;
    final colors = context.theme.colors;
    final typo = context.theme.typography;
    final aliases = _parseAliases(game.aliases);
    final subtitle = aliases.join(' · ');
    final maxCoverWidth = MediaQuery.sizeOf(context).width - 32;

    return Padding(
      padding: const EdgeInsets.fromLTRB(16, 4, 16, 16),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          // Top cover: fixed height, unconstrained natural width.
          ConstrainedBox(
            constraints: BoxConstraints(
              maxHeight: 196,
              maxWidth: maxCoverWidth,
            ),
            child: DecoratedBox(
              decoration: BoxDecoration(
                borderRadius: BorderRadius.circular(12),
                boxShadow: [
                  BoxShadow(
                    color: colors.brightness == Brightness.dark
                        ? const Color(0x66000000)
                        : const Color(0x24000000),
                    blurRadius: 20,
                    offset: const Offset(0, 8),
                  ),
                ],
              ),
              child: Cover(
                game,
                height: 196,
                fit: BoxFit.fitHeight,
                borderRadius: BorderRadius.circular(12),
              ),
            ),
          ),
          const SizedBox(height: 16),
          // Title
          Text(
            game.name,
            style: typo.display.lg.copyWith(
              fontSize: 22,
              height: 1.25,
              fontWeight: FontWeight.w700,
              color: colors.foreground,
            ),
          ),
          // Subtitle / aliases from metadata source
          if (subtitle.isNotEmpty) ...[
            const SizedBox(height: 4),
            Text(
              subtitle,
              maxLines: 1,
              overflow: TextOverflow.ellipsis,
              style: typo.body.sm.copyWith(
                fontSize: 13.5,
                color: colors.mutedForeground,
              ),
            ),
          ],
          // Company + Release date row
          if (game.company.isNotEmpty || game.releaseDate.isNotEmpty) ...[
            const SizedBox(height: 10),
            Wrap(
              spacing: 14,
              runSpacing: 6,
              crossAxisAlignment: WrapCrossAlignment.center,
              children: [
                if (game.company.isNotEmpty)
                  _MetaChip(icon: FLucideIcons.building2, text: game.company),
                if (game.releaseDate.isNotEmpty)
                  _MetaChip(
                    icon: FLucideIcons.calendar,
                    text: game.releaseDate,
                  ),
              ],
            ),
          ],
          // Rating block (score + 5 stars)
          if (game.rating case final score?) ...[
            const SizedBox(height: 10),
            _RatingDisplay(score: score),
          ],
          const SizedBox(height: 16),
          // Action row: primary launch button | divider | icon actions
          SingleChildScrollView(
            scrollDirection: Axis.horizontal,
            child: Row(
              children: [
                _PrimaryLaunchButton(
                  label: running ? t.running : t.play,
                  icon: running ? FLucideIcons.clock : FLucideIcons.play,
                  enabled: !running && canLaunch,
                  onPress: onLaunch,
                ),
                Padding(
                  padding: const EdgeInsets.symmetric(horizontal: 10),
                  child: Container(width: 1, height: 22, color: colors.border),
                ),
                _StatusActionButton(
                  label: statusName(game.status, t),
                  onPress: onChangeStatus,
                ),
                const SizedBox(width: 8),
                _ActionIconButton(
                  icon: FLucideIcons.sparkles,
                  semanticsLabel: t.metadata,
                  onPress: onOpenMetadata,
                ),
                const SizedBox(width: 8),
                _ActionIconButton(
                  icon: FLucideIcons.trash2,
                  semanticsLabel: t.remove,
                  destructive: true,
                  onPress: onRemove,
                ),
              ],
            ),
          ),
          if (unavailableReason case final note?) ...[
            const SizedBox(height: 8),
            Text(
              note,
              style: typo.body.xs.copyWith(color: colors.mutedForeground),
            ),
          ],
          if (errorText case final err?) ...[
            const SizedBox(height: 8),
            Text(err, style: typo.body.xs.copyWith(color: colors.destructive)),
          ],
        ],
      ),
    );
  }
}

class _MetaChip extends StatelessWidget {
  const _MetaChip({required this.icon, required this.text});

  final IconData icon;
  final String text;

  @override
  Widget build(BuildContext context) {
    final colors = context.theme.colors;
    final typo = context.theme.typography;
    return Row(
      mainAxisSize: MainAxisSize.min,
      children: [
        Icon(icon, size: 14, color: colors.mutedForeground),
        const SizedBox(width: 5),
        Text(
          text,
          style: typo.body.xs.copyWith(
            fontSize: 13,
            color: colors.mutedForeground,
          ),
        ),
      ],
    );
  }
}

class _RatingDisplay extends StatelessWidget {
  const _RatingDisplay({required this.score});
  final double score;

  @override
  Widget build(BuildContext context) {
    final colors = context.theme.colors;
    final typo = context.theme.typography;
    final filledStars = (score / 2).round().clamp(0, 5);
    const starColor = Color(0xfff59e0b);

    return Row(
      mainAxisSize: MainAxisSize.min,
      crossAxisAlignment: CrossAxisAlignment.center,
      children: [
        Text(
          score.toStringAsFixed(1),
          style: typo.display.md.copyWith(
            fontSize: 22,
            height: 1.1,
            fontWeight: FontWeight.w700,
            color: colors.foreground,
          ),
        ),
        const SizedBox(width: 8),
        Row(
          mainAxisSize: MainAxisSize.min,
          children: [
            for (var i = 0; i < 5; i++) ...[
              if (i > 0) const SizedBox(width: 2),
              Icon(
                FLucideIcons.star,
                size: 14,
                color: i < filledStars
                    ? starColor
                    : colors.mutedForeground.withValues(alpha: 0.35),
              ),
            ],
          ],
        ),
        const SizedBox(width: 6),
        Text(
          '/ 10',
          style: typo.body.xs.copyWith(
            fontSize: 12,
            color: colors.mutedForeground,
          ),
        ),
      ],
    );
  }
}

class _PrimaryLaunchButton extends StatelessWidget {
  const _PrimaryLaunchButton({
    required this.label,
    required this.icon,
    required this.enabled,
    required this.onPress,
  });

  final String label;
  final IconData icon;
  final bool enabled;
  final VoidCallback onPress;

  @override
  Widget build(BuildContext context) {
    final colors = context.theme.colors;
    final typo = context.theme.typography;
    final bg = enabled ? colors.primary : colors.primary.withValues(alpha: 0.4);
    final fg = colors.primaryForeground;

    return Semantics(
      button: true,
      enabled: enabled,
      child: GestureDetector(
        behavior: HitTestBehavior.opaque,
        onTap: enabled ? onPress : null,
        child: DecoratedBox(
          decoration: BoxDecoration(
            color: bg,
            borderRadius: BorderRadius.circular(10),
          ),
          child: SizedBox(
            height: 38,
            child: Padding(
              padding: const EdgeInsets.symmetric(horizontal: 16),
              child: Row(
                mainAxisSize: MainAxisSize.min,
                children: [
                  Icon(icon, size: 16, color: fg),
                  const SizedBox(width: 7),
                  Text(
                    label,
                    style: typo.body.sm.copyWith(
                      fontSize: 14,
                      fontWeight: FontWeight.w600,
                      color: fg,
                    ),
                  ),
                ],
              ),
            ),
          ),
        ),
      ),
    );
  }
}

class _StatusActionButton extends StatelessWidget {
  const _StatusActionButton({required this.label, required this.onPress});

  final String label;
  final VoidCallback onPress;

  @override
  Widget build(BuildContext context) {
    final colors = context.theme.colors;
    final typo = context.theme.typography;

    return Semantics(
      button: true,
      child: GestureDetector(
        behavior: HitTestBehavior.opaque,
        onTap: onPress,
        child: DecoratedBox(
          decoration: BoxDecoration(
            color: colors.primary.withValues(alpha: 0.12),
            borderRadius: BorderRadius.circular(10),
            border: Border.all(
              color: colors.primary.withValues(alpha: 0.45),
              width: 0.75,
            ),
          ),
          child: SizedBox(
            height: 38,
            child: Padding(
              padding: const EdgeInsets.symmetric(horizontal: 12),
              child: Row(
                mainAxisSize: MainAxisSize.min,
                children: [
                  Icon(FLucideIcons.bookmark, size: 15, color: colors.primary),
                  const SizedBox(width: 6),
                  Text(
                    label,
                    style: typo.body.sm.copyWith(
                      fontSize: 13.5,
                      fontWeight: FontWeight.w500,
                      color: colors.primary,
                    ),
                  ),
                ],
              ),
            ),
          ),
        ),
      ),
    );
  }
}

class _ActionIconButton extends StatelessWidget {
  const _ActionIconButton({
    required this.icon,
    required this.semanticsLabel,
    required this.onPress,
    this.destructive = false,
  });

  final IconData icon;
  final String semanticsLabel;
  final VoidCallback onPress;
  final bool destructive;

  @override
  Widget build(BuildContext context) {
    final colors = context.theme.colors;
    return Semantics(
      label: semanticsLabel,
      button: true,
      child: GestureDetector(
        behavior: HitTestBehavior.opaque,
        onTap: onPress,
        child: DecoratedBox(
          decoration: BoxDecoration(
            color: colors.muted,
            borderRadius: BorderRadius.circular(10),
            border: Border.all(color: colors.border, width: 0.75),
          ),
          child: SizedBox.square(
            dimension: 38,
            child: Center(
              child: Icon(
                icon,
                size: 17,
                color: destructive ? colors.destructive : colors.foreground,
              ),
            ),
          ),
        ),
      ),
    );
  }
}
