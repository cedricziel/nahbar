import 'dart:typed_data';

import 'package:dio/dio.dart';
import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/api_client.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/download.dart';
import 'package:nahbar/screens/client_documents.dart';
import 'package:nahbar/theme.dart';

import 'support/me.dart';

void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));

  Map<String, dynamic> document(String id, String kind, String filename) => {
    'id': id,
    'clientId': 'c1',
    'kind': kind,
    'contentType': 'application/pdf',
    'filename': filename,
    'sizeBytes': 2048,
    'createdAt': '2026-12-01T10:00:00Z',
  };

  testWidgets('office lists, uploads and downloads contract documents', (
    tester,
  ) async {
    final documents = [document('d1', 'betreuungsvertrag', 'Vertrag Anna.pdf')];
    final uploads = <RequestOptions>[];
    final saved = <Download>[];
    final dio = Dio();
    dio.interceptors.add(
      InterceptorsWrapper(
        onRequest: (request, handler) {
          Response<dynamic> ok(dynamic data, {Headers? headers}) =>
              Response(requestOptions: request, data: data, headers: headers);
          final path = request.uri.path.replaceFirst('/api/v1', '');
          if (path == '/clients/c1/documents' && request.method == 'POST') {
            uploads.add(request);
            final created = document('d2', 'vollmacht', 'vollmacht.pdf');
            documents.add(created);
            return handler.resolve(ok(created));
          }
          handler.resolve(switch (path) {
            '/auth/login' => ok({'token': 'token'}),
            '/me' => ok({
              'id': 'user',
              'name': 'Büro',
              'email': 'buero@example.de',
              ...meAccess('office'),
              'tenantId': 'tenant',
              'tenantName': 'Testbetrieb',
              'team': '',
            }),
            '/clients/c1/documents' => ok({
              'items': [...documents],
            }),
            '/clients/c1/documents/d1' => ok(
              Uint8List.fromList('%PDF-1.7'.codeUnits),
              headers: Headers.fromMap({
                'content-type': ['application/pdf'],
                'content-disposition': [
                  'attachment; filename="Vertrag Anna.pdf"',
                ],
              }),
            ),
            _ => ok({'items': []}),
          });
        },
      ),
    );
    final state = AppState(
      api: ApiClient(dio: dio, baseUrl: 'http://localhost:8080/api/v1'),
      saver: (file) async => saved.add(file),
    );
    addTearDown(state.dispose);
    await tester.runAsync(() => state.connect('buero@example.de', 'x'));

    tester.view.physicalSize = const Size(320, 900);
    tester.view.devicePixelRatio = 1;
    addTearDown(tester.view.reset);
    await tester.pumpWidget(
      MaterialApp(
        theme: buildNahbarTheme(),
        home: Scaffold(
          body: SingleChildScrollView(
            child: ClientDocumentsCard(
              clientId: 'c1',
              state: state,
              pickDocument: () async => (
                name: 'vollmacht.pdf',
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

    expect(find.text('Vertragsdokumente'), findsOneWidget);
    expect(find.text('Betreuungsvertrag'), findsOneWidget);
    expect(find.textContaining('Vertrag Anna.pdf'), findsOneWidget);
    expect(tester.takeException(), isNull);

    await tester.tap(find.textContaining('Vertrag Anna.pdf'));
    await tester.runAsync(
      () => Future<void>.delayed(const Duration(milliseconds: 50)),
    );
    await tester.pumpAndSettle();
    expect(saved.single.name, 'Vertrag Anna.pdf');

    await tester.tap(find.text('Hochladen'));
    await tester.pumpAndSettle();
    await tester.tap(find.text('Betreuungsvertrag').last);
    await tester.pumpAndSettle();
    await tester.tap(find.text('Vollmacht').last);
    await tester.pumpAndSettle();
    await tester.tap(find.text('Datei auswählen'));
    await tester.runAsync(
      () => Future<void>.delayed(const Duration(milliseconds: 100)),
    );
    await tester.pumpAndSettle();

    expect(uploads.single.queryParameters['kind'], 'vollmacht');
    expect(uploads.single.data, isA<FormData>());
    expect(find.text('Vollmacht'), findsOneWidget);
    expect(find.textContaining('vollmacht.pdf'), findsOneWidget);
    expect(tester.takeException(), isNull);
  });
}
