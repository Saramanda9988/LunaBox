import 'package:flutter/widgets.dart';
import 'package:forui/forui.dart';

import '../../../components/ui/ui.dart';
import '../../../l10n/l10n.dart';
import '../../../stores/stores.dart';
import '../../../theme/theme.dart';

class LibraryTopBar extends StatelessWidget {
  const LibraryTopBar({
    required this.query,
    required this.importing,
    required this.sort,
    required this.onQueryChanged,
    required this.onImport,
    required this.onSortFieldChanged,
    required this.onSortDirectionChanged,
    this.onOpenRemotePc,
    super.key,
  });

  final TextEditingController query;
  final bool importing;
  final LibrarySort sort;
  final ValueChanged<String> onQueryChanged;
  final VoidCallback onImport;
  final VoidCallback? onOpenRemotePc;
  final ValueChanged<LibrarySortField> onSortFieldChanged;
  final ValueChanged<LibrarySortDirection> onSortDirectionChanged;

  @override
  Widget build(BuildContext context) {
    final t = context.strings;
    final colors = context.theme.colors;

    return Padding(
      padding: const EdgeInsets.fromLTRB(12, 8, 12, 10),
      child: Row(
        children: [
          Expanded(
            child: FTextField(
              size: .sm,
              hint: t.search,
              textInputAction: .search,
              style: lunaSearchFieldStyle(colors.brightness),
              prefixBuilder: (context, style, variants) =>
                  FTextField.prefixIconBuilder(
                    context,
                    style,
                    variants,
                    const Icon(FLucideIcons.search),
                  ),
              clearable: (value) => value.text.isNotEmpty,
              control: .managed(
                controller: query,
                onChange: (value) => onQueryChanged(value.text),
              ),
            ),
          ),
          if (onOpenRemotePc != null) ...[
            const SizedBox(width: 8),
            _CircleIconButton(
              semanticsLabel: t.pcRemoteLibrary,
              onPress: onOpenRemotePc,
              child: Icon(
                FLucideIcons.monitor,
                size: 18,
                color: colors.foreground,
              ),
            ),
          ],
          const SizedBox(width: 8),
          _CircleIconButton(
            semanticsLabel: t.importFolder,
            onPress: importing ? null : onImport,
            child: importing
                ? const SizedBox.square(
                    dimension: 18,
                    child: FCircularProgress(),
                  )
                : Icon(FLucideIcons.plus, size: 19, color: colors.foreground),
          ),
          const SizedBox(width: 8),
          DropdownMenu(
            sections: [
              DropdownMenuSection(
                label: t.sortBy,
                items: [
                  DropdownMenuItem(
                    label: t.sortAddedAt,
                    selected: sort.field == LibrarySortField.addedAt,
                    closeOnSelect: false,
                    onPress: () => onSortFieldChanged(LibrarySortField.addedAt),
                  ),
                  DropdownMenuItem(
                    label: t.sortRecentlyPlayed,
                    selected: sort.field == LibrarySortField.recentlyPlayed,
                    closeOnSelect: false,
                    onPress: () =>
                        onSortFieldChanged(LibrarySortField.recentlyPlayed),
                  ),
                  DropdownMenuItem(
                    label: t.sortName,
                    selected: sort.field == LibrarySortField.name,
                    closeOnSelect: false,
                    onPress: () => onSortFieldChanged(LibrarySortField.name),
                  ),
                  DropdownMenuItem(
                    label: t.sortCompany,
                    selected: sort.field == LibrarySortField.company,
                    closeOnSelect: false,
                    onPress: () => onSortFieldChanged(LibrarySortField.company),
                  ),
                ],
              ),
              DropdownMenuSection(
                label: t.sortOrder,
                items: [
                  DropdownMenuItem(
                    label: t.sortAscending,
                    selected: sort.direction == LibrarySortDirection.ascending,
                    closeOnSelect: false,
                    onPress: () =>
                        onSortDirectionChanged(LibrarySortDirection.ascending),
                  ),
                  DropdownMenuItem(
                    label: t.sortDescending,
                    selected: sort.direction == LibrarySortDirection.descending,
                    closeOnSelect: false,
                    onPress: () =>
                        onSortDirectionChanged(LibrarySortDirection.descending),
                  ),
                ],
              ),
            ],
            triggerBuilder: (context, toggle) => _CircleIconButton(
              semanticsLabel: t.sortBy,
              onPress: toggle,
              child: Icon(
                FLucideIcons.listFilter,
                size: 19,
                color: colors.foreground,
              ),
            ),
          ),
        ],
      ),
    );
  }
}

class _CircleIconButton extends StatelessWidget {
  const _CircleIconButton({
    required this.semanticsLabel,
    required this.onPress,
    required this.child,
  });

  final String semanticsLabel;
  final VoidCallback? onPress;
  final Widget child;

  @override
  Widget build(BuildContext context) {
    final colors = context.theme.colors;
    return FTappable(
      semanticsLabel: semanticsLabel,
      onPress: onPress,
      builder: (context, variants, child) {
        final pressed = variants.contains(FTappableVariant.pressed);
        return DecoratedBox(
          decoration: BoxDecoration(
            color: pressed ? colors.border : colors.muted,
            shape: BoxShape.circle,
            border: Border.all(color: colors.border),
          ),
          child: child,
        );
      },
      child: SizedBox.square(dimension: 40, child: Center(child: child)),
    );
  }
}
