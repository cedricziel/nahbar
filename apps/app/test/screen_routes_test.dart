import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:go_router/go_router.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/access.dart';
import 'package:nahbar/api_client.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/router.dart';
import 'package:nahbar/screens/access_log.dart';
import 'package:nahbar/screens/billing_details.dart';
import 'package:nahbar/screens/datev_settings.dart';
import 'package:nahbar/screens/dunning_fees.dart';
import 'package:nahbar/screens/mileage_rate.dart';
import 'package:nahbar/screens/payer_detail.dart';
import 'package:nahbar/screens/payers.dart';
import 'package:nahbar/screens/personal_data.dart';
import 'package:nahbar/screens/tenant_profile.dart';
import 'package:nahbar/screens/planning_board_page.dart';
import 'package:nahbar/screens/two_weeks.dart';
import 'package:nahbar/screens/users.dart';
import 'package:nahbar/screens/webhooks.dart';
import 'package:nahbar/theme.dart';

import 'support/fake_api.dart';
import 'support/me.dart';

void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));
  late AppState original;
  late FakeApi api;

  setUp(() {
    original = appState;
    api = FakeApi((_) => {'items': []});
    appState = api.state();
  });
  tearDown(() => appState = original);

  void signIn(String role, {Access? access}) {
    appState.currentUser = ApiUser.fromJson({
      ...meAccess(role),
      'id': 'user',
      'name': 'Testperson',
      'email': 'test@example.org',
      'tenantId': 'tenant',
      'tenantName': 'Testbetrieb',
      'team': '',
    });
    if (access != null) appState.currentUser!.access = access;
  }

  Future<GoRouter> open(WidgetTester tester, String path, double width) async {
    tester.view.physicalSize = Size(width, 800);
    tester.view.devicePixelRatio = 1;
    addTearDown(tester.view.reset);
    final router = createRouter(path);
    addTearDown(router.dispose);
    await tester.pumpWidget(
      MaterialApp.router(theme: buildNahbarTheme(), routerConfig: router),
    );
    await tester.pumpAndSettle();
    return router;
  }

  for (final (path, role, content) in [
    ('/field/week?date=2020-07-14', 'field', find.text('Woche ab 13.07.')),
    ('/field/profile', 'field', find.text('Wochenstunden')),
    ('/field/sync-conflicts', 'field', find.text('Keine Konflikte')),
    (
      '/utilization/two-weeks?week=2027-01-04',
      'office',
      find.byType(TwoWeeksPage),
    ),
    (
      '/utilization/board?week=2027-01-04',
      'office',
      find.byType(PlanningBoardPage),
    ),
    ('/settings/users', 'office', find.byType(UsersCard)),
    ('/settings/webhooks', 'office', find.byType(WebhooksCard)),
    ('/settings/services', 'office', find.text('Leistungskatalog')),
    ('/payers', 'office', find.byType(PayersPage)),
    ('/payers/new', 'office', find.byType(PayerDetailPage)),
    ('/settings/tenant', 'office', find.byType(TenantProfileCard)),
    ('/settings/billing', 'office', find.byType(BillingDetailsCard)),
    ('/settings/mileage', 'office', find.byType(MileageRateCard)),
    ('/settings/dunning', 'office', find.byType(DunningFeesCard)),
    ('/settings/accounting', 'office', find.byType(DatevSettingsCard)),
    ('/settings/privacy', 'office', find.byType(RetentionCard)),
    (
      '/settings/changes/access?status=403',
      'office',
      find.byType(AccessLogView),
    ),
  ]) {
    for (final width in [320.0, 1280.0]) {
      testWidgets('$role can open $path at ${width.toInt()} px', (
        tester,
      ) async {
        signIn(role);
        final router = await open(tester, path, width);
        expect(router.state.uri.toString(), path);
        expect(content, findsOne);
        expect(tester.takeException(), isNull);
      });
    }

    testWidgets('a client opening $path returns to their home', (tester) async {
      signIn('client');
      final router = await open(tester, path, 320);
      expect(router.state.uri.path, '/betreuung');
      expect(content, findsNothing);
    });
  }

  testWidgets('access log starts with the linked status filter', (
    tester,
  ) async {
    signIn('office');
    await open(tester, '/settings/changes/access?status=403', 1280);
    expect(api.calls, contains('GET /api/v1/access?status=403&limit=50'));
  });

  testWidgets('the former settings tab leads to the payers', (tester) async {
    signIn('office');
    final router = await open(tester, '/settings/payers', 1280);
    expect(router.state.uri.path, '/payers');
  });

  testWidgets('unknown settings paths still show a routing error', (
    tester,
  ) async {
    signIn('office');
    final router = await open(tester, '/settings/unknown', 1280);
    expect(router.routerDelegate.currentConfiguration.error, isNotNull);
  });

  for (final (path, role, fallback) in [
    ('/utilization/two-weeks', 'field', '/field'),
    ('/utilization/board', 'field', '/field'),
    ('/payers', 'field', '/field'),
    ('/payers/new', 'teamlead', '/payers'),
    ('/settings/users', 'field', '/field'),
    ('/settings/webhooks', 'pdl', '/dashboard'),
    ('/settings/accounting', 'teamlead', '/settings'),
    ('/settings/changes/access', 'teamlead', '/dashboard'),
  ]) {
    testWidgets('$role cannot bypass the permission for $path', (tester) async {
      signIn(role);
      final router = await open(tester, path, 1280);
      expect(router.state.uri.path, fallback);
    });
  }

  testWidgets('a disabled settings module sends the user to settings', (
    tester,
  ) async {
    signIn('office', access: Access.systemRole('buero').withModules({'kern'}));
    final router = await open(tester, '/settings/dunning', 1280);
    expect(router.state.uri.path, '/settings');
    expect(find.byType(DunningFeesCard), findsNothing);
  });

  testWidgets('a tab tap navigates to its settings route', (tester) async {
    signIn('office');
    final router = await open(tester, '/settings/users', 1280);
    await tester.tap(find.widgetWithText(Tab, 'Webhooks'));
    await tester.pumpAndSettle();
    expect(router.state.uri.path, '/settings/webhooks');
    expect(find.byType(WebhooksCard), findsOne);
  });

  testWidgets('a settings swipe navigates to the next route', (tester) async {
    signIn('office');
    final router = await open(tester, '/settings/users', 1280);
    await tester.fling(find.byType(TabBarView), const Offset(-600, 0), 1800);
    await tester.pumpAndSettle();
    expect(router.state.uri.path, '/settings/webhooks');
  });

  testWidgets('stepping the field week updates the link', (tester) async {
    signIn('field');
    final router = await open(tester, '/field/week?date=2020-07-14', 320);
    await tester.tap(find.byTooltip('Nächste Woche'));
    await tester.pumpAndSettle();
    expect(router.state.uri.toString(), '/field/week?date=2020-07-20');
    expect(find.text('Woche ab 20.07.'), findsOne);
  });

  for (final role in ['office', 'field']) {
    testWidgets('$role can leave a direct sync conflicts link', (tester) async {
      signIn(role);
      final router = await open(tester, '/field/sync-conflicts', 320);
      await tester.tap(find.byType(BackButton));
      await tester.pumpAndSettle();
      expect(router.state.uri.path, '/field');
    });
  }

  testWidgets('field tab changes keep the return to the office', (
    tester,
  ) async {
    signIn('office');
    final router = await open(tester, '/dashboard', 1280);
    router.push('/field');
    await tester.pumpAndSettle();
    await tester.tap(find.text('Profil'));
    await tester.pumpAndSettle();
    expect(find.text('Wochenstunden'), findsOne);
    expect(router.state.uri.path, '/field/profile');
    await tester.tap(
      find.widgetWithText(OutlinedButton, 'Zurück zum Büro').last,
    );
    await tester.pumpAndSettle();
    expect(router.state.uri.path, '/dashboard');
  });

  for (final path in ['/proofs', '/billing-run', '/travel']) {
    testWidgets('$path opens the requested month', (tester) async {
      signIn('office');
      final router = await open(tester, '$path?month=2020-07', 1280);
      expect(router.state.uri.queryParameters['month'], '2020-07');
      expect(find.textContaining('Juli 2020'), findsWidgets);
    });
  }
}
