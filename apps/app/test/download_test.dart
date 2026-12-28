import 'dart:convert';
import 'dart:typed_data';

import 'package:dio/dio.dart';
import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/api_client.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/download.dart';
import 'package:nahbar/screens/invoices.dart';
import 'package:nahbar/screens/travel.dart';
import 'package:nahbar/theme.dart';

import 'support/me.dart';

class _Call {
  _Call(this.method, this.path, this.query, this.auth, this.responseType);
  final String method;
  final String path;
  final Map<String, dynamic> query;
  final String? auth;
  final ResponseType? responseType;
}

/// A connected state whose API serves [files] by path and records the calls
/// the app made, plus the files handed to the platform saver.
({AppState state, List<_Call> calls, List<Download> saved}) liveDownloads(
  Map<String, Response<dynamic> Function(RequestOptions)> files, {
  String role = 'office',
  List<Map<String, dynamic>> statements = const [],
  FileSaver? saver,
}) {
  final calls = <_Call>[];
  final saved = <Download>[];
  final dio = Dio();
  final client = ApiClient(dio: dio, baseUrl: 'http://localhost:8080/api/v1');
  dio.interceptors.add(
    InterceptorsWrapper(
      onRequest: (request, handler) {
        Response<dynamic> ok(dynamic data) =>
            Response(requestOptions: request, data: data);
        switch (request.path) {
          case '/auth/login':
            return handler.resolve(ok({'token': 'token'}));
          case '/me':
            return handler.resolve(
              ok({
                'id': 'user',
                'name': 'Sabine Weber',
                'email': 'demo@matthias.de',
                ...meAccess(role),
                'tenantId': 'tenant',
                'tenantName': 'Testbetrieb',
                'team': '',
              }),
            );
          case '/schedule':
            return handler.resolve(ok({'assignments': []}));
          case '/travel-statements':
            return handler.resolve(ok({'items': statements}));
        }
        final file = files[request.path];
        if (file == null) return handler.resolve(ok({'items': []}));
        calls.add(
          _Call(
            request.method,
            request.path,
            request.queryParameters,
            request.headers['Authorization'] as String?,
            request.responseType,
          ),
        );
        handler.resolve(file(request));
      },
    ),
  );
  final state = AppState(
    api: client,
    saver: saver ?? (file) async => saved.add(file),
  );
  return (state: state, calls: calls, saved: saved);
}

Response<dynamic> Function(RequestOptions) file(
  String body, {
  String type = 'application/pdf',
  String? disposition,
}) =>
    (request) => Response(
      requestOptions: request,
      data: Uint8List.fromList(utf8.encode(body)),
      headers: Headers.fromMap({
        'content-type': [type],
        'content-disposition': ?disposition == null ? null : [disposition],
      }),
    );

Response<dynamic> Function(RequestOptions) refused(int status, String error) =>
    (request) => throw DioException(
      requestOptions: request,
      response: Response(
        requestOptions: request,
        statusCode: status,
        data: Uint8List.fromList(
          utf8.encode(jsonEncode({'error': error, 'message': error})),
        ),
      ),
    );

void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));

  // Story: fahrtkosten: Download in der App
  test('a download sends the JWT and hands the file to the saver', () async {
    final live = liveDownloads({
      '/invoices/i1/pdf': file(
        '%PDF-1.4',
        disposition: 'attachment; filename="rechnung_2026-0001.pdf"',
      ),
    });
    addTearDown(live.state.dispose);
    await live.state.connect('office@matthias.de', 'pw');

    await live.state.download('/invoices/i1/pdf');

    expect(live.calls.single.auth, 'Bearer token');
    expect(live.calls.single.responseType, ResponseType.bytes);
    final saved = live.saved.single;
    expect(saved.name, 'rechnung_2026-0001.pdf');
    expect(saved.mimeType, 'application/pdf');
    expect(utf8.decode(saved.bytes), '%PDF-1.4');
  });

  test('without a filename the last path segment names the file', () async {
    final live = liveDownloads({
      '/travel-statements/export.csv': file('a;b', type: 'text/csv'),
    });
    addTearDown(live.state.dispose);
    await live.state.connect('office@matthias.de', 'pw');

    await live.state.download(
      '/travel-statements/export.csv',
      query: {'month': '2026-10'},
    );

    expect(live.calls.single.query, {'month': '2026-10'});
    expect(live.saved.single.name, 'export.csv');
  });

  // Story: fahrtkosten: Download in der App
  test('a refusal surfaces the server message and saves nothing', () async {
    final live = liveDownloads({
      '/travel-statements/s1/export.pdf': refused(
        409,
        'only approved statements can be exported',
      ),
    });
    addTearDown(live.state.dispose);
    await live.state.connect('office@matthias.de', 'pw');

    await expectLater(
      live.state.download('/travel-statements/s1/export.pdf'),
      throwsA(
        isA<ApiError>()
            .having((e) => e.status, 'status', 409)
            .having(
              (e) => e.message,
              'message',
              'only approved statements can be exported',
            ),
      ),
    );
    expect(live.saved, isEmpty);
  });

  test('a saver failure is reported in German', () async {
    final live = liveDownloads({
      '/invoices/i1/pdf': file('x'),
    }, saver: (_) async => throw Exception('disk full'));
    addTearDown(live.state.dispose);
    await live.state.connect('office@matthias.de', 'pw');

    await expectLater(
      live.state.download('/invoices/i1/pdf'),
      throwsA(
        isA<ApiError>().having(
          (e) => e.message,
          'message',
          'Die Datei konnte nicht gespeichert werden.',
        ),
      ),
    );
  });

  test('the demo has no API to download from', () async {
    final demo = AppState(
      api: ApiClient(dio: Dio(), baseUrl: 'http://localhost:8080/api/v1'),
    );
    addTearDown(demo.dispose);

    await expectLater(
      demo.download('/invoices/i1/pdf'),
      throwsA(
        isA<ApiError>().having(
          (e) => e.message,
          'message',
          contains('verbundener API'),
        ),
      ),
    );
  });

  group('travel page', () {
    Future<void> pumpTravel(WidgetTester tester, AppState state) async {
      tester.view.physicalSize = const Size(320, 900);
      tester.view.devicePixelRatio = 1;
      addTearDown(tester.view.reset);
      await tester.pumpWidget(
        MaterialApp(
          theme: buildNahbarTheme(),
          home: Scaffold(body: TravelPage(state: state)),
        ),
      );
    }

    Map<String, dynamic> statement(String status) => {
      'id': 's1',
      'employeeId': 'e1',
      'employeeName': 'Sabine Vogt',
      'periodStart': '2026-10-01',
      'periodEnd': '2026-10-31',
      'totalKm': 8.0,
      'totalCents': 240,
      'status': status,
      'note': '',
    };

    testWidgets('Lohnexport downloads the payroll csv of the shown month', (
      tester,
    ) async {
      final live = liveDownloads({
        '/travel-statements/export.csv': file('x', type: 'text/csv'),
      });
      addTearDown(live.state.dispose);
      await tester.runAsync(
        () => live.state.connect('office@matthias.de', 'pw'),
      );
      await pumpTravel(tester, live.state);

      await tester.tap(find.text('Lohnexport'));
      await tester.pumpAndSettle();

      final now = DateTime.now();
      final month = '${now.year}-${now.month.toString().padLeft(2, '0')}';
      expect(live.calls.single.query, {'month': month});
      expect(live.saved.single.mimeType, 'text/csv');
      expect(tester.takeException(), isNull);
    });

    testWidgets('field staff do not see Lohnexport', (tester) async {
      final live = liveDownloads({}, role: 'field');
      addTearDown(live.state.dispose);
      await tester.runAsync(
        () => live.state.connect('field@matthias.de', 'pw'),
      );
      await pumpTravel(tester, live.state);

      expect(find.text('Lohnexport'), findsNothing);
    });

    testWidgets('an approved statement offers PDF and CSV', (tester) async {
      final live = liveDownloads(
        {
          '/travel-statements/s1/export.pdf': file('%PDF'),
          '/travel-statements/s1/export.csv': file('x', type: 'text/csv'),
        },
        statements: [statement('approved')],
      );
      addTearDown(live.state.dispose);
      await tester.runAsync(
        () => live.state.connect('office@matthias.de', 'pw'),
      );
      await pumpTravel(tester, live.state);

      await tester.ensureVisible(find.text('PDF'));
      await tester.pumpAndSettle();
      await tester.tap(find.text('PDF'));
      await tester.pumpAndSettle();
      await tester.ensureVisible(find.text('CSV'));
      await tester.pumpAndSettle();
      await tester.tap(find.text('CSV'));
      await tester.pumpAndSettle();

      expect(live.saved.map((f) => f.mimeType), [
        'application/pdf',
        'text/csv',
      ]);
    });

    testWidgets('a draft statement cannot be exported yet', (tester) async {
      final live = liveDownloads({}, statements: [statement('draft')]);
      addTearDown(live.state.dispose);
      await tester.runAsync(
        () => live.state.connect('office@matthias.de', 'pw'),
      );
      await pumpTravel(tester, live.state);

      expect(find.text('PDF'), findsNothing);
      expect(find.text('CSV'), findsNothing);
    });

    testWidgets('a refused export is shown as a message', (tester) async {
      final live = liveDownloads({
        '/travel-statements/export.csv': refused(403, 'not allowed'),
      });
      addTearDown(live.state.dispose);
      await tester.runAsync(
        () => live.state.connect('office@matthias.de', 'pw'),
      );
      await pumpTravel(tester, live.state);

      await tester.tap(find.text('Lohnexport'));
      await tester.pumpAndSettle();

      expect(find.textContaining('nicht berechtigt'), findsOneWidget);
    });
  });

  testWidgets(
    'the invoice PDF button explains that it needs the API in the demo',
    (tester) async {
      tester.view.physicalSize = const Size(1200, 900);
      tester.view.devicePixelRatio = 1;
      addTearDown(tester.view.reset);
      appState.openDemo();
      await tester.pumpWidget(
        MaterialApp(
          theme: buildNahbarTheme(),
          home: const Scaffold(body: InvoicesPage()),
        ),
      );

      await tester.tap(find.byTooltip('Rechnung als PDF laden').first);
      await tester.pump();

      expect(find.textContaining('verbundener API'), findsOneWidget);
    },
  );
}
