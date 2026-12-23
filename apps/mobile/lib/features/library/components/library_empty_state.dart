import 'package:flutter/widgets.dart';
import 'package:forui/forui.dart';

import '../../../l10n/l10n.dart';

class LibraryEmptyState extends StatelessWidget {
  const LibraryEmptyState({
    required this.isLibraryEmpty,
    required this.importing,
    required this.onImport,
    required this.onClearFilters,
    super.key,
  });

  final bool isLibraryEmpty;
  final bool importing;
  final VoidCallback onImport;
  final VoidCallback onClearFilters;

  @override
  Widget build(BuildContext context) {
    final t = context.strings;
    final colors = context.theme.colors;
    final typo = context.theme.typography;

    return Center(
      child: Padding(
        padding: const EdgeInsets.all(24),
        child: Column(
          mainAxisSize: MainAxisSize.min,
          children: [
            Container(
              width: 64,
              height: 64,
              decoration: BoxDecoration(
                color: colors.primary.withValues(alpha: .12),
                borderRadius: context.theme.style.borderRadius.lg,
              ),
              child: Icon(
                isLibraryEmpty ? FLucideIcons.bookOpen : FLucideIcons.search,
                size: 28,
                color: colors.primary,
              ),
            ),
            const SizedBox(height: 16),
            Text(
              isLibraryEmpty ? t.empty : t.noMatches,
              textAlign: TextAlign.center,
              style: typo.display.lg.copyWith(fontWeight: FontWeight.w600),
            ),
            if (isLibraryEmpty) ...[
              const SizedBox(height: 6),
              Text(
                t.emptyHint,
                textAlign: TextAlign.center,
                style: typo.body.sm.copyWith(color: colors.mutedForeground),
              ),
            ],
            const SizedBox(height: 20),
            if (isLibraryEmpty)
              FButton(
                mainAxisSize: .min,
                prefix: const Icon(FLucideIcons.folderPlus),
                onPress: importing ? null : onImport,
                child: Text(t.importFolder),
              )
            else
              FButton(
                variant: .outline,
                mainAxisSize: .min,
                onPress: onClearFilters,
                child: Text(t.clearFilters),
              ),
          ],
        ),
      ),
    );
  }
}
