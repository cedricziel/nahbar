import 'package:flutter/widgets.dart';
import 'package:nahbar/widgets.dart';
import 'package:widgetbook/widgetbook.dart';

import '../../use_case.dart';

WidgetbookComponent loadingState() => component('LoadingState', [
  useCase('Standard', (_) => const LoadingState()),
  useCase('mit Beschriftung', (_) => const LoadingState(label: 'Lädt …')),
  useCase(
    'klein',
    (_) => const Align(
      alignment: Alignment.centerLeft,
      child: LoadingState.inline(),
    ),
  ),
]);
