import 'package:flutter/widgets.dart';
import 'package:forui/forui.dart';

import '../../theme/theme.dart';

class DisclosureIcon extends StatelessWidget {
  const DisclosureIcon({required this.expanded, super.key});
  final bool expanded;

  @override
  Widget build(BuildContext context) => AnimatedRotation(
    turns: expanded ? .5 : 0,
    duration: motionDuration(context),
    curve: Curves.easeOut,
    child: const Icon(FLucideIcons.chevronDown),
  );
}
