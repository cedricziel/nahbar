import 'package:material_ui/material_ui.dart';
import 'package:flutter/rendering.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/access.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/screens/budgets.dart';
import 'package:nahbar/screens/change_log.dart';
import 'package:nahbar/screens/clients.dart';
import 'package:nahbar/screens/dashboard.dart';
import 'package:nahbar/screens/employees.dart';
import 'package:nahbar/screens/modules.dart';
import 'package:nahbar/screens/roles.dart';
import 'package:nahbar/screens/users.dart';
import 'package:nahbar/theme.dart';
import 'package:nahbar/widgets.dart';
import 'package:shared_preferences/shared_preferences.dart';

import 'support/text_contrast.dart';

/// The master data pages that render from the demo data.
final _pages = <String, Widget Function()>{
  'Dashboard': () => const DashboardPage(),
  'Kundenliste': () => const ClientsPage(),
  'Kundendetail': () => ClientDetailPage(clientId: appState.clients.first.id),
  'Mitarbeitende': () => const EmployeesPage(),
  'Mitarbeiterdetail': () =>
      EmployeeDetailPage(employeeId: appState.employees.first.id),
  'Budgetsteuerung': () => const BudgetsPage(),
  'Änderungsprotokoll': () => const ChangeLogPage(),
  'Benutzer': () => const SingleChildScrollView(child: UsersCard()),
  'Rollen': () => const SingleChildScrollView(child: RolesCard()),
  'Module': () => const SingleChildScrollView(child: ModulesCard()),
};

/// The number of opaque white fills under [root].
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

Future<void> _pump(WidgetTester tester, Widget page, Size size) async {
  tester.view.physicalSize = size;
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
      home: Scaffold(body: page),
    ),
  );
  await tester.pumpAndSettle();
}

void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));
  setUp(() => SharedPreferences.setMockInitialValues({}));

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

  final dark = buildNahbarTheme(Brightness.dark);

  for (final MapEntry(key: name, value: build) in _pages.entries) {
    for (final size in const [Size(320, 640), Size(1280, 800)]) {
      // Spec: Dashboard schmal und dunkel
      testWidgets('$name in the dark theme at ${size.width.toInt()} × '
          '${size.height.toInt()} px', (tester) async {
        await _pump(tester, build(), size);

        expect(tester.takeException(), isNull);
        expect(find.byType(Text), findsWidgets);
        expect(
          lowContrastTexts(tester, page: dark.scaffoldBackgroundColor),
          isEmpty,
        );
      });
    }
  }

  // Spec: Kundenliste im dunklen Thema
  testWidgets('the client list has a dark page and table, white fills are '
      'gone and "PG 3" is in the warning colour of the dark theme', (
    tester,
  ) async {
    await _pump(tester, const ClientsPage(), const Size(1280, 800));

    expect(_whiteFills(tester.renderObject(find.byType(ClientsPage))), 0);
    final chips = tester
        .widgetList<StatusChip>(find.byType(StatusChip))
        .where((chip) => chip.label == 'PG 3');
    expect(chips, isNotEmpty);
    expect(
      chips.every((chip) => chip.color == NahbarPalette.dark.amber),
      isTrue,
    );
  });
}
