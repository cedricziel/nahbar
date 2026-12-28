import 'dart:convert';
import 'dart:typed_data';

import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:nahbar/download.dart';
import 'package:nahbar/import_model.dart';
import 'package:nahbar/screens/import_wizard.dart';
import 'package:nahbar/search_select.dart';
import 'package:nahbar/theme.dart';

import 'support/search_select.dart';

class FakeImportService implements ImportService {
  FakeImportService({required this.preview, required this.result});

  ImportPreview preview;
  ImportResult result;
  final presets = <ImportPreset>[];
  Map<String, String> lastMapping = const {};
  String? lastPreset;
  String? lastSheet;
  int previews = 0;
  int runs = 0;

  @override
  Future<ImportPreview> importPreview(
    ImportKind kind, {
    required String fileName,
    required Uint8List bytes,
    Map<String, String> mapping = const {},
    String? presetId,
    String? sheet,
  }) async {
    previews++;
    lastSheet = sheet;
    lastMapping = mapping;
    lastPreset = presetId;
    return preview;
  }

  @override
  Future<ImportResult> importRun(
    ImportKind kind, {
    required String fileName,
    required Uint8List bytes,
    required Map<String, String> mapping,
    String? presetId,
    String? sheet,
  }) async {
    runs++;
    lastSheet = sheet;
    lastMapping = mapping;
    return result;
  }

  @override
  Future<List<ImportPreset>> importPresets(ImportKind kind) async => presets;

  @override
  Future<ImportPreset> importSavePreset({
    required ImportKind kind,
    required String name,
    required Map<String, String> mapping,
    bool overwrite = false,
  }) async =>
      ImportPreset(id: 'p1', kind: kind.key, name: name, mapping: mapping);

  @override
  Future<void> importDeletePreset(String id) async {}
}

ImportPreview previewWith({
  required List<ImportIssue> errors,
  required int errorRows,
}) => ImportPreview(
  kind: 'clients',
  fields: const [
    ImportFieldInfo(key: 'lastName', label: 'Nachname', required: true),
    ImportFieldInfo(key: 'firstName', label: 'Vorname', required: true),
    ImportFieldInfo(
      key: 'insuranceNumber',
      label: 'Versichertennummer',
      required: false,
    ),
  ],
  columns: const ['Nachname', 'Vorname', 'Versichertennummer'],
  mapping: const {
    'lastName': 'Nachname',
    'firstName': 'Vorname',
    'insuranceNumber': 'Versichertennummer',
  },
  missingFields: const [],
  missingColumns: const [],
  message: '',
  rows: const [
    {
      'Nachname': 'Muster',
      'Vorname': 'Erika',
      'Versichertennummer': 'A123456780',
    },
  ],
  totalRows: 40,
  errorRows: errorRows,
  errors: errors,
);

void main() {
  for (final width in [320.0, 1280.0]) {
    testWidgets('the payer import tells new from updated entries at '
        '${width.toInt()} px', (tester) async {
      tester.view.physicalSize = Size(width, 900);
      tester.view.devicePixelRatio = 1;
      addTearDown(tester.view.reset);
      final service = FakeImportService(
        preview: const ImportPreview(
          kind: 'payers',
          fields: [ImportFieldInfo(key: 'name', label: 'Name', required: true)],
          columns: ['Name'],
          mapping: {'name': 'Name'},
          missingFields: [],
          missingColumns: [],
          message: '',
          rows: [
            {'Name': 'AOK Musterland', 'Status': 'wird aktualisiert'},
          ],
          totalRows: 12,
          errorRows: 0,
          errors: [],
        ),
        result: const ImportResult(
          imported: 12,
          updated: 3,
          accounts: 0,
          errors: [],
          invitationLinks: [],
        ),
      );
      await tester.pumpWidget(
        MaterialApp(
          theme: buildNahbarTheme(),
          home: Scaffold(
            body: ImportWizard(
              kind: ImportKind.payers,
              service: service,
              saveFile: (_) async {},
              pickFile: () async =>
                  (name: 'kassen.xlsx', bytes: Uint8List.fromList([1])),
            ),
          ),
        ),
      );
      await tester.tap(find.text('Datei auswählen'));
      await tester.pumpAndSettle();
      expect(find.text('Kostenträger importieren'), findsOneWidget);
      final table = tester.widget<DataTable>(find.byType(DataTable));
      expect((table.columns.first.label as Text).data, 'Status');
      expect(find.text('wird aktualisiert'), findsOneWidget);

      await tester.tap(find.text('Importieren'));
      await tester.pumpAndSettle();
      expect(find.text('12 Kostenträger importiert.'), findsOneWidget);
      expect(find.text('9 angelegt, 3 aktualisiert.'), findsOneWidget);
      expect(tester.takeException(), isNull);
    });
  }

  final insuranceColumn = find.descendant(
    of: find.byKey(const ValueKey('insuranceNumber')),
    matching: find.byType(TextField),
  );

  testWidgets('shows row, column and reason of a bad row at 320 px', (
    tester,
  ) async {
    final service = FakeImportService(
      preview: previewWith(
        errorRows: 1,
        errors: const [
          ImportIssue(
            row: 17,
            column: 'Versichertennummer',
            reason: 'Ungültige Versichertennummer',
          ),
        ],
      ),
      result: const ImportResult(
        imported: 0,
        accounts: 0,
        errors: [],
        invitationLinks: [],
      ),
    );
    tester.view.physicalSize = const Size(320, 900);
    tester.view.devicePixelRatio = 1;
    addTearDown(tester.view.reset);

    await tester.pumpWidget(
      MaterialApp(
        theme: buildNahbarTheme(),
        home: Scaffold(
          body: ImportWizard(
            kind: ImportKind.clients,
            service: service,
            pickFile: () async =>
                (name: 'kunden.csv', bytes: Uint8List.fromList([65])),
            saveFile: (_) async {},
          ),
        ),
      ),
    );
    await tester.tap(find.text('Datei auswählen'));
    await tester.pumpAndSettle();

    await searchAndSelect(tester, insuranceColumn, 'Nicht zuordnen');
    expect(find.textContaining('40 Zeilen'), findsOneWidget);
    expect(
      find.textContaining('Zeile 17 · Versichertennummer'),
      findsOneWidget,
    );
    expect(find.textContaining('Ungültige Versichertennummer'), findsOneWidget);
    final import = tester.widget<FilledButton>(
      find.widgetWithText(FilledButton, 'Importieren'),
    );
    expect(import.onPressed, isNull);
    expect(tester.takeException(), isNull);
  });

  for (final width in [320.0, 1280.0]) {
    testWidgets(
      'exports only fallback invitation links at ${width.toInt()} px',
      (tester) async {
        final service = FakeImportService(
          preview: previewWith(errors: const [], errorRows: 0),
          result: ImportResult.fromJson({
            'imported': 12,
            'accounts': 12,
            'errors': [],
            'invitationLinks': [
              {
                'name': 'Petra Muster',
                'email': 'petra@example.invalid',
                'token': 'tok-einmal',
                'delivery': {'email': 'failed', 'sms': 'missing'},
              },
              {
                'name': 'Erika Muster',
                'email': 'erika@example.invalid',
                'delivery': {'email': 'sent', 'sms': 'failed'},
              },
            ],
          }),
        );
        final saved = <Download>[];
        tester.view.physicalSize = Size(width, 900);
        tester.view.devicePixelRatio = 1;
        addTearDown(tester.view.reset);

        await tester.pumpWidget(
          MaterialApp(
            theme: buildNahbarTheme(),
            home: Scaffold(
              body: ImportWizard(
                kind: ImportKind.employees,
                service: service,
                pickFile: () async => (
                  name: 'mitarbeitende.csv',
                  bytes: Uint8List.fromList([65]),
                ),
                saveFile: (file) async => saved.add(file),
              ),
            ),
          ),
        );
        await tester.tap(find.text('Datei auswählen'));
        await tester.pumpAndSettle();

        await searchAndSelect(tester, insuranceColumn, 'Nicht zuordnen');
        await tester.tap(find.text('Importieren'));
        await tester.pumpAndSettle();
        expect(service.runs, 1);
        // The server suggests a column again unless it is told the field was
        // left out, so the wizard sends an empty column.
        expect(service.lastMapping, containsPair('insuranceNumber', ''));
        expect(find.text('12 Mitarbeitende importiert.'), findsOneWidget);
        expect(
          find.textContaining('Einladungen konnten nicht'),
          findsOneWidget,
        );
        expect(find.text('Erika Muster'), findsOneWidget);
        expect(
          find.text('E-Mail · Gesendet\nSMS · Fehlgeschlagen'),
          findsOneWidget,
        );

        final export = find.text('Linkliste herunterladen');
        await tester.ensureVisible(export);
        await tester.tap(export);
        await tester.pumpAndSettle();
        expect(saved, hasLength(1));
        final csv = utf8.decode(saved.single.bytes);
        expect(csv, contains('petra@example.invalid'));
        expect(csv, contains('tok-einmal'));
        expect(csv, contains('passwort-festlegen'));
        expect(csv, isNot(contains('erika@example.invalid')));
        expect(tester.takeException(), isNull);
      },
    );
  }

  testWidgets('offers the sheets of a workbook and reads the chosen one', (
    tester,
  ) async {
    final service = FakeImportService(
      preview: ImportPreview.fromJson({
        'kind': 'clients',
        'columns': ['Nachname'],
        'sheets': ['Kunden', 'Mitarbeiterinnen', 'Hinweise'],
        'sheet': 'Kunden',
        'totalRows': 20,
      }),
      result: const ImportResult(
        imported: 20,
        accounts: 0,
        errors: [],
        invitationLinks: [],
      ),
    );
    tester.view.physicalSize = const Size(320, 900);
    tester.view.devicePixelRatio = 1;
    addTearDown(tester.view.reset);

    await tester.pumpWidget(
      MaterialApp(
        theme: buildNahbarTheme(),
        home: Scaffold(
          body: ImportWizard(
            kind: ImportKind.clients,
            service: service,
            pickFile: () async =>
                (name: 'testdaten.xlsx', bytes: Uint8List.fromList([80, 75])),
            saveFile: (_) async {},
          ),
        ),
      ),
    );
    await tester.tap(find.text('Datei auswählen'));
    await tester.pumpAndSettle();
    expect(service.lastSheet, isNull);

    final sheetField = find.descendant(
      of: find.widgetWithText(SearchSelect<String>, 'Blatt der Arbeitsmappe'),
      matching: find.byType(TextField),
    );
    await searchAndSelect(tester, sheetField, 'Mitarbeiterinnen');
    expect(service.lastSheet, 'Mitarbeiterinnen');

    service.preview = ImportPreview.fromJson({
      'kind': 'clients',
      'columns': ['Nachname'],
    });
    await tester.tap(find.text('Andere Datei'));
    await tester.pumpAndSettle();
    expect(find.text('Blatt der Arbeitsmappe'), findsNothing);
    expect(service.lastSheet, isNull);
    expect(tester.takeException(), isNull);
  });
}
