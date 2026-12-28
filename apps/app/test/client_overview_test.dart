import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:material_ui/material_ui.dart';
import 'package:nahbar/budget_account_view.dart';
import 'package:nahbar/client_deadlines.dart';
import 'package:nahbar/models.dart';
import 'package:nahbar/theme.dart';
import 'package:nahbar/widgets.dart';

Client _client({
  int careLevel = 3,
  int usedCents = 0,
  String billingMode = 'Abtretung',
  bool signed = true,
  DateTime? assignmentUntil,
  DateTime? endDate,
  BudgetSummary? budget,
}) => Client(
  id: 'c1',
  firstName: 'Erika',
  lastName: 'Meier',
  birthDate: DateTime(1936, 1, 12),
  careLevel: careLevel,
  street: 'Testweg 1',
  zip: '40210',
  city: 'Düsseldorf',
  phone: '0211 1',
  payer: 'Testkasse',
  billingMode: billingMode,
  usedCents: usedCents,
  status: 'active',
  assignmentSigned: signed,
  assignmentValidUntil: assignmentUntil,
  endDate: endDate,
  budget: budget,
);

BudgetSummary _budget({
  int available = 39300,
  int verhinderungLeft = 0,
  int carryOver = 0,
  BudgetForecast? forecast,
}) => BudgetSummary(
  year: 2027,
  monthlyRateCents: 13100,
  accruedCents: 39300,
  billedCents: 0,
  availableCents: available,
  carryOverRemainingCents: carryOver,
  carryOverExpiresOn: DateTime(2027, 6, 30),
  verhinderungYearlyCents: 165000,
  verhinderungAvailableCents: verhinderungLeft,
  quarter: BudgetQuarter(
    cents: 39300,
    availableCents: available,
    expiresOn: DateTime(2027, 3, 31),
  ),
  forecast: forecast,
);

void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));

  group('clientDeadlines', () {
    final today = DateTime(2027, 3, 10);

    // Story: kundenakte: Fristen aus der Akte
    test('sorts the dates of the record and says how near they are', () {
      final deadlines = clientDeadlines(
        _client(
          assignmentUntil: DateTime(2027, 3, 1),
          endDate: DateTime(2027, 12, 31),
          budget: _budget(carryOver: 8700),
        ),
        today,
      );

      expect(
        [for (final d in deadlines) (d.date, d.urgency, d.status)],
        [
          (DateTime(2027, 3, 1), DeadlineUrgency.passed, 'abgelaufen'),
          (DateTime(2027, 3, 31), DeadlineUrgency.soon, 'in 21 Tagen'),
          (DateTime(2027, 6, 30), DeadlineUrgency.later, 'in 112 Tagen'),
          (DateTime(2027, 12, 31), DeadlineUrgency.later, 'in 296 Tagen'),
        ],
      );
      expect(deadlines[2].label, contains('Übertrag aus 2026'));
    });

    test('puts a missing Abtretung first, and only where one is needed', () {
      final missing = clientDeadlines(
        _client(signed: false, endDate: DateTime(2027, 3, 11)),
        today,
      );
      expect(missing.map((d) => d.status), ['fehlt', 'morgen']);

      expect(
        clientDeadlines(
          _client(
            billingMode: 'Privatrechnung',
            signed: false,
            assignmentUntil: DateTime(2027, 3, 1),
          ),
          today,
        ),
        isEmpty,
      );
    });

    test('leaves out budgets with nothing left to lapse', () {
      expect(
        clientDeadlines(_client(budget: _budget(available: 0)), today),
        isEmpty,
      );
    });

    test('the notice period ends after 30 days', () {
      DeadlineUrgency urgency(DateTime end) =>
          clientDeadlines(_client(endDate: end), today).single.urgency;
      expect(urgency(DateTime(2027, 3, 10)), DeadlineUrgency.soon);
      expect(urgency(DateTime(2027, 4, 9)), DeadlineUrgency.soon);
      expect(urgency(DateTime(2027, 4, 10)), DeadlineUrgency.later);
    });
  });

  group('ClientBudgetSummary', () {
    Future<void> pump(WidgetTester tester, Client client, double width) async {
      tester.view.physicalSize = Size(width, 900);
      tester.view.devicePixelRatio = 1;
      addTearDown(tester.view.reset);
      await tester.pumpWidget(
        MaterialApp(
          theme: buildNahbarTheme(),
          home: Scaffold(
            body: SingleChildScrollView(child: ClientBudgetSummary(client)),
          ),
        ),
      );
    }

    for (final width in [320.0, 1280.0]) {
      // Story: kundenakte: Budget mit Ampel und Prognose
      testWidgets('${width.toInt()} px: names rest, light and outlook', (
        tester,
      ) async {
        await pump(
          tester,
          _client(
            usedCents: 7860,
            budget: _budget(
              verhinderungLeft: 24750,
              forecast: BudgetForecast(
                plannedCents: 100000,
                restCents: -500,
                exhaustedOn: DateTime(2027, 10, 14),
              ),
            ),
          ),
          width,
        );

        expect(
          find.text(
            'Rest ${euro(31440, precise: true)} von '
            '${euro(39300, precise: true)}',
          ),
          findsOneWidget,
        );
        expect(find.widgetWithText(StatusChip, 'Im Rahmen'), findsOneWidget);
        expect(
          find.widgetWithText(StatusChip, 'Fast ausgeschöpft'),
          findsOneWidget,
        );
        expect(find.text('reicht bis 14.10.2027'), findsOneWidget);
        expect(tester.takeException(), isNull);
      });
    }

    testWidgets('a client without entitlement has no light', (tester) async {
      await pump(tester, _client(careLevel: 0), 1280);

      expect(find.text('kein Anspruch'), findsOneWidget);
      expect(find.byType(StatusChip), findsNothing);
    });
  });
}
