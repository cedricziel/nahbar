import 'package:dio/dio.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:nahbar/app_state.dart';

import 'fake_api.dart';
import 'me.dart';

/// A signed-in session of [role] whose API serves [notices] and the planned
/// absences of the client `c1`, and records what the app sends in [sent] by
/// `METHOD path`.
class NoticesBackend {
  NoticesBackend({
    this.role = 'field',
    this.notices = const [],
    this.absences = const [],
    this.capture,
    this.change,
  });

  final String role;
  final List<Map<String, dynamic>> notices;
  final List<Map<String, dynamic>> absences;

  /// Answers capturing an absence; throws a [FakeHttpError] to refuse it.
  final Map<String, dynamic> Function(Map body)? capture;

  /// Answers changing (PUT, with the body) or lifting (DELETE, without) the
  /// absence `a1`; throws a [FakeHttpError] to refuse it.
  final Map<String, dynamic> Function(Map? body)? change;

  final sent = <String, Object?>{};
  late final api = FakeApi(_respond);

  Map<String, dynamic> _respond(RequestOptions request) {
    final key =
        '${request.method} ${request.uri.path.replaceFirst('/api/v1', '')}';
    if (request.method != 'GET') sent[key] = request.data;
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
      case 'GET /notices':
        return {'items': notices};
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
      case 'GET /clients/c1/absences':
        return {'items': absences};
      case 'POST /clients/c1/absences':
        return capture!(request.data as Map);
      case 'PUT /clients/c1/absences/a1':
      case 'DELETE /clients/c1/absences/a1':
        return change!(request.data as Map?);
    }
    if (key.startsWith('POST /notices/') && key.endsWith('/read')) {
      return {};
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

Map<String, dynamic> notice(
  String id,
  String text, {
  bool read = false,
  String kind = 'visit_cancelled',
  String? employeeId,
}) => {
  'id': id,
  'kind': kind,
  'text': text,
  if (employeeId == null) 'visitId': 'v1' else 'employeeId': employeeId,
  'createdAt': '2026-12-01T08:00:00Z',
  if (read) 'readAt': '2026-12-01T09:00:00Z',
};
