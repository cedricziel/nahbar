import 'package:material_ui/material_ui.dart';
import 'package:flutter/rendering.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/access.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/screens/day_review.dart';
import 'package:nahbar/screens/open_demand.dart';
import 'package:nahbar/screens/planning_board_page.dart';
import 'package:nahbar/screens/termine.dart';
import 'package:nahbar/screens/two_weeks.dart';
import 'package:nahbar/screens/vacation.dart';
import 'package:nahbar/screens/utilization.dart';
import 'package:nahbar/theme.dart';
import 'package:nahbar/utilization_model.dart';
import 'package:shared_preferences/shared_preferences.dart';

import 'support/fake_api.dart';
import 'support/me.dart';
import 'support/text_contrast.dart';

Map<String, dynamic> _row(
  String id,
  String name,
  double target,
  double actual,
) => {
  'employeeId': id,
  'name': name,
  'team': 'Team A',
  'location': '',
  'employmentType': 'full_time',
  'targetHours': target,
  'plannedHours': actual,
  'actualHours': actual,
  'utilization': actual / target * 100,
  'status': utilizationStatus(actual, target),
};

Future<AppState> _utilizationState() async {
  final state = FakeApi(
    (request) => switch (request.path) {
      '/auth/login' => {'token': 'token'},
      '/me' => {
        'id': 'user',
        'name': 'Nicole Test',
        'email': 'demo@matthias.de',
        ...meAccess('office'),
        'tenantId': 'tenant',
        'tenantName': 'Testbetrieb',
        'team': '',
      },
      '/utilization' => {
        'month': '2027-02',
        'items': [
          _row('e1', 'Anna Weiss', 100, 60),
          _row('e2', 'Ben Braun', 100, 112),
          _row('e3', 'Cora Claus', 100, 95),
        ],
        'totalTarget': 300.0,
        'totalPlanned': 267.0,
        'totalActual': 267.0,
        'average': 89.0,
        'teams': ['Team A'],
        'locations': <String>[],
        'calculatedAt': '2027-02-20T10:00:00Z',
      },
      _ => {'items': []},
    },
  ).state();
  await state.connect('demo@matthias.de', 'demo1234');
  return state;
}

Future<void> _pumpDark(WidgetTester tester, AppState state, Size size) async {
  tester.view.physicalSize = size;
  tester.view.devicePixelRatio = 1;
  addTearDown(tester.view.reset);
  await tester.pumpWidget(
    MaterialApp(
      theme: buildNahbarTheme(),
      darkTheme: buildNahbarTheme(Brightness.dark),
      themeMode: ThemeMode.dark,
      home: Scaffold(
        body: UtilizationPage(state: state, initialMonth: DateTime(2027, 2)),
      ),
    ),
  );
  await tester.pumpAndSettle();
}

/// Every opaque white fill under [root].
int _whiteFills(RenderObject root) {
  var count = 0;
  void visit(RenderObject object) {
    if (object is RenderDecoratedBox) {
      final decoration = object.decoration;
      if (decoration is BoxDecoration &&
          decoration.color?.toARGB32() == 0xFFFFFFFF) {
        count++;
      }
    }
    object.visitChildren(visit);
  }

  visit(root);
  return count;
}

/// Labels of disabled buttons in the demo data; WCAG 1.4.3 exempts them.
const _disabledControls = {'Alle freigeben (0)'};

/// The planning pages that render from the demo data.
final _pages = <String, Widget Function()>{
  'Termine': () => const TerminePage(),
  'Urlaub': () => const VacationPage(),
  'Zwei-Wochen-Planer': () => const TwoWeeksPage(),
  'Offene Bedarfe': () => const OpenDemandPage(),
  'Tagesprüfung': () => const DayReviewPage(),
  'Planungstafel': () => const PlanningBoardPage(),
};

void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));
  setUp(() => SharedPreferences.setMockInitialValues({}));

  group('demo pages', () {
    late AppState original;
    setUp(() {
      original = appState;
      appState = AppState()
        ..openDemo(
          name: 'Nicole Test',
          demoRole: 'Admin',
          access: Access.fromJson({
            'kind': 'personal',
            'permissions': permissionModules.keys.toList(),
            'modules': allModules.toList(),
          }),
        );
    });
    tearDown(() => appState = original);

    for (final MapEntry(key: name, value: build) in _pages.entries) {
      for (final width in const [320.0, 1280.0]) {
        testWidgets('$name in the dark theme at ${width.toInt()} px', (
          tester,
        ) async {
          tester.view.physicalSize = Size(width, 1600);
          tester.view.devicePixelRatio = 1;
          addTearDown(tester.view.reset);
          // The test font is wider than the app's.
          tester.platformDispatcher.textScaleFactorTestValue = 0.6;
          addTearDown(tester.platformDispatcher.clearAllTestValues);
          await tester.pumpWidget(
            MaterialApp(
              theme: buildNahbarTheme(),
              darkTheme: buildNahbarTheme(Brightness.dark),
              themeMode: ThemeMode.dark,
              home: Scaffold(body: build()),
            ),
          );
          await tester.pumpAndSettle();

          expect(tester.takeException(), isNull);
          expect(find.byType(Text), findsWidgets);
          final dark = buildNahbarTheme(Brightness.dark);
          final findings = lowContrastTexts(
            tester,
            page: dark.scaffoldBackgroundColor,
          );
          expect(
            findings.where((f) => !_disabledControls.contains(f.text)),
            isEmpty,
          );
        });
      }
    }
  });

  for (final size in const [Size(320, 2400), Size(1280, 1600)]) {
    // Spec: Diagramm folgt dem Thema
    testWidgets('the utilization chart and its page follow the dark theme at '
        '${size.width.toInt()} px', (tester) async {
      final state = (await tester.runAsync(_utilizationState))!;
      await _pumpDark(tester, state, size);

      expect(tester.takeException(), isNull);
      expect(find.text('Anna Weiss'), findsWidgets);
      final dark = buildNahbarTheme(Brightness.dark);
      expect(
        lowContrastTexts(tester, page: dark.scaffoldBackgroundColor),
        isEmpty,
      );
      expect(
        _whiteFills(tester.renderObject(find.byType(UtilizationPage))),
        0,
        reason: 'no surface of the page stays white',
      );
    });
  }

  // Spec: Ampel ohne Farbsehen
  testWidgets('an overbooked employee shows the sign with the number, in the '
      'dark error colour', (tester) async {
    final state = (await tester.runAsync(_utilizationState))!;
    await _pumpDark(tester, state, const Size(1280, 1600));

    final colours = [
      for (final text in tester.widgetList<Text>(find.text('+12,0 h')))
        text.style!.color,
    ];
    expect(colours, contains(NahbarPalette.dark.rose));
    expect(find.text('−40,0 h'), findsWidgets);
  });
}
