import 'package:nahbar/theme.dart';
import 'package:nahbar/widgets.dart';
import 'package:widgetbook/widgetbook.dart';

import '../../use_case.dart';

WidgetbookComponent softProgress() => component('SoftProgress', [
  useCase('Prozent', (context) => const SoftProgress(value: 65)),
  useCase(
    'Farbe',
    (context) => SoftProgress(value: 30, color: context.colors.amber),
  ),
  useCase('voll', (context) => const SoftProgress(value: 100)),
  useCase('lädt', (context) => const SoftProgress.loading()),
  useCase('lädt, Höhe 2', (context) => const SoftProgress.loading(height: 2)),
]);
