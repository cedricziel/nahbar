import 'package:material_ui/material_ui.dart';
import 'package:nahbar/widgets.dart';
import 'package:widgetbook/widgetbook.dart';

import '../../use_case.dart';

WidgetbookComponent warningNotice() => component('WarningNotice', [
  useCase(
    'Standard',
    (_) =>
        const WarningNotice('Für Dezember fehlt noch die Freigabe des Monats.'),
  ),
  useCase(
    'mit Aktion',
    (context) => WarningNotice(
      'Zwei Einsätze überschneiden sich.',
      action: TextButton(
        onPressed: tapped(context, 'Angesehen'),
        child: const Text('Ansehen'),
      ),
    ),
  ),
  useCase(
    'anderes Symbol',
    (_) => const WarningNotice(
      'Die zweite Kraft fehlt.',
      icon: Icons.person_off_outlined,
    ),
  ),
  useCase(
    'Gefahr',
    (_) => const WarningNotice(
      'Die Frist ist überfällig.',
      tone: NoticeTone.danger,
      icon: Icons.error_outline,
    ),
  ),
  useCase(
    'Information',
    (_) => const WarningNotice(
      'Zwei Einsätze wurden geändert.',
      tone: NoticeTone.info,
      icon: Icons.info_outline,
    ),
  ),
  useCase(
    'Erfolg',
    (_) => const WarningNotice(
      'Woche veröffentlicht.',
      tone: NoticeTone.success,
      icon: Icons.check_circle_outline,
    ),
  ),
  useCase(
    'mit Titel',
    (_) => const WarningNotice(
      'Bitte vor dem Monatsabschluss prüfen.',
      title: 'Freigabe fehlt',
    ),
  ),
  useCase(
    'mit Inhalt',
    (_) => const WarningNotice(
      'Vertretung nötig: 2 Einsätze nach einem Austritt',
      tone: NoticeTone.danger,
      icon: Icons.person_off_outlined,
      child: Text('Mo 08:00 · Frau Beispiel · bisher Max Muster'),
    ),
  ),
]);
