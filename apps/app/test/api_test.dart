import 'package:dio/dio.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/api_client.dart';
import 'package:nahbar/api_mapping.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/models.dart';

import 'support/me.dart';

void main() {
  absenceActionTests();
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
            '/notices',
            '/visits',
            '/trips',
            '/travel-statements',
            '/mileage-rates',
          ]),
        );
        return {'items': []};
      });
      addTearDown(state.dispose);

      expect(await state.connect('feld@matthias.de', 'demo1234'), isTrue);
      expect(state.access.can('einsaetze.durchfuehren'), isTrue);
      expect(state.access.can('klienten.lesen'), isFalse);
      expect(state.clients, isEmpty);
      expect(state.assignments, isEmpty);
    },
  );

  test('office loads the billing details and saves edits to them', () async {
    Map<String, dynamic>? sent;
    final stored = {
      'iban': 'DE89370400440532013000',
      'accountHolder': 'Nahbar GmbH',
      'bankName': 'Commerzbank',
    };
    final state = makeState((request) {
      if (request.path == '/auth/login') return {'token': 'test-token'};
      if (request.path == '/me') return user('office');
      if (request.path == '/tenant' && request.method == 'PUT') {
        sent = request.data as Map<String, dynamic>;
        return {...stored, 'bic': sent!['bic']};
      }
      if (request.path == '/tenant') return stored;
      return {'items': []};
    });
    addTearDown(state.dispose);

    expect(await state.connect('office@matthias.de', 'pw'), isTrue);
    expect(state.billing.iban, 'DE89370400440532013000');
    expect(state.billing.hasBankDetails, isTrue);

    await state.saveBillingDetails(
      const BillingDetails(
        accountHolder: 'Nahbar GmbH',
        iban: 'DE89370400440532013000',
        bic: 'COBADEFFXXX',
      ),
    );
    expect(sent?['bic'], 'COBADEFFXXX');
    expect(sent?['invoiceFooter'], '');
    expect(state.billing.bic, 'COBADEFFXXX');
  });

  test('the insurance number travels with the client', () {
    final client = clientFromJson({
      'id': 'c1',
      'firstName': 'Maria',
      'lastName': 'Fischer',
      'birthDate': '1938-05-17',
      'billingMode': 'assignment',
      'insuranceNumber': 'M123456789',
    });
    expect(client.insuranceNumber, 'M123456789');
    expect(clientToJson(client)['insuranceNumber'], 'M123456789');
  });

  // Story: rechnungsstellung: Versichertennummer fehlt
  test('a refused invoice says which master data is missing', () {
    const message =
        'Die Rechnung kann nicht ausgestellt werden: Für die Abrechnung mit der '
        'Pflegekasse fehlt die Versichertennummer. Bitte im Kundenstamm ergänzen.';
    final error = ApiError.fromDio(
      DioException(
        requestOptions: RequestOptions(path: '/invoices/i1/issue'),
        response: Response(
          requestOptions: RequestOptions(path: '/invoices/i1/issue'),
          statusCode: 422,
          data: {
            'error': message,
            'message': message,
            'reason': 'insurance_number_missing',
            'fields': {'insuranceNumber': 'required'},
          },
        ),
      ),
    );

    expect(error.message, message);
    expect(error.reason, 'insurance_number_missing');
    expect(error.fieldMessage('insuranceNumber'), 'Pflichtfeld');
  });

  ApiError refusal(int status, Map<String, dynamic> data) => ApiError.fromDio(
    DioException(
      requestOptions: RequestOptions(path: '/absences/a1/approve'),
      response: Response(
        requestOptions: RequestOptions(path: '/absences/a1/approve'),
        statusCode: status,
        data: data,
      ),
    ),
  );

  test('a refusal shows the German message, not the English error', () {
    final error = refusal(409, {
      'error': 'insufficient vacation balance: 3.0 requested, 1.0 available',
      'message': 'Nicht genug Resturlaub: 3 Tage beantragt, 1 Tag verfügbar.',
      'reason': 'insufficient_balance',
    });

    expect(
      error.message,
      'Nicht genug Resturlaub: 3 Tage beantragt, 1 Tag verfügbar.',
    );
    expect(error.reason, 'insufficient_balance');
  });

  // Story: deutsche-oberflaeche: Fehler ohne deutsche Meldung
  test('a refusal without German message never shows the server text', () {
    for (final (status, text) in [
      (400, 'Die Anfrage ist ungültig. Bitte die Eingaben prüfen.'),
      (404, 'Der Eintrag wurde nicht gefunden. Vielleicht wurde er gelöscht.'),
      (409, 'Das geht im aktuellen Zustand nicht. Bitte neu laden.'),
    ]) {
      expect(
        refusal(status, {'error': 'something went wrong in English'}).message,
        text,
      );
    }
  });

  test('the API wording of a field error reaches the form', () {
    final error = ApiError.fromDio(
      DioException(
        requestOptions: RequestOptions(path: '/tenant'),
        response: Response(
          requestOptions: RequestOptions(path: '/tenant'),
          statusCode: 422,
          data: {
            'error': 'Die Rechnungsdaten sind unvollständig oder fehlerhaft.',
            'fields': {'iban': 'invalid', 'bic': 'invalid'},
            'messages': {'iban': 'Die IBAN ist ungültig.'},
          },
        ),
      ),
    );

    expect(error.fieldMessage('iban'), 'Die IBAN ist ungültig.');
    expect(error.fieldMessage('bic'), 'Ungültige Eingabe');
    expect(error.fieldMessage('bankName'), isNull);
  });

  test('team leads load without fetching invoices they may not read', () async {
    final requested = <String>[];
    final state = makeState((request) {
      requested.add(request.path);
      if (request.path == '/auth/login') return {'token': 'test-token'};
      if (request.path == '/me') return user('teamlead');
      if (request.path == '/invoices')
        throw StateError('invoices are forbidden');
      return {'items': []};
    });
    addTearDown(state.dispose);

    expect(await state.connect('team@matthias.de', 'demo1234'), isTrue);
    expect(requested, isNot(contains('/invoices')));
    expect(state.invoices, isEmpty);
  });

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
        expect(request.data, {'fromLevel': 0, 'note': 'Brief'});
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

    expect(
      await state.escalateDunning('inv', fromLevel: 0, note: 'Brief'),
      isTrue,
    );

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

  test('an escalation the server refuses reloads the current level', () async {
    final calls = <String>[];
    final state = makeState((request) {
      calls.add('${request.method} ${request.path}');
      if (request.path == '/auth/login') return {'token': 'test-token'};
      if (request.path == '/me') return user('office');
      if (request.path == '/schedule') return {'assignments': []};
      if (request.path == '/dunning') return dunningResponse(3);
      if (request.path == '/invoices/inv/dunning') throw conflict(request);
      return {'items': []};
    });
    addTearDown(state.dispose);
    expect(await state.connect('demo@matthias.de', 'demo1234'), isTrue);

    expect(await state.escalateDunning('inv', fromLevel: 3), isFalse);

    expect(state.dunningItems.single.level, 3);
    expect(state.dunningItems.single.nextLevel, 0);
    expect(calls.where((c) => c == 'GET /dunning'), hasLength(2));
  });

  test('retrying after a failed reload does not escalate twice', () async {
    var stored = 0;
    var failReload = true;
    final state = makeState((request) {
      if (request.path == '/auth/login') return {'token': 'test-token'};
      if (request.path == '/me') return user('office');
      if (request.path == '/schedule') return {'assignments': []};
      if (request.path == '/dunning') {
        if (stored > 0 && failReload) {
          failReload = false;
          throw DioException(
            requestOptions: request,
            type: DioExceptionType.connectionError,
          );
        }
        return dunningResponse(stored);
      }
      if (request.path == '/invoices/inv/dunning') {
        if (request.data['fromLevel'] != stored) throw conflict(request);
        stored++;
        return {};
      }
      return {'items': []};
    });
    addTearDown(state.dispose);
    expect(await state.connect('demo@matthias.de', 'demo1234'), isTrue);

    await expectLater(
      state.escalateDunning('inv', fromLevel: 0),
      throwsA(isA<ApiError>()),
    );
    expect(stored, 1);
    expect(state.dunningItems.single.level, 0);

    expect(await state.escalateDunning('inv', fromLevel: 0), isFalse);

    expect(stored, 1);
    expect(state.dunningItems.single.level, 1);
  });

  test('a dunning run skips invoices that were escalated meanwhile', () async {
    final levels = {'a': 0, 'b': 0, 'c': 0};
    final posted = <String>[];
    late AppState state;
    state = makeState((request) {
      if (request.path == '/auth/login') return {'token': 'test-token'};
      if (request.path == '/me') return user('office');
      if (request.path == '/schedule') return {'assignments': []};
      if (request.path == '/dunning') {
        return {
          'feeCents': [0, 250, 1000],
          'items': [
            for (final e in levels.entries)
              dunningResponse(e.value)['items'][0]
                ..['invoiceId'] = e.key
                ..['number'] = 'RE-${e.key}',
          ],
        };
      }
      final match = RegExp(r'^/invoices/(\w+)/dunning$')
          .firstMatch(request.path);
      if (match != null) {
        expect(state.dunningRunActive, isTrue);
        posted.add(match[1]!);
        levels[match[1]!] = levels[match[1]!]! + 1;
        levels['b'] = 1; // someone else sends the reminder for b during the run
        return {};
      }
      return {'items': []};
    });
    addTearDown(state.dispose);
    expect(await state.connect('demo@matthias.de', 'demo1234'), isTrue);

    expect(await state.runDunning(), 2);

    expect(posted, ['a', 'c']);
    expect(state.dunningRunActive, isFalse);
    expect(state.dunningItems.map((i) => i.level), everyElement(1));
  });

  test('demo mode dunning run escalates invoices without a reminder', () async {
    final state = AppState();
    addTearDown(state.dispose);
    for (final item in state.dunningItems) {
      state.invoices.firstWhere((i) => i.id == item.invoiceId).dunningLevel = 0;
    }
    final count = state.dunningItems.length;

    expect(await state.runDunning(), count);

    expect(state.dunningItems.map((i) => i.level), everyElement(1));
    expect(state.dunningRunActive, isFalse);
  });

  test('demo mode escalates one level at a time up to level 3', () async {
    final state = AppState();
    addTearDown(state.dispose);
    final item = state.dunningItems.first;
    final invoice = state.invoices.firstWhere((i) => i.id == item.invoiceId);
    invoice.dunningLevel = 2;

    expect(await state.escalateDunning(item.invoiceId, fromLevel: 2), isTrue);
    expect(await state.escalateDunning(item.invoiceId, fromLevel: 3), isFalse);
    expect(await state.escalateDunning(item.invoiceId, fromLevel: 2), isFalse);

    expect(invoice.dunningLevel, 3);
    expect(invoice.dunningFeeCents, 1500);
  });
}

DioException conflict(RequestOptions request) => DioException(
  requestOptions: request,
  type: DioExceptionType.badResponse,
  response: Response(
    requestOptions: request,
    statusCode: 409,
    data: {'error': 'dunning level changed, reload and try again'},
  ),
);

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
  if (request.path == '/assistant/confirm') return decide(request);
  return {'items': []};
});

Map<String, dynamic> user(String role) => {
  'id': 'user',
  'name': 'Sabine Weber',
  'email': 'demo@matthias.de',
  ...meAccess(role),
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

void absenceActionTests() {
  group('absence actions', () {
    AppState liveState(
      Map<String, dynamic> Function(RequestOptions) onAbsence, {
      String role = 'office',
    }) => makeState((request) {
      if (request.path == '/auth/login') return {'token': 'test-token'};
      if (request.path == '/me') return user(role);
      if (request.path.startsWith('/absences/') || request.method == 'POST') {
        return onAbsence(request);
      }
      return {'items': []};
    });

    test('filing an absence posts the dates and lists the result', () async {
      RequestOptions? seen;
      final state = liveState((request) {
        seen = request;
        return absence('requested');
      });
      addTearDown(state.dispose);
      expect(await state.connect('demo@matthias.de', 'demo1234'), isTrue);

      await state.requestAbsence(
        type: 'sick',
        start: DateTime(2027, 3, 26),
        end: DateTime(2027, 3, 29),
        employeeId: 'emp-1',
        note: 'Grippe',
      );

      expect(seen?.path, '/absences');
      expect(seen?.data, {
        'employeeId': 'emp-1',
        'type': 'sick',
        'startDate': '2027-03-26',
        'endDate': '2027-03-29',
        'note': 'Grippe',
      });
      expect(state.absences.single.id, 'absence');
    });

    test('cancelling replaces the absence with the cancelled one', () async {
      final calls = <String>[];
      final cancelling = makeState((request) {
        calls.add(request.path);
        if (request.path == '/auth/login') return {'token': 'test-token'};
        if (request.path == '/me') return user('field');
        if (request.path == '/absences') {
          return {
            'items': [absence('approved')],
          };
        }
        if (request.path == '/absences/absence/cancel') {
          return absence('cancelled');
        }
        return {'items': []};
      });
      addTearDown(cancelling.dispose);
      expect(await cancelling.connect('feld@matthias.de', 'demo1234'), isTrue);

      await cancelling.cancelAbsence('absence');

      expect(cancelling.absences.single.status, 'cancelled');
      expect(calls, contains('/absences/absence/cancel'));
      // Field users have no employee list to refresh.
      expect(calls.where((p) => p == '/employees'), isEmpty);
    });

    test('a refused cancellation keeps the absence untouched', () async {
      final state = makeState((request) {
        if (request.path == '/auth/login') return {'token': 'test-token'};
        if (request.path == '/me') return user('field');
        if (request.path == '/absences') {
          return {
            'items': [absence('approved')],
          };
        }
        if (request.path == '/absences/absence/cancel') {
          throw DioException(
            requestOptions: request,
            type: DioExceptionType.badResponse,
            response: Response(
              requestOptions: request,
              statusCode: 409,
              data: {'error': 'the absence period is already over'},
            ),
          );
        }
        return {'items': []};
      });
      addTearDown(state.dispose);
      expect(await state.connect('feld@matthias.de', 'demo1234'), isTrue);

      await expectLater(
        state.cancelAbsence('absence'),
        throwsA(isA<ApiError>().having((e) => e.status, 'status', 409)),
      );
      expect(state.absences.single.status, 'approved');
    });
  });
}
