import 'dart:convert';
import 'dart:typed_data';

import 'package:nahbar/api_client.dart';
import 'package:nahbar/download.dart';
import 'package:nahbar/widgets.dart';
import 'package:widgetbook/widgetbook.dart';

import '../../use_case.dart';

Download _csv() => Download(
  name: 'klienten.csv',
  bytes: Uint8List.fromList(utf8.encode('Name;Ort\nAnna Berger;Düsseldorf\n')),
  mimeType: 'text/csv',
);

WidgetbookComponent exportButton() => component('ExportButton', [
  useCase(
    'Standard',
    (context) => ExportButton(
      file: _csv,
      save: (file) async => showNotice(context, '${file.name} gespeichert'),
    ),
  ),
  useCase('ohne Datei', (_) => const ExportButton(file: null)),
  useCase(
    'mit Beschriftung',
    (context) => ExportButton(
      file: _csv,
      label: 'CSV exportieren',
      save: (file) async => showNotice(context, '${file.name} gespeichert'),
    ),
  ),
  useCase(
    'vom Server gebaut',
    (context) => ExportButton.fetch(
      fetch: () async {
        await Future<void>.delayed(const Duration(seconds: 1));
        return _csv();
      },
      save: (file) async => showNotice(context, '${file.name} gespeichert'),
    ),
  ),
  useCase(
    'Server lehnt ab',
    (context) => ExportButton.fetch(
      fetch: () async =>
          throw const ApiError('Der Monat ist noch nicht freigegeben.'),
      save: (file) async => showNotice(context, '${file.name} gespeichert'),
    ),
  ),
]);
