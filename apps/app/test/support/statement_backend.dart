import 'package:dio/dio.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:nahbar/api_client.dart';
import 'package:nahbar/app_state.dart';

import 'me.dart';

/// A backend with one travel statement of the signed-in employee. It can drop
/// off the network, refuse the signature and keeps what it received.
class StatementBackend {
  StatementBackend({this.signatureState = 'open', this.status = 'approved'});

  bool up = true;
  String? refusalReason;
  String signatureState;
  String status;
  String? signedAt;
  final signatures = <RequestOptions>[];

  Map<String, dynamic> statement() => {
    'id': 's1',
    'employeeId': 'e1',
    'employeeName': 'Sabine Vogt',
    'periodStart': '2026-11-01',
    'periodEnd': '2026-11-30',
    'totalKm': 8.0,
    'totalCents': 240,
    'status': status,
    'note': '',
    'team': 'Team A',
    'signatureState': signatureState,
    'signedAt': ?signedAt,
  };

  List<Map<String, dynamic>> trips() => [
    for (final (i, route) in [
      ('Büro', 'Anna Müller', 4.2),
      ('Anna Müller', 'Büro', 3.8),
    ].indexed)
      {
        'id': 't$i',
        'employeeId': 'e1',
        'employeeName': 'Sabine Vogt',
        'tripDate': '2026-11-0${i + 2}',
        'fromLabel': route.$1,
        'toLabel': route.$2,
        'distanceKm': route.$3,
        'distanceSource': 'routing',
        'rateCents': 30,
        'amountCents': (route.$3 * 30).round(),
        'status': 'complete',
        'statementId': 's1',
      },
  ];

  void handle(RequestOptions request, RequestInterceptorHandler handler) {
    if (!up) {
      return handler.reject(
        DioException(
          requestOptions: request,
          type: DioExceptionType.connectionError,
        ),
      );
    }
    Map<String, dynamic> body;
    if (request.path == '/auth/login') {
      body = {'token': 'token'};
    } else if (request.path == '/me') {
      body = {
        'id': 'user-1',
        'name': 'Sabine Vogt',
        'email': 'vogt@example.test',
        ...meAccess('field'),
        'tenantId': 't',
        'tenantName': 'Testbetrieb',
        'team': 'Team A',
        'employeeId': 'e1',
      };
    } else if (request.path == '/travel-statements') {
      body = {
        'items': [statement()],
      };
    } else if (request.path == '/trips') {
      body = {'items': trips()};
    } else if (request.path == '/travel-statements/s1/sign') {
      signatures.add(request);
      if (refusalReason case final reason?) {
        return handler.reject(
          DioException(
            requestOptions: request,
            response: Response(
              requestOptions: request,
              statusCode: 409,
              data: {
                'error': 'the statement is already signed',
                'reason': reason,
              },
            ),
            type: DioExceptionType.badResponse,
          ),
        );
      }
      signatureState = 'signed';
      signedAt = (request.data as Map)['timestamp'] as String;
      body = statement();
    } else {
      body = {'items': []};
    }
    handler.resolve(Response(requestOptions: request, data: body));
  }
}

Future<AppState> signedInWith(StatementBackend backend) async {
  final dio = Dio()
    ..interceptors.add(InterceptorsWrapper(onRequest: backend.handle));
  final state = AppState(
    api: ApiClient(dio: dio, baseUrl: 'http://localhost:8080/api/v1'),
  );
  addTearDown(state.dispose);
  expect(await state.connect('vogt@example.test', 'secret'), isTrue);
  return state;
}
