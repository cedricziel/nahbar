import 'package:dio/dio.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/api_client.dart';
import 'package:nahbar/api_mapping.dart';
import 'package:nahbar/app_state.dart';

void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));

  test('invoice mapping preserves server amounts and calendar dates', () {
    final invoice = invoiceFromJson({
      'id': 'invoice',
      'number': '',
      'clientName': 'Anna Müller',
      'payerName': '',
      'periodStart': '2026-10-01',
      'periodEnd': '2026-10-31',
      'status': 'draft',
      'totalCents': 5421,
      'lines': [
        {
          'description': 'Betreuung',
          'quantityMinutes': 90,
          'unitPriceCents': 3600,
          'amountCents': 5421,
        },
      ],
    });

    expect(invoice.periodStart, DateTime(2026, 10, 1));
    expect(invoice.totalCents, 5421);
    expect(invoice.lines.single.amountCents, 5421);
    expect(invoice.paidAt, isNull);
  });

  test('API keys carry their IP allow-list to and from the server', () async {
    Map<String, dynamic>? sent;
    final state = makeState((request) {
      if (request.path == '/api-keys' && request.method == 'POST') {
        sent = request.data as Map<String, dynamic>;
        return {'id': 'key', 'name': 'Claude', 'key': 'nk_test'};
      }
      return {
        'items': [
          {
            'id': 'key',
            'name': 'Claude',
            'createdAt': '2026-12-01T10:00:00Z',
            'allowedCidrs': ['203.0.113.0/24'],
          },
          {
            'id': 'open',
            'name': 'Offen',
            'createdAt': '2026-12-01T10:00:00Z',
            'allowedCidrs': null,
          },
        ],
      };
    });
    addTearDown(state.dispose);

    expect(
      await state.createApiKey('Claude', allowedCidrs: ['203.0.113.0/24']),
      'nk_test',
    );
    expect(sent, {
      'name': 'Claude',
      'allowedCidrs': ['203.0.113.0/24'],
    });
    final keys = await state.getApiKeys();
    expect(keys.first.allowedCidrs, ['203.0.113.0/24']);
    expect(keys.last.allowedCidrs, isEmpty);
  });

  test('an unreachable API keeps the demo data and an error', () async {
    final state = makeState((request) {
      throw DioException(
        requestOptions: request,
        type: DioExceptionType.connectionError,
      );
    });
    addTearDown(state.dispose);

    expect(await state.connect('demo@matthias.de', 'demo1234'), isFalse);
    expect(state.connected, isFalse);
    expect(state.token, isNull);
    expect(state.clients.first.id, 'c1');
    expect(state.error, contains('nicht erreichbar'));
  });

  test(
    'the field role loads scoped data without fetching office lists',
    () async {
      final state = makeState((request) {
        if (request.path == '/auth/login') return {'token': 'test-token'};
        if (request.path == '/me') return user('field');
        expect(
          request.path,
          isIn([
            '/service-types',
            '/absences',
            '/visits',
            '/trips',
            '/travel-statements',
          ]),
        );
        return {'items': []};
      });
      addTearDown(state.dispose);

      expect(await state.connect('feld@matthias.de', 'demo1234'), isTrue);
      expect(state.currentUser?.role, 'field');
      expect(state.clients, isEmpty);
      expect(state.assignments, isEmpty);
    },
  );

  test('live absence approval updates the list from the server', () async {
    final state = stateWithAbsence((request) {
      expect(request.method, 'POST');
      return absence('approved');
    });
    addTearDown(state.dispose);
    expect(await state.connect('demo@matthias.de', 'demo1234'), isTrue);

    await state.approveAbsence('absence');

    expect(state.absences.single.status, 'approved');
    expect(state.pendingAbsences, 0);
  });

  test(
    'confirming a pending assistant action sends its id and applies the result',
    () async {
      RequestOptions? sent;
      final state = stateWithAbsence((request) {
        sent = request;
        return {
          'reply': 'Der Urlaub wurde genehmigt.',
          'toolCall': {
            'name': 'approve_absence',
            'arguments': {'employeeName': 'Sabine Vogt'},
            'result': {'approved': true, 'id': 'absence'},
          },
        };
      });
      addTearDown(state.dispose);
      expect(await state.connect('demo@matthias.de', 'demo1234'), isTrue);

      final response = await state.assistantConfirm('action-1');

      expect(sent?.method, 'POST');
      expect(sent?.path, '/assistant/confirm');
      expect(sent?.data, {'id': 'action-1'});
      expect(response['reply'], 'Der Urlaub wurde genehmigt.');
      expect(state.absences.single.status, 'approved');
    },
  );

  test('a rejected absence approval preserves the local status', () async {
    final state = stateWithAbsence((request) {
      throw DioException(
        requestOptions: request,
        type: DioExceptionType.badResponse,
        response: Response(
          requestOptions: request,
          statusCode: 409,
          data: {'error': 'absence could not be approved'},
        ),
      );
    });
    addTearDown(state.dispose);
    expect(await state.connect('demo@matthias.de', 'demo1234'), isTrue);

    await expectLater(
      state.approveAbsence('absence'),
      throwsA(isA<ApiError>().having((error) => error.status, 'status', 409)),
    );

    expect(state.absences.single.status, 'requested');
  });
}

AppState stateWithAbsence(
  Map<String, dynamic> Function(RequestOptions) decide,
) => makeState((request) {
  expect(request.uri.path, startsWith('/api/v1/'));
  if (request.path == '/auth/login') return {'token': 'test-token'};
  expect(request.headers['Authorization'], 'Bearer test-token');
  if (request.path == '/me') return user('office');
  if (request.path == '/schedule') return {'assignments': []};
  if (request.path == '/absences') {
    return {
      'items': [absence('requested')],
    };
  }
  if (request.path == '/absences/absence/approve') return decide(request);
  if (request.path == '/assistant/confirm') return decide(request);
  return {'items': []};
});

Map<String, dynamic> user(String role) => {
  'id': 'user',
  'name': 'Sabine Weber',
  'email': 'demo@matthias.de',
  'role': role,
  'tenantId': 'tenant',
  'tenantName': 'Testbetrieb',
  'team': '',
};

Map<String, dynamic> absence(String status) => {
  'id': 'absence',
  'employeeName': 'Sabine Vogt',
  'type': 'vacation',
  'startDate': '2026-11-30',
  'endDate': '2026-11-30',
  'days': 1,
  'status': status,
  'note': '',
};

AppState makeState(Map<String, dynamic> Function(RequestOptions) respond) {
  final dio = Dio();
  final client = ApiClient(dio: dio, baseUrl: 'http://localhost:8080/api/v1');
  dio.interceptors.add(
    InterceptorsWrapper(
      onRequest: (request, handler) {
        try {
          handler.resolve(
            Response(requestOptions: request, data: respond(request)),
          );
        } on DioException catch (error) {
          handler.reject(error, true);
        }
      },
    ),
  );
  return AppState(api: client);
}
