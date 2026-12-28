import 'package:material_ui/material_ui.dart';
import 'package:nahbar/widgets.dart';
import 'package:widgetbook/widgetbook.dart';

import '../../use_case.dart';

WidgetbookComponent confirmActionComponent() => component('confirmAction', [
  useCase(
    'Standard',
    (_) => trigger('Rechnung stornieren', (context) async {
      final yes = await confirmAction(
        context,
        title: 'Rechnung stornieren?',
        message: 'Die Rechnung RE-2026-0042 wird storniert.',
        confirmLabel: 'Stornieren',
      );
      if (context.mounted) {
        showNotice(context, yes ? 'Storniert' : 'Abgebrochen');
      }
    }),
  ),
  useCase(
    'mit Inhalt',
    (_) => trigger('Einsätze löschen', (context) async {
      final yes = await confirmAction(
        context,
        title: 'Einsätze löschen?',
        content: const Column(
          mainAxisSize: MainAxisSize.min,
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Text('Betroffen sind:'),
            Text('· Anna Berger, 08.12.2026'),
            Text('· Anna Berger, 15.12.2026'),
          ],
        ),
        confirmLabel: 'Löschen',
        cancelLabel: 'Behalten',
        scrollable: true,
      );
      if (context.mounted) {
        showNotice(context, yes ? 'Gelöscht' : 'Abgebrochen');
      }
    }),
  ),
]);
