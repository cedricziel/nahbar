import 'dart:typed_data';

import 'package:dio/dio.dart';
import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/api_client.dart';
import 'package:nahbar/api_mapping.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/employee_document_model.dart';
import 'package:nahbar/models.dart';
import 'package:nahbar/screens/employee_documents.dart';
import 'package:nahbar/theme.dart';

import 'support/me.dart';
import 'support/search_select.dart';

const _sizes = [Size(320, 1400), Size(1280, 1000)];

Map<String, dynamic> _document(
  String id,
  String kind,
  String checkedOn, {
  String? dueOn,
  bool current = true,
  bool seenOnly = false,
  String? filename = 'datei.pdf',
}) => {
  'id': id,
  'employeeId': 'petra',
  'kind': kind,
  'checkedOn': checkedOn,
  'validUntil': null,
  'dueOn': dueOn,
  'current': current,
  'hasFile': filename != null,
  'seenOnly': seenOnly,
  'filename': ?filename,
  'sizeBytes': 2048,
  'note': '',
  'createdAt': '2026-12-01T10:00:00Z',
};

void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));

  late List<Map<String, dynamic>> documents;
  late List<RequestOptions> posts;
  late List<String> deletes;

  Future<AppState> signedIn(WidgetTester tester, String role) async {
    final dio = Dio();
    dio.interceptors.add(
      InterceptorsWrapper(
        onRequest: (request, handler) {
          Response<dynamic> ok(dynamic data) =>
              Response(requestOptions: request, data: data);
          final path = request.uri.path.replaceFirst('/api/v1', '');
          if (path == '/employees/petra/documents' &&
              request.method == 'POST') {
            posts.add(request);
            return handler.resolve(ok(documents.last));
          }
          if (request.method == 'DELETE') {
            deletes.add(path);
            return handler.resolve(ok(null));
          }
          handler.resolve(switch (path) {
            '/auth/login' => ok({'token': 'token'}),
            '/me' => ok({
              'id': 'user',
              'name': 'Büro',
              'email': 'buero@example.de',
              ...meAccess(role),
              'tenantId': 'tenant',
              'tenantName': 'Testbetrieb',
              'team': '',
            }),
            '/employees/petra/documents' => ok({
              'items': [...documents],
            }),
            _ => ok({'items': []}),
          });
        },
      ),
    );
    final state = AppState(
      api: ApiClient(dio: dio, baseUrl: 'http://localhost:8080/api/v1'),
    );
    addTearDown(state.dispose);
    await tester.runAsync(() => state.connect('buero@example.de', 'x'));
    return state;
  }

  Employee petra({bool basic = false, List<String> missing = const []}) =>
      employeeFromJson({
        'id': 'petra',
        'firstName': 'Petra',
        'lastName': 'Muster',
        'team': 'A',
        'employmentType': 'part_time',
        'weeklyHours': 20,
        'qualifications': [
          if (basic) {'name': basicQualification},
        ],
        'missingProofs': missing,
      });

  Future<void> pumpSection(
    WidgetTester tester,
    AppState state,
    Employee employee,
    Size size,
  ) async {
    tester.view.physicalSize = size;
    tester.view.devicePixelRatio = 1;
    addTearDown(tester.view.reset);
    await tester.pumpWidget(
      MaterialApp(
        theme: buildNahbarTheme(),
        home: Scaffold(
          body: SingleChildScrollView(
            child: EmployeeDocumentsSection(
              employee: employee,
              state: state,
              pickDocument: () async => (
                name: 'fuehrerschein.pdf',
                bytes: Uint8List.fromList('%PDF-1.7'.codeUnits),
              ),
            ),
          ),
        ),
      ),
    );
    await tester.runAsync(
      () => Future<void>.delayed(const Duration(milliseconds: 50)),
    );
    await tester.pumpAndSettle();
  }

  Future<void> settle(WidgetTester tester) async {
    await tester.runAsync(
      () => Future<void>.delayed(const Duration(milliseconds: 100)),
    );
    await tester.pumpAndSettle();
  }

  setUp(() {
    documents = [];
    posts = [];
    deletes = [];
  });

  test('a reminder names kind and date, and marks an overdue one', () {
    final soon = DocumentReminder(
      kind: 'fuehrerschein',
      dueOn: DateTime(2028, 3, 1),
      daysLeft: 45,
    );
    final late = DocumentReminder(
      kind: 'erste_hilfe',
      dueOn: DateTime(2026, 11, 30),
      daysLeft: -10,
    );
    expect(soon.label, 'Führerschein: Wiedervorlage 01.03.2028');
    expect(late.label, 'Erste Hilfe: Wiedervorlage 30.11.2026 überfällig');
    expect(late.overdue, isTrue);
    expect(soon.overdue, isFalse);
  });

  for (final size in _sizes) {
    final at = '${size.width.toInt()} px';

    // Story: mitarbeiter-dokumente: Berufsurkunde nur mit Basisqualifikation
    testWidgets('the professional certificate is offered only with the basic '
        'qualification at $at', (tester) async {
      final state = await signedIn(tester, 'office');
      for (final (basic, offered) in [(false, false), (true, true)]) {
        await pumpSection(tester, state, petra(basic: basic), size);
        await tester.tap(find.text('Ablegen'));
        await tester.pumpAndSettle();
        await tester.tap(find.widgetWithText(TextField, 'Art'));
        await tester.pumpAndSettle();
        expect(
          find.widgetWithText(MenuItemButton, 'Führerschein'),
          findsOneWidget,
        );
        expect(
          find.widgetWithText(
            MenuItemButton,
            'Berufsurkunde oder Fortbildungsnachweis',
          ),
          offered ? findsOneWidget : findsNothing,
        );
        await tester.tap(find.widgetWithText(MenuItemButton, 'Führerschein'));
        await tester.pumpAndSettle();
        await tester.tap(find.text('Abbrechen').last);
        await tester.pumpAndSettle();
      }
      expect(tester.takeException(), isNull);
    });

    testWidgets('the office files a licence with a file at $at', (
      tester,
    ) async {
      final state = await signedIn(tester, 'office');
      await pumpSection(tester, state, petra(), size);
      expect(find.text('Noch keine Dokumente abgelegt.'), findsOneWidget);

      documents = [
        _document('d1', 'fuehrerschein', '2026-03-01', dueOn: '2028-03-01'),
      ];
      await tester.tap(find.text('Ablegen'));
      await tester.pumpAndSettle();
      // Without a file the form refuses to save.
      await tester.tap(find.widgetWithText(FilledButton, 'Ablegen'));
      await tester.pumpAndSettle();
      expect(find.text('Wähle eine Datei (PDF, JPEG oder PNG).'), findsOne);
      expect(posts, isEmpty);

      await tester.tap(find.text('Datei auswählen'));
      await tester.pumpAndSettle();
      await tester.tap(find.widgetWithText(FilledButton, 'Ablegen'));
      await settle(tester);

      expect(posts, hasLength(1));
      expect(posts.single.data, isA<FormData>());
      final fields = {
        for (final f in (posts.single.data as FormData).fields) f.key: f.value,
      };
      expect(fields['kind'], 'fuehrerschein');
      expect(posts.single.queryParameters, isEmpty);
      expect(find.text('Führerschein'), findsOneWidget);
      expect(find.textContaining('Wiedervorlage 01.03.2028'), findsOneWidget);
      expect(find.textContaining('datei.pdf'), findsOneWidget);
      expect(tester.takeException(), isNull);
    });

    // Story: mitarbeiter-dokumente: Führungszeugnis als Datei ablegen
    testWidgets('a police certificate is filed as a file at $at', (
      tester,
    ) async {
      final state = await signedIn(tester, 'office');
      await pumpSection(tester, state, petra(), size);
      documents = [
        _document(
          'd2',
          'fuehrungszeugnis',
          '2026-01-10',
          dueOn: '2028-01-10',
          filename: 'fuehrungszeugnis.pdf',
        ),
      ];
      await tester.tap(find.text('Ablegen'));
      await tester.pumpAndSettle();
      await searchAndSelect(
        tester,
        find.widgetWithText(TextField, 'Art'),
        'Führungszeugnis',
      );
      await tester.tap(find.text('Datei auswählen'));
      await tester.pumpAndSettle();
      await tester.tap(find.widgetWithText(FilledButton, 'Ablegen'));
      await settle(tester);

      expect(posts, hasLength(1));
      expect(posts.single.data, isA<FormData>());
      final fields = {
        for (final f in (posts.single.data as FormData).fields) f.key: f.value,
      };
      expect(fields['kind'], 'fuehrungszeugnis');
      expect(find.text('Führungszeugnis'), findsOneWidget);
      expect(find.textContaining('Wiedervorlage 10.01.2028'), findsOneWidget);
      expect(find.textContaining('fuehrungszeugnis.pdf'), findsOneWidget);
      expect(tester.takeException(), isNull);
    });

    // Story: mitarbeiter-dokumente: Führungszeugnis ohne Datei
    testWidgets('the dialog offers no "nur eingesehen" and asks for a file at '
        '$at', (tester) async {
      final state = await signedIn(tester, 'office');
      await pumpSection(tester, state, petra(), size);
      await tester.tap(find.text('Ablegen'));
      await tester.pumpAndSettle();
      await searchAndSelect(
        tester,
        find.widgetWithText(TextField, 'Art'),
        'Führungszeugnis',
      );
      expect(find.byType(SwitchListTile), findsNothing);
      expect(find.textContaining('nur eingesehen'), findsNothing);
      expect(find.text('Datei auswählen'), findsOneWidget);

      await tester.tap(find.widgetWithText(FilledButton, 'Ablegen'));
      await tester.pumpAndSettle();
      expect(find.text('Wähle eine Datei (PDF, JPEG oder PNG).'), findsOne);
      expect(posts, isEmpty);
      expect(tester.takeException(), isNull);
    });

    // Story: mitarbeiter-dokumente: Frühere Einsicht bleibt sichtbar
    // Story: mitarbeiter-dokumente: Einsicht vermerken
    // The change vollzeit-und-fuehrungszeugnis removes this scenario; the tag keeps the score until it is archived.
    testWidgets(
      'an earlier inspection stays listed beneath the new certificate '
      'at $at',
      (tester) async {
        documents = [
          _document(
            'seen',
            'fuehrungszeugnis',
            '2026-01-10',
            dueOn: '2028-01-10',
            filename: null,
            seenOnly: true,
          ),
        ];
        final state = await signedIn(tester, 'office');
        await pumpSection(tester, state, petra(), size);
        expect(
          find.text(
            'eingesehen am 10.01.2026 · Wiedervorlage 10.01.2028 · nur eingesehen',
          ),
          findsOneWidget,
        );
        expect(find.byIcon(Icons.visibility_outlined), findsOneWidget);

        documents = [
          _document(
            'file',
            'fuehrungszeugnis',
            '2026-12-01',
            dueOn: '2028-12-01',
            filename: 'neu.pdf',
          ),
          _document(
            'seen',
            'fuehrungszeugnis',
            '2026-01-10',
            dueOn: '2028-01-10',
            current: false,
            filename: null,
            seenOnly: true,
          ),
        ];
        await tester.tap(find.text('Ablegen'));
        await tester.pumpAndSettle();
        await searchAndSelect(
          tester,
          find.widgetWithText(TextField, 'Art'),
          'Führungszeugnis',
        );
        await tester.tap(find.text('Datei auswählen'));
        await tester.pumpAndSettle();
        await tester.tap(find.widgetWithText(FilledButton, 'Ablegen'));
        await settle(tester);

        expect(find.textContaining('Wiedervorlage 01.12.2028'), findsOneWidget);
        expect(find.textContaining('Wiedervorlage 10.01.2028'), findsNothing);
        expect(find.textContaining('eingesehen am 10.01.2026'), findsOneWidget);
        expect(find.text('maßgeblich'), findsOneWidget);
        expect(tester.takeException(), isNull);
      },
    );

    // Story: mitarbeiter-dokumente: Neuer Nachweis ersetzt den alten
    // Story: mitarbeiter-dokumente: Dokument löschen
    testWidgets('the newest document of a kind is marked and can be deleted at '
        '$at', (tester) async {
      documents = [
        _document('new', 'fuehrerschein', '2028-02-01', dueOn: '2030-02-01'),
        _document(
          'old',
          'fuehrerschein',
          '2026-03-01',
          dueOn: '2028-03-01',
          current: false,
        ),
      ];
      final state = await signedIn(tester, 'office');
      await pumpSection(tester, state, petra(), size);

      expect(find.text('maßgeblich'), findsOneWidget);
      expect(find.textContaining('Wiedervorlage 01.02.2030'), findsOneWidget);
      expect(find.textContaining('Wiedervorlage 01.03.2028'), findsNothing);

      await tester.tap(
        find.descendant(
          of: find.byKey(const Key('document-new')),
          matching: find.byIcon(Icons.delete_outline),
        ),
      );
      await tester.pumpAndSettle();
      await tester.tap(find.widgetWithText(FilledButton, 'Löschen'));
      await settle(tester);
      expect(deletes, ['/employees/petra/documents/new']);
      expect(tester.takeException(), isNull);
    });

    // Story: mitarbeiter-dokumente: Schwerbehinderung ohne Nachweis
    // Story: mitarbeiter-dokumente: Basisqualifikation ohne Urkunde
    testWidgets('a missing proof shows with its kind at $at', (tester) async {
      tester.view.physicalSize = size;
      tester.view.devicePixelRatio = 1;
      addTearDown(tester.view.reset);
      await tester.pumpWidget(
        MaterialApp(
          theme: buildNahbarTheme(),
          home: Scaffold(
            body: DocumentWarningChips(
              employee: petra(
                basic: true,
                missing: ['schwerbehindertennachweis', 'berufsurkunde'],
              ),
            ),
          ),
        ),
      );
      expect(
        find.text('Nachweis fehlt: Schwerbehindertennachweis'),
        findsOneWidget,
      );
      expect(
        find.text('Nachweis fehlt: Berufsurkunde oder Fortbildungsnachweis'),
        findsOneWidget,
      );
      expect(tester.takeException(), isNull);
    });
  }

  testWidgets(
    'a reader without personalakte.bearbeiten cannot file or delete',
    (tester) async {
      documents = [_document('d1', 'fuehrerschein', '2026-03-01')];
      final state = await signedIn(tester, 'pdl');
      await pumpSection(tester, state, petra(), _sizes.last);
      expect(find.text('Führerschein'), findsOneWidget);
      expect(find.text('Ablegen'), findsNothing);
      expect(find.byIcon(Icons.delete_outline), findsNothing);
      expect(find.byIcon(Icons.download_outlined), findsOneWidget);
    },
  );
}
