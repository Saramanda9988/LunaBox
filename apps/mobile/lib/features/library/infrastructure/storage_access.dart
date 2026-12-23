import 'dart:io';

import 'package:flutter/widgets.dart';
import 'package:permission_handler/permission_handler.dart';

import '../../../components/ui/ui.dart';
import '../../../l10n/l10n.dart';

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
