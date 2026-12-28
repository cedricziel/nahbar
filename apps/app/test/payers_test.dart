import 'package:flutter_test/flutter_test.dart';
import 'package:go_router/go_router.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:material_ui/material_ui.dart';
import 'package:nahbar/access.dart';
import 'package:nahbar/api_client.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/models.dart';
import 'package:nahbar/payer_model.dart';
import 'package:nahbar/router.dart';
import 'package:nahbar/screens/client_dialog.dart';
import 'package:nahbar/screens/payer_detail.dart';
import 'package:nahbar/screens/settings.dart';
import 'package:nahbar/theme.dart';
import 'package:shared_preferences/shared_preferences.dart';

import 'support/fake_api.dart';
import 'support/me.dart';
import 'support/search_select.dart';

Finder field(String label) => find.byWidgetPredicate(
  (w) => w is TextField && w.decoration?.labelText == label,
);

Finder inBudget(PayerBudgetKind kind, Finder matching) => find.descendant(
  of: find.byKey(ValueKey('budget-${kind.name}')),
  matching: matching,
);

Future<GoRouter> open(
  WidgetTester tester,
  String path, {
  double width = 1280,
}) async {
  tester.view.physicalSize = Size(width, 2600);
  tester.view.devicePixelRatio = 1;
  addTearDown(tester.view.reset);
  // The test font is wider than the app's.
  tester.platformDispatcher.textScaleFactorTestValue = 0.6;
  addTearDown(tester.platformDispatcher.clearAllTestValues);
  final router = createRouter(path);
  addTearDown(router.dispose);
  await tester.pumpWidget(
    MaterialApp.router(theme: buildNahbarTheme(), routerConfig: router),
  );
  await tester.pumpAndSettle();
  return router;
}

Future<void> press(WidgetTester tester, Finder finder) async {
  await tester.ensureVisible(finder);
  await tester.pumpAndSettle();
  await tester.tap(finder);
  await tester.pumpAndSettle();
}

/// Picks [option] in the dropdown [label] of a budget.
Future<void> choose(
  WidgetTester tester,
  PayerBudgetKind kind,
  String label,
  String option,
) async {
  await press(
    tester,
    inBudget(
      kind,
      find.byWidgetPredicate(
        (w) =>
            w is DropdownButtonFormField<String> &&
            w.decoration.labelText == label,
      ),
    ),
  );
  await tester.tap(find.text(option).last);
  await tester.pumpAndSettle();
}

Future<void> save(WidgetTester tester) => press(tester, find.text('Speichern'));

void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));
  late AppState original;
  setUp(() {
    SharedPreferences.setMockInitialValues({});
    original = appState;
    appState = AppState()
      ..openDemo(
        name: 'Test Person',
        demoRole: 'Test',
        access: Access.systemRole('buero'),
      );
  });
  tearDown(() => appState = original);

  test('deactivating a payer keeps what the office added', () async {
    final before = await appState.getPayer('p1');
    await appState.deactivatePayer(before.payer);
    final after = await appState.getPayer('p1');
    expect(after.payer.active, isFalse);
    expect(after.contacts.length, before.contacts.length);
    expect(appState.payers.firstWhere((p) => p.id == 'p1').active, isFalse);
  });

  for (final width in [320.0, 1280.0]) {
    // Story: kassenstammdaten: Kasse anlegen
    testWidgets('a new payer is in the list and in the client dialog at '
        '${width.toInt()} px', (tester) async {
      final router = await open(tester, '/payers', width: width);
      await press(tester, find.text('Neuer Kostenträger'));
      expect(router.state.uri.path, '/payers/new');
      await tester.enterText(field('Name'), 'AOK Musterland');
      await tester.enterText(field('IK-Nummer (9 Ziffern)'), '108018007');
      await tester.enterText(field('Straße und Hausnummer'), 'Musterweg 1');
      await tester.enterText(field('Postleitzahl'), '12345');
      await tester.enterText(field('Ort'), 'Musterstadt');
      await tester.enterText(field('Telefon'), '030 000000');
      await tester.enterText(field('Ansprechpartner'), 'Erika Beispiel');
      expect(find.text('Kasse zahlt selbst'), findsNWidgets(3));
      expect(tester.takeException(), isNull);
      await save(tester);

      final created = appState.payers.last;
      expect(created.name, 'AOK Musterland');
      expect(router.state.uri.path, '/payers/${created.id}');
      final detail = await appState.getPayer(created.id);
      expect(detail.contacts.single.main, isTrue);
      expect(detail.contacts.single.name, 'Erika Beispiel');

      router.go('/payers');
      await tester.pumpAndSettle();
      await tester.enterText(find.byType(TextField).first, 'musterst');
      await tester.pumpAndSettle();
      expect(find.text('AOK Musterland'), findsOneWidget);
      expect(find.text('Barmer'), findsNothing);
      expect(tester.takeException(), isNull);

      await tester.pumpWidget(
        MaterialApp(
          theme: buildNahbarTheme(),
          home: Scaffold(
            body: Builder(
              builder: (context) => TextButton(
                onPressed: () => showClientDialog(context),
                child: const Text('Öffnen'),
              ),
            ),
          ),
        ),
      );
      await press(tester, find.text('Öffnen'));
      await searchAndSelect(tester, field('Kostenträger'), 'AOK Musterland');
      expect(find.text('AOK Musterland'), findsOneWidget);
    });

    // Story: kassenstammdaten: Sozialamt ohne Vorauswahl
    testWidgets(
      'a Sozialamt needs a choice per budget at ${width.toInt()} px',
      (tester) async {
        await open(tester, '/payers/new', width: width);
        final before = appState.payers.length;
        await tester.enterText(field('Name'), 'Sozialamt Musterstadt');
        await searchAndSelect(tester, field('Art'), 'Sozialamt');
        expect(find.text('Noch nicht festgelegt'), findsNWidgets(3));

        await save(tester);

        for (final kind in PayerBudgetKind.values) {
          expect(inBudget(kind, find.text('Bitte auswählen')), findsOneWidget);
        }
        expect(appState.payers, hasLength(before));
        expect(tester.takeException(), isNull);
      },
    );

    testWidgets('a budget goes to a newly entered office at ${width.toInt()} '
        'px', (tester) async {
      await open(tester, '/payers/p1', width: width);
      const kind = PayerBudgetKind.verhinderung;
      await choose(tester, kind, 'Zahlung', 'Geht an andere Stelle');
      await save(tester);
      expect(inBudget(kind, find.text('Bitte auswählen')), findsOneWidget);

      await press(tester, find.text('Neue Stelle erfassen'));
      await tester.enterText(
        find.descendant(
          of: find.byType(RecipientDialog),
          matching: field('Name'),
        ),
        'Abrechnungsstelle Nord',
      );
      await press(tester, find.text('Anlegen'));
      expect(inBudget(kind, find.text('Abrechnungsstelle Nord')), findsOne);
      await choose(tester, kind, 'Versandweg', 'E-Mail');
      await save(tester);
      expect(inBudget(kind, find.text(payerEmailMissing)), findsOneWidget);
      await choose(tester, kind, 'Versandweg', 'Post');
      await save(tester);

      final detail = await appState.getPayer('p1');
      expect(detail.budgets[kind]!.payment, PayerBudget.other);
      expect(detail.budgets[kind]!.recipientId, appState.payers.last.id);
      expect(tester.takeException(), isNull);
    });
  }

  // Story: kassenstammdaten: Kasse mit Kunden löschen
  testWidgets('a payer with clients is only deactivated', (tester) async {
    final id = appState.clients
        .firstWhere((c) => (c.payerId ?? '').isNotEmpty)
        .payerId!;
    final router = await open(tester, '/payers/$id');
    await press(tester, find.byTooltip('Löschen'));
    await press(tester, find.widgetWithText(FilledButton, 'Löschen'));
    expect(appState.payers.singleWhere((p) => p.id == id).active, isTrue);
    await press(tester, find.widgetWithText(FilledButton, 'Deaktivieren'));

    expect(appState.payers.singleWhere((p) => p.id == id).active, isFalse);
    expect(router.state.uri.path, '/payers/$id');
    expect(find.text('Inaktiv'), findsOneWidget);
  });

  testWidgets('an unused payer is deleted', (tester) async {
    appState.payers.add(Payer('free', 'Ohne Kunden', 'other', ''));
    await open(tester, '/payers/free');
    await press(tester, find.byTooltip('Löschen'));
    await press(tester, find.widgetWithText(FilledButton, 'Löschen'));
    expect(appState.payers.where((p) => p.id == 'free'), isEmpty);
  });

  for (final width in [320.0, 1280.0]) {
    testWidgets('a payer has its own payment term at ${width.toInt()} px', (
      tester,
    ) async {
      await open(tester, '/payers/p1', width: width);
      expect(find.textContaining('28 Tage'), findsOneWidget);
      final term = field('Eigenes Zahlungsziel (Tage)');
      await tester.enterText(term, '120');
      await save(tester);
      expect(find.text('Zahl zwischen 0 und 90 eingeben'), findsOneWidget);
      await tester.enterText(term, '45');
      await save(tester);
      expect((await appState.getPayer('p1')).paymentTermDays, 45);
      await tester.enterText(term, '');
      await save(tester);
      expect((await appState.getPayer('p1')).paymentTermDays, isNull);
      expect(tester.takeException(), isNull);
    });
  }

  testWidgets('further contacts are kept and removed', (tester) async {
    await open(tester, '/payers/p1');
    await press(tester, find.text('Ansprechpartner hinzufügen'));
    await tester.enterText(field('Zuständigkeit').last, 'Verhinderungspflege');
    await save(tester);
    expect(find.text('Pflichtfeld'), findsOneWidget);
    await tester.enterText(field('Ansprechpartner').last, 'Max Beispiel');
    await save(tester);
    var contacts = (await appState.getPayer('p1')).contacts;
    expect(contacts.single.responsibility, 'Verhinderungspflege');
    expect(contacts.single.main, isFalse);

    await press(tester, find.text('Entfernen'));
    await save(tester);
    contacts = (await appState.getPayer('p1')).contacts;
    expect(contacts, isEmpty);
  });

  // Story: navigation-gruppen: Kassen in der Navigation
  testWidgets('the sidebar opens the payers, the settings have no tab', (
    tester,
  ) async {
    final router = await open(tester, '/dashboard');
    double top(String path) =>
        tester.getTopLeft(find.byKey(ValueKey('nav:$path'))).dy;
    expect(top('/payers'), greaterThan(top('/budgets')));
    expect(top('/payers'), lessThan(top('/termine')));
    await press(tester, find.byKey(const ValueKey('nav:/payers')));
    expect(router.state.uri.path, '/payers');
    expect(
      SettingsSection.values.map((s) => s.label),
      isNot(contains('Kostenträger')),
    );
  });

  testWidgets('the client record leads to the payer', (tester) async {
    final client = appState.clients.firstWhere(
      (c) => (c.payerId ?? '').isNotEmpty,
    );
    final router = await open(tester, '/clients/${client.id}');
    await press(tester, find.text('Stammdaten').last);
    await press(
      tester,
      find.byTooltip('Kostenträger und Ansprechpartner öffnen'),
    );
    expect(router.state.uri.path, '/payers/${client.payerId}');
  });

  group('with the API', () {
    late FakeApi api;
    Map<String, dynamic> stored(String id) => {
      'id': id,
      'name': 'AOK Musterland',
      'type': 'pflegekasse',
      'active': true,
      'contacts': [
        {'name': 'Erika Beispiel', 'main': true},
      ],
      'budgets': {
        'entlastung': {'payment': 'self', 'dispatch': 'email'},
        'verhinderung': {'payment': 'none', 'dispatch': 'post'},
      },
    };

    void signIn(String role) {
      api = FakeApi((_) => stored('p1'));
      appState = api.state()
        ..currentUser = ApiUser.fromJson({
          ...meAccess(role),
          'id': 'user',
          'name': 'Testperson',
          'email': 'test@example.org',
          'tenantId': 'tenant',
          'tenantName': 'Testbetrieb',
          'team': '',
        });
    }

    testWidgets('a team lead reads the page but cannot change it', (
      tester,
    ) async {
      signIn('teamlead');
      await open(tester, '/payers/p1');
      expect(api.calls, contains('GET /api/v1/payers/p1'));
      expect(find.text('Erika Beispiel'), findsOneWidget);
      expect(find.text('Wird nicht gezahlt'), findsOneWidget);
      expect(find.text('Speichern'), findsNothing);
      expect(find.byTooltip('Löschen'), findsNothing);
      expect(tester.widget<TextField>(field('Name')).enabled, isFalse);
    });

    for (final width in [320.0, 1280.0]) {
      testWidgets('the import opens for who may edit at ${width.toInt()} px', (
        tester,
      ) async {
        signIn('office');
        await open(tester, '/payers', width: width);
        await press(tester, find.text('Importieren'));
        expect(find.text('Kostenträger importieren'), findsOneWidget);
        expect(tester.takeException(), isNull);
      });
    }

    testWidgets('a team lead has no import', (tester) async {
      signIn('teamlead');
      await open(tester, '/payers');
      expect(find.text('Importieren'), findsNothing);
    });

    testWidgets('the payer has a history tab for the office', (tester) async {
      signIn('office');
      await open(tester, '/payers/p1');
      expect(find.text('Verlauf'), findsOneWidget);
    });

    test('an undecided budget is not sent', () {
      final json = PayerDetail.fromJson(stored('p1')).toJson();
      expect((json['budgets'] as Map).keys, ['entlastung', 'verhinderung']);
    });
  });
}
