import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/access.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/care_proof_model.dart';
import 'package:nahbar/models.dart';
import 'package:nahbar/screens/client_home.dart';
import 'package:nahbar/theme.dart';
import 'package:shared_preferences/shared_preferences.dart';
import 'package:signature/signature.dart';

/// Keeps the assignments the client signed with.
class _SigningState extends AppState {
  Assignments? signedWith;

  @override
  Future<CareProof> signOwnMonth(
    DateTime month,
    String signatureData, {
    Assignments? assignments,
  }) {
    signedWith = assignments;
    return super.signOwnMonth(month, signatureData, assignments: assignments);
  }
}

void playClient() => appState.openDemo(
  name: 'Anna Berger',
  demoRole: 'Kunde',
  access: Access.systemRole('kunde'),
);

/// Replaces Anna's visits by completed ones of this month, [signed] telling
/// which carry a signature.
void completedVisits(List<bool> signed) {
  appState.visits.removeWhere((v) => v.clientName == 'Anna Berger');
  final now = DateTime.now();
  for (final (i, done) in signed.indexed) {
    final start = DateTime(now.year, now.month, 1 + i, 9);
    appState.visits.add(
      Visit(
        id: 'sign$i',
        clientName: 'Anna Berger',
        address: 'Teststraße 1',
        serviceName: 'Alltagsbegleitung',
        employeeName: 'Sabine Weber',
        start: start,
        end: start.add(const Duration(hours: 1)),
        status: 'completed',
        signature: done,
      ),
    );
  }
}

Future<void> signOnThePad(WidgetTester tester) async {
  await tester.drag(find.byType(Signature), const Offset(100, 30));
  await tester.pump();
  await tester.tap(
    find.descendant(
      of: find.byType(AlertDialog),
      matching: find.text('Unterschreiben'),
    ),
  );
  await tester.runAsync(() => Future<void>.delayed(const Duration(seconds: 1)));
  await tester.pumpAndSettle();
}

void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));
  setUp(() => SharedPreferences.setMockInitialValues({}));

  late AppState original;
  setUp(() {
    original = appState;
    appState = AppState();
  });
  tearDown(() => appState = original);

  group('Meine Betreuung', () {
    for (final width in [320.0, 1280.0]) {
      testWidgets('shows visits, budget and invoices at ${width}px', (
        tester,
      ) async {
        tester.view.physicalSize = Size(width, 2400);
        tester.view.devicePixelRatio = 1;
        addTearDown(tester.view.reset);
        playClient();
        await tester.pumpWidget(
          MaterialApp(theme: buildNahbarTheme(), home: const ClientHomePage()),
        );

        expect(find.text('Hallo Anna'), findsOne);
        expect(find.text('Entlastungsbetrag'), findsOne);
        expect(find.textContaining('verfügbar'), findsOne);
        expect(find.text('Nächste Termine'), findsOne);
        expect(find.text('Vergangene Termine'), findsOne);
        expect(find.text('Rechnungen'), findsOne);
        expect(find.textContaining('mit Sabine'), findsWidgets);
        expect(find.textContaining('Vogt'), findsNothing);
        expect(find.byTooltip('PDF herunterladen'), findsWidgets);
        expect(tester.takeException(), isNull);
      });
    }

    // Story: rollenbasierte-navigation: Schmaler Bildschirm
    testWidgets('visits, budget and invoices fit a 320px screen without '
        'horizontal scrolling', (tester) async {
      const width = 320.0;
      tester.view.physicalSize = const Size(width, 2400);
      tester.view.devicePixelRatio = 1;
      addTearDown(tester.view.reset);
      playClient();
      await tester.pumpWidget(
        MaterialApp(theme: buildNahbarTheme(), home: const ClientHomePage()),
      );

      for (final section in [
        'Nächste Termine',
        'Vergangene Termine',
        'Entlastungsbetrag',
        'Rechnungen',
      ]) {
        expect(find.text(section), findsOne, reason: section);
      }
      expect(
        find.byWidgetPredicate(
          (w) => w is Scrollable && w.axis == Axis.horizontal,
        ),
        findsNothing,
        reason: 'nothing on the page scrolls sideways',
      );
      final texts = find.byType(Text);
      for (var i = 0; i < texts.evaluate().length; i++) {
        final box = tester.getRect(texts.at(i));
        expect(box.left, greaterThanOrEqualTo(0), reason: 'text $i');
        expect(box.right, lessThanOrEqualTo(width), reason: 'text $i');
      }
      expect(tester.takeException(), isNull, reason: 'no overflow');
    });

    for (final width in [320.0, 1280.0]) {
      group('signing at ${width}px', () {
        Future<void> open(WidgetTester tester, List<bool> signed) async {
          tester.view.physicalSize = Size(width, 2400);
          tester.view.devicePixelRatio = 1;
          addTearDown(tester.view.reset);
          playClient();
          completedVisits(signed);
          await tester.pumpWidget(
            MaterialApp(
              theme: buildNahbarTheme(),
              home: const ClientHomePage(),
            ),
          );
          await tester.pumpAndSettle();
        }

        testWidgets('a completed visit is signed on the spot', (tester) async {
          await open(tester, [false, true]);

          expect(find.text('Unterschreiben'), findsOne);
          expect(find.text('Unterschrieben'), findsWidgets);
          await tester.tap(find.text('Unterschreiben'));
          await tester.pumpAndSettle();
          expect(find.text('Einsatz bestätigen'), findsOne);
          await signOnThePad(tester);

          expect(
            appState.visits.where((v) => v.id == 'sign0').single.signature,
            isTrue,
          );
          expect(find.text('Unterschreiben'), findsNothing);
          expect(tester.takeException(), isNull);
        });

        testWidgets('the month is signed as a whole', (tester) async {
          await open(tester, [false, false]);
          final month = monthDe(DateTime.now());

          expect(find.text('Leistungsnachweis $month'), findsOne);
          expect(find.text('Unterschrieben'), findsNothing);
          expect(find.text('0 von 2 Einsätzen unterschrieben'), findsOne);
          await tester.tap(find.text('Monat unterschreiben'));
          await tester.pumpAndSettle();
          await signOnThePad(tester);

          expect(find.text('Unterschrieben'), findsOne);
          expect(find.text('Monat unterschreiben'), findsNothing);
          expect(tester.takeException(), isNull);
        });

        // Story: abtretung-bei-unterschrift: Auswahl im Unterschriftsdialog
        testWidgets('the client changes the preselected assignments', (
          tester,
        ) async {
          final state = _SigningState();
          appState = state;
          await open(tester, [false]);
          final anna = state.clients.firstWhere((c) => c.name == 'Anna Berger');
          await state.setAssignmentDefaults(
            anna,
            entlastung: true,
            verhinderung: false,
          );
          await tester.pumpWidget(const SizedBox());
          await tester.pumpWidget(
            MaterialApp(
              theme: buildNahbarTheme(),
              home: const ClientHomePage(),
            ),
          );
          await tester.pumpAndSettle();

          await tester.tap(find.text('Monat unterschreiben'));
          await tester.pumpAndSettle();
          bool? checked(String label) => tester
              .widget<CheckboxListTile>(
                find.widgetWithText(CheckboxListTile, label),
              )
              .value;
          expect(checked('Abtretung Entlastungsleistung (§ 45b)'), isTrue);
          expect(checked('Abtretung Verhinderungspflege'), isFalse);

          await tester.tap(find.text('Abtretung Entlastungsleistung (§ 45b)'));
          await tester.tap(find.text('Abtretung Verhinderungspflege'));
          await tester.pump();
          await signOnThePad(tester);

          expect(state.signedWith, (entlastung: false, verhinderung: true));
          expect(tester.takeException(), isNull);
        });

        testWidgets('a month with all visits signed offers nothing', (
          tester,
        ) async {
          await open(tester, [true, true]);

          expect(find.text('2 von 2 Einsätzen unterschrieben'), findsOne);
          expect(find.text('Unterschreiben'), findsNothing);
          expect(tester.takeException(), isNull);
        });
      });
    }

    testWidgets('lists only the visits of the own client', (tester) async {
      playClient();
      final names = appState.ownVisits.map((v) => v.clientName).toSet();
      expect(names, {'Anna Berger'});
      expect(appState.ownInvoices.map((i) => i.clientName).toSet(), {
        'Anna Berger',
      });
    });
  });
}
