import 'package:flutter/widgets.dart';
import 'package:forui/forui.dart';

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
