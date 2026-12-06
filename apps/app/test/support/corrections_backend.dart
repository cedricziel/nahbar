import 'package:dio/dio.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:nahbar/app_state.dart';

import 'fake_api.dart';
import 'me.dart';

/// A signed-in session whose API holds one past visit and the clients, staff
/// and services the "Einsatz nachtragen" dialog lists. Bodies sent to the
/// correction routes are kept in [sent] by `METHOD path`.
class CorrectionsBackend {
  CorrectionsBackend({
    this.role = 'office',
    this.status = 'in_progress',
    this.refusal,
    this.visitExtra,
  });

  final String role;
  final String status;

  /// Extra fields of the visit the API returns, e.g. a status reason.
  final Map<String, dynamic>? visitExtra;

  /// Answers every correction route with this HTTP error.
  final FakeHttpError? refusal;
  final sent = <String, Object?>{};
  late final api = FakeApi(_respond);

  Map<String, dynamic> visit({String? status, Map<String, dynamic>? extra}) => {
    'id': 'v1',
    'clientId': 'c1',
    'clientName': 'Anna Müller',
    'clientStreet': 'Weg 1',
    'serviceName': 'Einzelbetreuung',
    'employeeName': 'Sabine Vogt',
    'plannedStart': '2026-12-01T09:00:00Z',
    'plannedEnd': '2026-12-01T10:00:00Z',
    'status': status ?? this.status,
    ...?visitExtra,
    ...?extra,
  };

  Map<String, dynamic> _respond(RequestOptions request) {
    final key =
        '${request.method} ${request.uri.path.replaceFirst('/api/v1', '')}';
    final correction =
        key == 'POST /visits' ||
        key.endsWith('/cancel') ||
        key.endsWith('/actual-times');
    if (correction && refusal != null) throw refusal!;
    switch (key) {
      case 'POST /auth/login':
        return {'token': 'token'};
      case 'GET /me':
        return {
          'id': 'u',
          'name': 'Test Person',
          'email': 'p@x.de',
          ...meAccess(role),
          'tenantId': 't',
          'tenantName': 'Betrieb',
          'team': 'Team A',
        };
      case 'GET /visits':
        return {
          'items': [visit()],
        };
      case 'GET /clients':
        return {
          'items': [
            {
              'id': 'c1',
              'firstName': 'Anna',
              'lastName': 'Müller',
              'birthDate': '1940-01-01',
              'status': 'active',
            },
          ],
        };
      case 'GET /employees':
        return {
          'items': [
            {
              'id': 'e1',
              'firstName': 'Sabine',
              'lastName': 'Vogt',
              'active': true,
            },
          ],
        };
      case 'GET /service-types':
        return {
          'items': [
            {'id': 's1', 'name': 'Einzelbetreuung', 'active': true},
          ],
        };
      case 'POST /visits/v1/cancel':
        sent[key] = request.data;
        final body = request.data as Map;
        final at = body['cancelledAt'] as String?;
        return visit(
          status: body['status'] as String,
          extra: {
            'statusReason': body['reason'],
            'cancelledBy': body['cancelledBy'],
            'cancelledAt': at,
            // The API bills a cancellation by the client on the day of the visit.
            'shortNotice':
                body['cancelledBy'] == 'client' &&
                at != null &&
                at.startsWith('2026-12-01'),
          },
        );
      case 'PUT /visits/v1/actual-times':
        sent[key] = request.data;
        final body = request.data as Map;
        return visit(
          status: 'completed',
          extra: {
            'actualStart': body['actualStart'],
            'actualEnd': body['actualEnd'],
            'correctionReason': body['reason'],
          },
        );
      case 'POST /visits':
        sent[key] = request.data;
        return visit(
          status: 'completed',
          extra: {
            'id': 'v2',
            'manualEntry': true,
            'correctionReason': (request.data as Map)['reason'],
          },
        );
    }
    return {'items': []};
  }

  Future<AppState> signIn() async {
    final state = api.state();
    addTearDown(state.dispose);
    expect(await state.connect('p@x.de', 'pw'), isTrue, reason: state.error);
    return state;
  }
}
