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
  final t = context.strings;
  final proceed = await showConfirmDialog(
    context: context,
    title: t.permission,
    body: t.permissionWhy,
    cancelLabel: t.cancel,
    confirmLabel: t.allow,
  );
  if (!proceed) {
    return false;
  }
  final permission = await Permission.manageExternalStorage.request();
  if (!permission.isGranted && context.mounted) {
    notify(context, context.strings.denied);
  }
  return permission.isGranted;
}
