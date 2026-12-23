import 'package:flutter/widgets.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:forui/forui.dart';

import '../../l10n/l10n.dart';
import 'loading_indicator.dart';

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
