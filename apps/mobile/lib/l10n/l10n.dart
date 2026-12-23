import 'package:flutter/widgets.dart';

import 'generated/strings.dart';

export 'generated/strings.dart';

extension LocalizedContext on BuildContext {
  Strings get strings => Strings.of(this);
}

String elapsed(int seconds, Strings text) {
  if (seconds < 60) {
    return '$seconds ${text.second}';
  }
  final minutes = seconds ~/ 60;
  if (minutes < 60) {
    return '$minutes ${text.minute}';
  }
  return '${minutes ~/ 60} ${text.hour} ${minutes % 60} ${text.minute}';
}
