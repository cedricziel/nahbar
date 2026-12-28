import 'dart:async';
import 'dart:typed_data';

import 'package:nahbar/api_client.dart';
import 'package:nahbar/theme.dart';
import 'package:nahbar/widgets.dart';
import 'package:widgetbook/widgetbook.dart';

import '../../fixtures.dart';
import '../../use_case.dart';

WidgetbookComponent avatar() => component('Avatar', [
  useCase('Initialen', (context) => const Avatar(initials: 'AB')),
  useCase(
    'Größe und Farbe',
    (context) => wrapped([
      Avatar(initials: 'HK', size: 28, color: context.colors.blue),
      Avatar(initials: 'HK', size: 56, color: context.colors.amber),
    ]),
  ),
  useCase(
    'Foto',
    (context) =>
        Avatar(initials: 'AB', size: 56, photo: Future.value(demoPhoto)),
  ),
  useCase(
    'Foto lädt',
    (context) =>
        Avatar(initials: 'AB', size: 56, photo: Completer<Uint8List>().future),
  ),
  useCase(
    'Foto scheitert',
    (context) => Avatar(
      initials: 'AB',
      size: 56,
      photo: Future<Uint8List>.error(const ApiError('Foto nicht gefunden.')),
    ),
  ),
  useCase(
    'rund',
    (context) => wrapped([
      const Avatar(initials: 'AB', size: 72, round: true),
      Avatar(
        initials: 'AB',
        size: 72,
        round: true,
        photo: Future.value(demoPhoto),
      ),
    ]),
  ),
  useCase('ohne Foto', (context) => const Avatar(initials: 'AB', size: 56)),
]);
