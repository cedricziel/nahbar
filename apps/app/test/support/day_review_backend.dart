/// A fake API behind the day review of a team lead, for the timeline and
/// table tests.
import 'package:dio/dio.dart';
import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:go_router/go_router.dart';
import 'package:nahbar/router.dart';
import 'package:nahbar/theme.dart';
import 'package:nahbar/api_client.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/download.dart';

import 'me.dart';

const petra = 'e-petra';
const sandra = 'e-sandra';

/// A local time on the reviewed day, 12 January 2027.
String at(String hhmm, {int day = 12}) {
  final [h, m] = hhmm.split(':').map(int.parse).toList();
  return DateTime(2027, 1, day, h, m).toIso8601String();
}

Map<String, dynamic> visit(
  String id,
  String employeeId,
  String client,
  String plan, {
  String? actual,
  String status = 'completed',
  double? km,
  String pairKey = '',
  bool reviewed = false,
  List<String> highlights = const [],
  int day = 12,
  String notes = '',
  String teamHint = '',
}) {
  final firstName = employeeId == petra ? 'Petra' : 'Sandra';
  final planned = plan.split('-');
  final done = actual?.split('-');
  return {
    'id': id,
    'clientName': client,
    'employeeId': employeeId,
    'employeeName': employeeId == petra
        ? 'Petra Beispiel'
        : 'Sandra Zweitkraft',
    'serviceName': 'Einzelbetreuung',
    'status': status,
    'plannedStart': at(planned[0], day: day),
    'plannedEnd': at(planned[1], day: day),
    'actualStart': done == null ? null : at(done[0], day: day),
    'actualEnd': done == null || done.length < 2 ? null : at(done[1], day: day),
    'statusReason': '',
    'deviationComment': '',
    'correctionReason': '',
    'signed': false,
    'highlights': highlights,
    'reviewedAt': reviewed ? at('14:00', day: day) : null,
    'reviewedByName': reviewed ? 'Nicole Neumann' : '',
    'km': km,
    'staffingPairKey': pairKey,
    'notes': notes,
    'notesBy': notes.isEmpty ? '' : '$firstName Beispiel',
    'notesAt': notes.isEmpty ? null : at('10:30', day: day),
    'teamHint': teamHint,
    'teamHintBy': teamHint.isEmpty ? '' : 'Nicole Neumann',
    'teamHintAt': teamHint.isEmpty ? null : at('07:30', day: day),
  };
}

Map<String, dynamic> workDay(String employeeId, String from, String to) => {
  'id': 'wd-$employeeId',
  'employeeId': employeeId,
  'employeeName': employeeId == petra ? 'Petra Beispiel' : 'Sandra Zweitkraft',
  'startedAt': at(from),
  'endedAt': at(to),
  'startOrt': 'home',
  'backfilled': false,
  'corrected': false,
};

/// The day review as the API of a team lead answers it.
class Backend {
  Backend({
    required this.items,
    this.workDays = const [],
    this.role = 'teamleitung',
    this.refusal,
  });

  final String role;

  /// The error body a correction of the times is refused with.
  final Map<String, dynamic>? refusal;

  final List<Map<String, dynamic>> items;
  final List<Map<String, dynamic>> workDays;
  final requests = <RequestOptions>[];

  /// The files the exports of the session save.
  final saved = <Download>[];

  AppState state() {
    final dio = Dio();
    dio.interceptors.add(
      InterceptorsWrapper(
        onRequest: (request, handler) {
          Response<dynamic> ok(dynamic data) =>
              Response(requestOptions: request, data: data);
          switch ('${request.method} ${request.path}') {
            case 'POST /auth/login':
              return handler.resolve(ok({'token': 'token'}));
            case 'GET /me':
              return handler.resolve(
                ok({
                  'id': 'user',
                  'name': 'Nicole Neumann',
                  'email': 'nicole@matthias.de',
                  ...meAccess(role),
                  'tenantId': 'tenant',
                  'tenantName': 'Testbetrieb',
                  'team': 'Nord',
                }),
              );
            case 'GET /visit-review':
              requests.add(request);
              final date = request.queryParameters['date'] as String;
              final day = int.parse(date.substring(8));
              return handler.resolve(
                ok({
                  'date': date,
                  'items': [
                    for (final i in items)
                      if ((i['plannedStart'] as String).substring(8, 10) ==
                          '$day')
                        i,
                  ],
                  'workDays': [
                    for (final w in workDays)
                      if ((w['startedAt'] as String).substring(8, 10) == '$day')
                        w,
                  ],
                }),
              );
            case 'POST /visit-review/release':
              requests.add(request);
              final ids = (request.data['visitIds'] as List).cast<String>();
              for (final i in items.where((i) => ids.contains(i['id']))) {
                i['reviewedAt'] = at('14:00');
                i['reviewedByName'] = 'Nicole Neumann';
              }
              return handler.resolve(ok({'released': ids, 'refused': []}));
          }
          if (request.method == 'PUT' &&
              request.path.startsWith('/work-days/')) {
            requests.add(request);
            final body = Map<String, dynamic>.from(request.data as Map);
            final day = workDays.firstWhere(
              (w) => request.path.endsWith(w['id'] as String),
            );
            for (final field in ['startedAt', 'endedAt', 'startOrt']) {
              if (body[field] != null) day[field] = body[field];
            }
            day['corrected'] = true;
            return handler.resolve(ok(day));
          }
          if (request.method == 'PUT' &&
              request.path.endsWith('/review-times')) {
            requests.add(request);
            if (refusal case final body?) {
              return handler.reject(
                DioException.badResponse(
                  statusCode: 409,
                  requestOptions: request,
                  response: Response(
                    requestOptions: request,
                    statusCode: 409,
                    data: body,
                  ),
                ),
                true,
              );
            }
            return handler.resolve(ok(<String, dynamic>{}));
          }
          handler.resolve(ok({'items': []}));
        },
      ),
    );
    return AppState(
      api: ApiClient(dio: dio, baseUrl: 'http://localhost:8080/api/v1'),
      saver: (file) async => saved.add(file),
    );
  }
}

/// Petra's day of the spec: Frau Meier and Herr Krause.
Backend petrasDay() => Backend(
  items: [
    visit(
      'v1',
      petra,
      'Frau Meier',
      '09:00-10:00',
      actual: '09:05-10:10',
      km: 4.2,
    ),
    visit(
      'v2',
      petra,
      'Herr Krause',
      '11:00-12:30',
      actual: '11:00-13:15',
      km: 6.0,
      highlights: ['deviation'],
    ),
  ],
  workDays: [workDay(petra, '08:40', '13:30')],
);

/// Opens [location] through the real router with [backend] behind it.
Future<GoRouter> openDayReview(
  WidgetTester tester,
  Backend backend,
  String location, {
  double width = 1280,
}) async {
  tester.view.physicalSize = Size(width, 2400);
  tester.view.devicePixelRatio = 1;
  addTearDown(tester.view.reset);
  // The test font is wider than the app's; the pages' own rows then fit.
  tester.platformDispatcher.textScaleFactorTestValue = 0.6;
  addTearDown(tester.platformDispatcher.clearAllTestValues);
  final original = appState;
  addTearDown(() => appState = original);
  appState = backend.state();
  addTearDown(appState.dispose);
  await tester.runAsync(() => appState.connect('nicole@matthias.de', 'pw'));
  final router = createRouter(location);
  addTearDown(router.dispose);
  await tester.pumpWidget(
    MaterialApp.router(theme: buildNahbarTheme(), routerConfig: router),
  );
  await tester.pumpAndSettle();
  return router;
}
