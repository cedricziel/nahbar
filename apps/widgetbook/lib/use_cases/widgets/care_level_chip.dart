import 'package:nahbar/widgets.dart';
import 'package:widgetbook/widgetbook.dart';

import '../../use_case.dart';

WidgetbookComponent careLevelChip() => component('CareLevelChip', [
  useCase('Pflegegrad 3', (_) => const CareLevelChip(3)),
  useCase(
    'alle Pflegegrade',
    (_) => wrapped([
      for (var level = 0; level <= 5; level++) CareLevelChip(level),
    ]),
  ),
]);
