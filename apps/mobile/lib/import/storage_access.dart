import 'dart:io';

import 'package:permission_handler/permission_handler.dart';

import '../app/widgets.dart';

Future<bool> ensureStorageAccess(BuildContext context) async {
  if (!Platform.isAndroid || await Permission.manageExternalStorage.isGranted) {
    return true;
  }
  if (!context.mounted) {
    return false;
  }
  final proceed = await showDialog<bool>(
    context: context,
    builder: (dialog) => AlertDialog(
      title: Text(dialog.strings.permission),
      content: Text(dialog.strings.permissionWhy),
      actions: [
        TextButton(
          onPressed: () => Navigator.pop(dialog, false),
          child: Text(dialog.strings.cancel),
        ),
        FilledButton(
          onPressed: () => Navigator.pop(dialog, true),
          child: Text(dialog.strings.allow),
        ),
      ],
    ),
  );
  if (proceed != true) {
    return false;
  }
  final permission = await Permission.manageExternalStorage.request();
  if (!permission.isGranted && context.mounted) {
    notify(context, context.strings.denied);
  }
  return permission.isGranted;
}
