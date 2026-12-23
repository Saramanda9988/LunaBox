import 'package:flutter/widgets.dart';
import 'package:forui/forui.dart';

void notify(BuildContext context, Object message) {
  showFToast(
    context: context,
    title: Text(message.toString()),
    duration: const Duration(seconds: 3),
  );
}
