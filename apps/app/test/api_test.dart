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

  test('dunning list and escalation come from the API', () async {
    var level = 0;
    final calls = <String>[];
    final state = makeState((request) {
      calls.add('${request.method} ${request.path}');
      if (request.path == '/auth/login') return {'token': 'test-token'};
      if (request.path == '/me') return user('office');
      if (request.path == '/schedule') return {'assignments': []};
      if (request.path == '/dunning') return dunningResponse(level);
      if (request.path == '/invoices/inv/dunning') {
        expect(request.data, {'note': 'Brief'});
        level++;
        return {};
      }
      return {'items': []};
    });
    addTearDown(state.dispose);
    expect(await state.connect('demo@matthias.de', 'demo1234'), isTrue);

    var item = state.dunningItems.single;
    expect(item.level, 0);
    expect(item.nextFeeCents, 0);
    expect(state.dunningFees, [0, 250, 1000]);

    await state.escalateDunning('inv', note: 'Brief');

    item = state.dunningItems.single;
    expect(item.level, 1);
    expect(item.openCents, 10000);
    expect(item.nextFeeCents, 250);
    expect(calls.where((c) => c == 'GET /dunning'), hasLength(2));
  });

  test('field users do not load dunning data', () async {
    final state = makeState((request) {
      expect(request.path, isNot('/dunning'));
      if (request.path == '/auth/login') return {'token': 'test-token'};
      if (request.path == '/me') return user('field');
      return {'items': []};
    });
    addTearDown(state.dispose);
    expect(await state.connect('feld@matthias.de', 'demo1234'), isTrue);
    expect(state.dunningItems, isEmpty);
  });

  test('a refused escalation keeps the loaded dunning level', () async {
    final state = makeState((request) {
      if (request.path == '/auth/login') return {'token': 'test-token'};
      if (request.path == '/me') return user('office');
      if (request.path == '/schedule') return {'assignments': []};
      if (request.path == '/dunning') return dunningResponse(3);
      if (request.path == '/invoices/inv/dunning') {
        throw DioException(
          requestOptions: request,
          type: DioExceptionType.badResponse,
          response: Response(
            requestOptions: request,
            statusCode: 409,
            data: {'error': 'maximum dunning level reached'},
          ),
        );
      }
      return {'items': []};
    });
    addTearDown(state.dispose);
    expect(await state.connect('demo@matthias.de', 'demo1234'), isTrue);

    await expectLater(
      state.escalateDunning('inv'),
      throwsA(isA<ApiError>().having((e) => e.status, 'status', 409)),
    );
    expect(state.dunningItems.single.level, 3);
    expect(state.dunningItems.single.nextLevel, 0);
  });

  test('demo mode escalates one level at a time up to level 3', () async {
    final state = AppState();
    addTearDown(state.dispose);
    final item = state.dunningItems.first;
    final invoice = state.invoices.firstWhere((i) => i.id == item.invoiceId);
    invoice.dunningLevel = 2;

    await state.escalateDunning(item.invoiceId);
    await state.escalateDunning(item.invoiceId);

    expect(invoice.dunningLevel, 3);
    expect(invoice.dunningFeeCents, 1500);
  });
}

Map<String, dynamic> dunningResponse(int level) => {
  'feeCents': [0, 250, 1000],
  'items': [
    {
      'invoiceId': 'inv',
      'number': 'RE-2026-0002',
      'clientName': 'Werner Klein',
      'payerName': 'Kasse',
      'dueDate': '2026-11-14',
      'daysOverdue': 20,
      'totalCents': 10000,
      'feesCents': 0,
      'level': level,
      'nextLevel': level < 3 ? level + 1 : 0,
      'nextFeeCents': level == 0 ? 0 : 250,
    },
  ],
};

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
