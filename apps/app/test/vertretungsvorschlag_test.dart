import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/access.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/models.dart';
import 'package:nahbar/screens/client_dialog.dart';
import 'package:nahbar/screens/schedule.dart';
import 'package:nahbar/theme.dart';

import 'support/search_select.dart';

const _sizes = [Size(320, 900), Size(1280, 900)];

Future<void> _pumpAction(
  WidgetTester tester,
  void Function(BuildContext) open, {
  Size size = const Size(1000, 900),
}) async {
  tester.view.physicalSize = size;
  tester.view.devicePixelRatio = 1;
  addTearDown(tester.view.reset);
  await tester.pumpWidget(
    MaterialApp(
      theme: buildNahbarTheme(),
      home: Builder(
        builder: (context) => Scaffold(
          body: TextButton(
            onPressed: () => open(context),
            child: const Text('öffnen'),
          ),
        ),
      ),
    ),
  );
  await tester.tap(find.text('öffnen'));
  await tester.pumpAndSettle();
}

Client _withWishes(
  Client c, {
  bool wanted = true,
  List<String> preferred = const [],
  List<String> excluded = const [],
}) => Client(
  id: c.id,
  firstName: c.firstName,
  lastName: c.lastName,
  birthDate: c.birthDate,
  careLevel: c.careLevel,
  street: c.street,
  zip: c.zip,
  city: c.city,
  phone: c.phone,
  payer: c.payer,
  billingMode: c.billingMode,
  budgetCents: c.budgetCents,
  usedCents: c.usedCents,
  budget: c.budget,
  status: c.status,
  plannedHours: c.plannedHours,
  actualHours: c.actualHours,
  notes: c.notes,
  payerId: c.payerId,
  assignmentSigned: c.assignmentSigned,
  contacts: c.contacts,
  insuranceNumber: c.insuranceNumber,
  endDate: c.endDate,
  assignmentValidFrom: c.assignmentValidFrom,
  assignmentValidUntil: c.assignmentValidUntil,
  substituteWanted: wanted,
  preferredEmployeeIds: preferred,
  excludedEmployeeIds: excluded,
);

Assignment _slotWithCall() => Assignment(
  id: 'a-call',
  clientName: 'Frau Meier',
  employeeId: 'e1',
  weekday: 2,
  start: '09:00',
  end: '10:00',
  serviceName: 'Einzelbetreuung',
  color: 0xFF0F766E,
  visitId: 'v-call',
  originalEmployeeId: 'e2',
  clientPhone: '0211 3000021',
  clientHasApp: false,
);

void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));

  late AppState original;
  setUp(() {
    original = appState;
    appState = AppState()..openDemo();
  });
  tearDown(() => appState = original);

  for (final size in _sizes) {
    testWidgets('client form shows the substitute wishes at ${size.width} px', (
      tester,
    ) async {
      final existing = appState.clients.first;
      await _pumpAction(
        tester,
        (context) => showClientDialog(context, existing: existing),
        size: size,
      );

      expect(find.text('Vertretung gewünscht'), findsOneWidget);
      expect(find.text('Bevorzugte Mitarbeitende'), findsOneWidget);
      expect(find.text('Ausgeschlossene Mitarbeitende'), findsOneWidget);
      expect(tester.takeException(), isNull);

      final excluded = appState.employees.first;
      await searchAndSelect(
        tester,
        find.widgetWithText(TextField, 'Ausgeschlossene Mitarbeitende'),
        excluded.name,
      );
      await tester.ensureVisible(find.text('Speichern'));
      await tester.tap(find.text('Speichern'));
      await tester.pumpAndSettle();

      final saved = appState.clients.firstWhere((c) => c.id == existing.id);
      expect(saved.excludedEmployeeIds, contains(excluded.id));
      expect(tester.takeException(), isNull);
    });
  }

  testWidgets('client form hides the wishes without the right to edit', (
    tester,
  ) async {
    appState = AppState()..openDemo(access: Access.systemRole('teamleitung'));
    await _pumpAction(
      tester,
      (context) => showClientDialog(context, existing: appState.clients.first),
    );

    expect(find.text('Vertretung gewünscht'), findsNothing);
    expect(find.text('Bevorzugte Mitarbeitende'), findsNothing);
    expect(find.text('Ausgeschlossene Mitarbeitende'), findsNothing);
  });

  for (final size in _sizes) {
    testWidgets('substitute dialog ranks the suggestions at ${size.width} px', (
      tester,
    ) async {
      final slot = appState.assignments.first;
      final clientIndex = appState.clients.indexWhere(
        (c) => slot.clientId == null
            ? c.name == slot.clientName
            : c.id == slot.clientId,
      );
      final preferred = appState.employees.firstWhere(
        (e) => e.id != slot.employeeId,
      );
      final excluded = appState.employees.firstWhere(
        (e) => e.id != slot.employeeId && e.id != preferred.id,
      );
      appState.clients[clientIndex] = _withWishes(
        appState.clients[clientIndex],
        preferred: [preferred.id],
        excluded: [excluded.id],
      );

      await _pumpAction(tester, (context) {
        showSubstituteDialog(context, slot, AppState.currentMonday());
      }, size: size);

      await tester.tap(find.widgetWithText(TextField, 'Vertretung'));
      await tester.pumpAndSettle();
      expect(
        find.widgetWithText(MenuItemButton, preferred.name),
        findsOneWidget,
      );
      expect(find.text('bevorzugt'), findsOneWidget);
      expect(find.text(excluded.name), findsNothing);
      expect(tester.takeException(), isNull);
    });
  }

  testWidgets('substitute dialog explains why it offers nobody', (
    tester,
  ) async {
    final slot = appState.assignments.first;
    final clientIndex = appState.clients.indexWhere(
      (c) => slot.clientId == null
          ? c.name == slot.clientName
          : c.id == slot.clientId,
    );
    appState.clients[clientIndex] = _withWishes(
      appState.clients[clientIndex],
      wanted: false,
    );

    await _pumpAction(tester, (context) {
      showSubstituteDialog(context, slot, AppState.currentMonday());
    });
    expect(find.text('Kunde wünscht keine Vertretung'), findsOneWidget);

    appState.clients[clientIndex] = _withWishes(
      appState.clients[clientIndex],
      excluded: [for (final e in appState.employees) e.id],
    );
    await tester.tap(find.text('Abbrechen'));
    await tester.pumpAndSettle();
    await tester.tap(find.text('öffnen'));
    await tester.pumpAndSettle();
    expect(find.text('Keine Vertretung verfügbar'), findsOneWidget);
  });

  testWidgets('a covered client without app access asks for a phone call', (
    tester,
  ) async {
    final slot = _slotWithCall();
    await _pumpAction(tester, (context) {
      showSlotActions(context, slot, AppState.currentMonday());
    });

    expect(
      find.text('Kunde bitte telefonisch informieren: 0211 3000021'),
      findsOneWidget,
    );
    expect(find.text('Kunde informiert'), findsOneWidget);

    await tester.tap(find.text('Kunde informiert'));
    await tester.pumpAndSettle();
    expect(slot.clientInformed, isTrue);
  });
}
