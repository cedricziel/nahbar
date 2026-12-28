import 'package:material_ui/material_ui.dart';
import 'package:nahbar/widgets.dart';
import 'package:widgetbook/widgetbook.dart';

import '../../use_case.dart';

WidgetbookComponent emptyState() => component('EmptyState', [
  useCase(
    'Standard',
    (_) => const EmptyState(
      icon: Icons.inbox_outlined,
      title: 'Noch keine Rechnungen',
      message:
          'Sobald ein Monat abgerechnet ist, erscheinen die Rechnungen hier.',
    ),
  ),
  useCase(
    'Suche ohne Treffer',
    (_) => const EmptyState(
      icon: Icons.search_off_outlined,
      title: 'Nichts gefunden',
      message: 'Ändern Sie den Suchbegriff oder setzen Sie die Filter zurück.',
    ),
  ),
]);
