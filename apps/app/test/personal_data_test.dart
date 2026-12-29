import 'dart:typed_data';

import 'package:dio/dio.dart';
import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/api_client.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/download.dart';
import 'package:nahbar/models.dart';
import 'package:nahbar/screens/chat_privacy.dart';
import 'package:nahbar/screens/personal_data.dart';
import 'package:nahbar/theme.dart';

import 'support/me.dart';

typedef _Handler = Object? Function(RequestOptions request);

final _requests = <RequestOptions>[];

AppState _live(
  Map<String, _Handler> routes, {
  String role = 'office',
  List<Download>? saved,
}) {
  _requests.clear();
  final dio = Dio();
  final client = ApiClient(dio: dio, baseUrl: 'http://localhost:8080/api/v1');
  dio.interceptors.add(
    InterceptorsWrapper(
      onRequest: (request, handler) {
        _requests.add(request);
        final data = switch ('${request.method} ${request.path}') {
          'POST /auth/login' => {'token': 'token'},
          'GET /me' => {
            'id': 'user',
            'name': 'Sabine Weber',
            'email': 'office@matthias.de',
            ...meAccess(role),
            'tenantId': 'tenant',
            'tenantName': 'Testbetrieb',
            'team': '',
          },
          'GET /schedule' => {'assignments': []},
          final key => routes[key]?.call(request) ?? {'items': []},
        };
        handler.resolve(
          data is Response
              ? data
              : Response(requestOptions: request, data: data),
        );
      },
    ),
  );
  return AppState(api: client, saver: (file) async => saved?.add(file));
}

Map<String, dynamic> _plan({
  String mode = 'archive',
  List<String> blockers = const [],
}) => {
  'kind': 'client',
  'id': 'c1',
  'name': 'Anna Becker',
  'mode': mode,
  'blockers': blockers,
  'careRecordsUntil': '2029-12-31',
  'billingRecordsUntil': '2036-12-31',
};

void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));

  Future<void> pump(
    WidgetTester tester,
    Widget child, {
    double width = 320,
  }) async {
    tester.view.physicalSize = Size(width, 800);
    tester.view.devicePixelRatio = 1;
    addTearDown(tester.view.reset);
    await tester.pumpWidget(
      MaterialApp(
        theme: buildNahbarTheme(),
        home: Scaffold(body: child),
      ),
    );
    await tester.runAsync(
      () => Future<void>.delayed(const Duration(milliseconds: 50)),
    );
    await tester.pumpAndSettle();
  }

  Future<void> settle(WidgetTester tester) async {
    await tester.runAsync(
      () => Future<void>.delayed(const Duration(milliseconds: 50)),
    );
    await tester.pumpAndSettle();
  }

  FilledButton action(WidgetTester tester, String label) =>
      tester.widget<FilledButton>(find.widgetWithText(FilledButton, label));

  testWidgets('archiving needs the full name and shows the retention dates', (
    tester,
  ) async {
    final state = _live({
      'GET /clients/c1/erasure': (_) => _plan(),
      'POST /clients/c1/erasure': (_) => {
        'steps': ['erase_archive'],
      },
    });
    addTearDown(state.dispose);
    await tester.runAsync(() => state.connect('office@matthias.de', 'x'));
    bool? result;
    await pump(
      tester,
      Builder(
        builder: (context) => TextButton(
          onPressed: () async => result = await showErasureDialog(
            context,
            kind: PersonKind.client,
            id: 'c1',
            state: state,
          ),
          child: const Text('öffnen'),
        ),
      ),
    );
    await tester.tap(find.text('öffnen'));
    await settle(tester);

    expect(find.text('Kunde archivieren'), findsOneWidget);
    expect(find.text('31.12.2029'), findsOneWidget);
    expect(find.text('31.12.2036'), findsOneWidget);
    expect(action(tester, 'Archivieren').onPressed, isNull);

    await tester.enterText(
      find.byKey(const ValueKey('erasure-confirm')),
      'Anna',
    );
    await tester.pump();
    expect(action(tester, 'Archivieren').onPressed, isNull);

    await tester.enterText(
      find.byKey(const ValueKey('erasure-confirm')),
      'Anna  Becker ',
    );
    await tester.pump();
    await tester.tap(find.text('Archivieren'));
    await settle(tester);

    final post = _requests.singleWhere(
      (r) => r.method == 'POST' && r.path.endsWith('/erasure'),
    );
    expect(post.data, {'confirmName': 'Anna  Becker '});
    expect(result, isTrue);
    expect(tester.takeException(), isNull);
  });

  testWidgets('open planning blocks the erasure', (tester) async {
    final state = _live({
      'GET /employees/e1/erasure': (_) =>
          _plan(mode: 'delete', blockers: ['planned_visits']),
    });
    addTearDown(state.dispose);
    await tester.runAsync(() => state.connect('office@matthias.de', 'x'));
    await pump(
      tester,
      ErasureDialog(kind: PersonKind.employee, id: 'e1', state: state),
    );

    expect(find.text('Mitarbeiter:in endgültig löschen'), findsOneWidget);
    expect(find.textContaining('geplante Einsätze'), findsOneWidget);
    expect(find.byKey(const ValueKey('erasure-confirm')), findsNothing);
    expect(action(tester, 'Endgültig löschen').onPressed, isNull);
    expect(tester.takeException(), isNull);
  });

  testWidgets('the archive offers the data access export', (tester) async {
    final saved = <Download>[];
    final state = _live({
      'GET /clients': (request) => request.queryParameters['archived'] == 'true'
          ? {
              'items': [
                {
                  'id': 'c9',
                  'firstName': 'Otto',
                  'lastName': 'Alt',
                  'birthDate': '1930-01-01',
                  'status': 'ended',
                  'startDate': '2020-01-01',
                  'contacts': [],
                },
              ],
            }
          : {'items': []},
      'GET /clients/c9/export': (request) => Response(
        requestOptions: request,
        data: Uint8List.fromList([0x50, 0x4b, 3, 4]),
        headers: Headers.fromMap({
          'content-type': ['application/zip'],
          'content-disposition': ['attachment; filename="auskunft.zip"'],
        }),
      ),
    }, saved: saved);
    addTearDown(state.dispose);
    await tester.runAsync(() => state.connect('office@matthias.de', 'x'));
    await pump(tester, ArchiveDialog(kind: PersonKind.client, state: state));

    expect(find.text('Otto Alt'), findsOneWidget);
    await tester.tap(find.byTooltip('Datenauskunft (ZIP)'));
    await settle(tester);
    expect(saved.single.name, 'auskunft.zip');
    expect(tester.takeException(), isNull);
  });

  testWidgets('retention periods keep billing records at least eight years', (
    tester,
  ) async {
    final state = _live({
      'GET /tenant': (_) => {
        'careRecordRetentionYears': 3,
        'billingRecordRetentionYears': 8,
      },
      'PUT /tenant/retention': (request) => {
        'careRecordRetentionYears':
            (request.data as Map)['careRecordRetentionYears'],
        'billingRecordRetentionYears':
            (request.data as Map)['billingRecordRetentionYears'],
      },
    });
    addTearDown(state.dispose);
    await tester.runAsync(() => state.connect('office@matthias.de', 'x'));
    await pump(
      tester,
      SingleChildScrollView(child: RetentionCard(state: state)),
    );

    expect(find.text('3'), findsOneWidget);
    await tester.enterText(
      find.byKey(const ValueKey('retention-billing')),
      '7',
    );
    await tester.tap(find.text('Speichern'));
    await settle(tester);
    expect(find.text('Mindestens 8, höchstens 30 Jahre.'), findsOneWidget);
    expect(_requests.where((r) => r.method == 'PUT'), isEmpty);

    await tester.enterText(find.byKey(const ValueKey('retention-care')), '5');
    await tester.enterText(
      find.byKey(const ValueKey('retention-billing')),
      '12',
    );
    await tester.tap(find.text('Speichern'));
    await settle(tester);
    expect(_requests.singleWhere((r) => r.method == 'PUT').data, {
      'careRecordRetentionYears': 5,
      'billingRecordRetentionYears': 12,
    });
    expect(state.retention, (careYears: 5, billingYears: 12));
    expect(tester.takeException(), isNull);
  });

  testWidgets('a PDL sees the periods but cannot change them', (tester) async {
    final state = _live({}, role: 'pdl');
    addTearDown(state.dispose);
    await tester.runAsync(() => state.connect('office@matthias.de', 'x'));
    await pump(
      tester,
      SingleChildScrollView(child: RetentionCard(state: state)),
    );
    expect(find.text('Speichern'), findsNothing);
  });

  testWidgets('chat messages are kept until a period is set', (tester) async {
    final state = _live({
      'GET /tenant': (_) => {'chatRetentionMonths': 12},
      'PUT /tenant/retention/chat': (request) => {
        'chatRetentionMonths': (request.data as Map)['months'],
      },
    });
    addTearDown(state.dispose);
    await tester.runAsync(() => state.connect('office@matthias.de', 'x'));
    await pump(
      tester,
      SingleChildScrollView(child: ChatRetentionCard(state: state)),
    );
    final months = find.byKey(const ValueKey('chat-retention'));
    expect(find.text('12'), findsOneWidget);

    await tester.enterText(months, '361');
    await tester.tap(find.text('Speichern'));
    await settle(tester);
    expect(find.text('1 bis 360 Monate, oder leer.'), findsOneWidget);
    expect(_requests.where((r) => r.method == 'PUT'), isEmpty);

    await tester.enterText(months, '');
    await tester.tap(find.text('Speichern'));
    await settle(tester);
    expect(_requests.singleWhere((r) => r.method == 'PUT').data, {
      'months': null,
    });
    expect(tester.takeException(), isNull);
  });

  for (final width in [320.0, 1280.0]) {
    testWidgets('the chat search wants a reason and deletes a hit at '
        '${width.toInt()} px', (tester) async {
      final state = _live({
        'POST /privacy/chat/search': (_) => {
          'total': 201,
          'items': [
            {
              'id': 'm1',
              'roomId': 'r1',
              'roomName': 'Dienstag',
              'roomArchived': false,
              'at': '2026-12-01T09:00:00Z',
              'author': {'id': 'u1', 'name': 'Nicole Kurz'},
              'text': 'Frau Meier ist heute gestürzt',
            },
          ],
        },
        'POST /privacy/chat/messages/m1/delete': (_) => <String, dynamic>{},
      });
      addTearDown(state.dispose);
      await tester.runAsync(() => state.connect('office@matthias.de', 'x'));
      await pump(
        tester,
        SingleChildScrollView(
          child: ChatPrivacySearchCard(state: state, initialQuery: 'Meier'),
        ),
        width: width,
      );
      Future<void> search(String reason) async {
        await tester.enterText(
          find.byKey(const ValueKey('chat-search-reason')),
          reason,
        );
        await tester.tap(find.text('Suchen'));
        await settle(tester);
      }

      await search('');
      expect(find.text('Bitte den Anlass angeben.'), findsOneWidget);
      await search('Frau meier bittet um Löschung');
      expect(
        find.text('Der Anlass darf den Suchbegriff nicht enthalten.'),
        findsOneWidget,
      );
      expect(_requests.where((r) => r.path.contains('privacy')), isEmpty);

      await search('Löschersuchen');
      expect(find.text('Frau Meier ist heute gestürzt'), findsOneWidget);
      expect(find.textContaining('201 Treffer'), findsOneWidget);

      await tester.ensureVisible(find.text('Löschen'));
      await tester.tap(find.text('Löschen'));
      await settle(tester);
      await tester.tap(find.text('Nachricht löschen'));
      await settle(tester);
      expect(_requests.singleWhere((r) => r.path.endsWith('/delete')).data, {
        'reason': 'Löschersuchen',
      });
      expect(find.text('Frau Meier ist heute gestürzt'), findsNothing);
      expect(tester.takeException(), isNull);
    });
  }
}
