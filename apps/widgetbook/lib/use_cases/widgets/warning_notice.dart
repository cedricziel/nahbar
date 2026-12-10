import 'package:flutter/material.dart';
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
]);
