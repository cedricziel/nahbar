import 'package:nahbar/widgets.dart';
import 'package:widgetbook/widgetbook.dart';

import '../../use_case.dart';

WidgetbookComponent showNoticeComponent() => component('showNotice', [
  useCase(
    'Erfolg',
    (_) => trigger(
      'Erfolg zeigen',
      (context) =>
          showNotice(context, 'Klient gespeichert', kind: NoticeKind.success),
    ),
  ),
  useCase(
    'Fehler',
    (_) => trigger(
      'Fehler zeigen',
      (context) => showNotice(
        context,
        'Speichern nicht möglich',
        kind: NoticeKind.error,
      ),
    ),
  ),
  useCase(
    'Info',
    (_) => trigger(
      'Info zeigen',
      (context) => showNotice(context, 'Die Liste wurde aktualisiert.'),
    ),
  ),
  useCase(
    'mit Rückgängig',
    (_) => trigger(
      'Mit Rückgängig zeigen',
      (context) => showNotice(
        context,
        'Einsatz gelöscht',
        onAction: () => showNotice(context, 'Einsatz wiederhergestellt'),
      ),
    ),
  ),
  useCase(
    'mit Warnungen',
    (_) => trigger(
      'Mit Warnungen zeigen',
      (context) => showNotice(
        context,
        'Einsatz gespeichert',
        kind: NoticeKind.success,
        warnings: const [
          'Thomas Klein arbeitet an diesem Tag schon 9 Stunden.',
          'Die Fahrzeit zum nächsten Einsatz ist knapp.',
        ],
      ),
    ),
  ),
]);
