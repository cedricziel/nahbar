import 'package:nahbar/theme.dart';
import 'package:nahbar/widgets.dart';
import 'package:widgetbook/widgetbook.dart';

import '../../use_case.dart';

WidgetbookComponent softProgress() => component('SoftProgress', [
  useCase('Prozent', (_) => const SoftProgress(value: 65)),
  useCase(
    'Farbe',
    (_) => const SoftProgress(value: 30, color: NahbarColors.amber),
  ),
  useCase('voll', (_) => const SoftProgress(value: 100)),
  useCase('lädt', (_) => const SoftProgress.loading()),
  useCase('lädt, Höhe 2', (_) => const SoftProgress.loading(height: 2)),
]);
