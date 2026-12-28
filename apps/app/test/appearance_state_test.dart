import 'package:dio/dio.dart';
import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/api_client.dart';
import 'package:nahbar/app_state.dart';
import 'package:shared_preferences/shared_preferences.dart';

import 'support/me.dart';

/// A backend where whoever logs in is the user with that email as id.
class _Accounts {
  final requests = <RequestOptions>[];
  String? _email;

  void handle(RequestOptions request, RequestInterceptorHandler handler) {
    requests.add(request);
    final Map<String, dynamic> body;
    if (request.path == '/auth/login') {
      _email = (request.data as Map)['email'] as String;
      body = {'token': 'token'};
    } else if (request.path == '/me') {
      body = {
        'id': _email,
        'name': _email,
        'email': _email,
        ...meAccess('field'),
        'tenantId': 't',
        'tenantName': 'Testbetrieb',
        'team': 'Team A',
        'employeeId': 'e1',
      };
    } else {
      body = {'items': []};
    }
    handler.resolve(Response(requestOptions: request, data: body));
  }
}

void main() {
  late _Accounts accounts;
  late AppState state;

  setUpAll(() => initializeDateFormatting('de_DE'));

  setUp(() {
    SharedPreferences.setMockInitialValues({});
    accounts = _Accounts();
    state = AppState(
      api: ApiClient(
        dio: Dio()
          ..interceptors.add(InterceptorsWrapper(onRequest: accounts.handle)),
        baseUrl: 'http://localhost:8080/api/v1',
      ),
    );
    addTearDown(state.dispose);
  });

  Future<void> signIn(String who) async =>
      expect(await state.connect(who, 'secret'), isTrue);

  test('starts on the system appearance', () {
    expect(state.appearance, ThemeMode.system);
  });

  test('keeps a choice after signing out and in again', () async {
    await signIn('nicole');
    await state.setAppearance(ThemeMode.dark);
    await state.signOut();
    await signIn('nicole');

    expect(state.appearance, ThemeMode.dark);
  });

  test('the sign-in page follows the system after signing out', () async {
    await signIn('nicole');
    await state.setAppearance(ThemeMode.dark);
    await state.signOut();

    expect(state.appearance, ThemeMode.system);
  });

  test('a shared tablet gives each person their own choice', () async {
    await signIn('petra');
    await state.setAppearance(ThemeMode.dark);
    await state.signOut();

    await signIn('jana');
    expect(state.appearance, ThemeMode.system);
    await state.signOut();

    await signIn('petra');
    expect(state.appearance, ThemeMode.dark);
  });

  test('stores the choice on the device under the person', () async {
    await signIn('petra');
    await state.setAppearance(ThemeMode.light);

    final prefs = await SharedPreferences.getInstance();
    expect(prefs.getString('appearance.petra'), 'light');
  });

  test('an unknown stored value counts as system', () async {
    SharedPreferences.setMockInitialValues({'appearance.petra': 'neon'});
    await signIn('petra');

    expect(state.appearance, ThemeMode.system);
  });

  test('a demo session keeps its choice in memory only', () async {
    state.openDemo();
    await state.setAppearance(ThemeMode.dark);

    expect(state.appearance, ThemeMode.dark);
    final prefs = await SharedPreferences.getInstance();
    expect(prefs.getKeys().where((k) => k.startsWith('appearance.')), isEmpty);
  });

  test('choosing notifies listeners at once', () async {
    var notified = 0;
    state.addListener(() => notified++);

    await state.setAppearance(ThemeMode.dark);

    expect(notified, greaterThan(0));
    expect(state.appearance, ThemeMode.dark);
  });

  test('another device starts on system and the server never learns', () async {
    await signIn('petra');
    await state.setAppearance(ThemeMode.dark);
    await state.signOut();

    SharedPreferences.setMockInitialValues({});
    await signIn('petra');

    expect(state.appearance, ThemeMode.system);
  });

  test('no request carries the appearance', () async {
    await signIn('petra');
    await state.setAppearance(ThemeMode.dark);
    await state.signOut();
    await signIn('petra');

    for (final request in accounts.requests) {
      expect(
        '${request.uri} ${request.data} ${request.headers}',
        isNot(anyOf(contains('dark'), contains('appearance'))),
      );
    }
  });
}
