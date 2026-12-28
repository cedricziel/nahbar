import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/models.dart';
import 'package:nahbar/router.dart';
import 'package:nahbar/theme.dart';
import 'package:nahbar/widgets.dart';

Visit _visit(String id, String status) {
  final day = DateTime.now();
  return Visit(
    id: id,
    clientName: 'Anna Berger',
    address: 'Weg 1',
    serviceName: 'Einzelbetreuung',
    employeeName: 'Sabine Vogt',
    start: DateTime(day.year, day.month, day.day, 9),
    end: DateTime(day.year, day.month, day.day, 10),
    status: status,
  );
}

bool _hasPhoneFrame(WidgetTester tester) => tester
    .widgetList<Container>(find.byType(Container))
    .any(
      (c) =>
          c.decoration is BoxDecoration &&
          (c.decoration! as BoxDecoration).borderRadius ==
              BorderRadius.circular(30),
    );

void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));
  tearDown(() => appState.openDemo());

  Future<void> open(WidgetTester tester, String route, Size size) async {
    tester.view.physicalSize = size;
    tester.view.devicePixelRatio = 1;
    addTearDown(tester.view.reset);
    final router = createRouter(route);
    addTearDown(router.dispose);
    await tester.pumpWidget(
      MaterialApp.router(theme: buildNahbarTheme(), routerConfig: router),
    );
    await tester.pumpAndSettle();
  }

  for (final size in const [Size(390, 844), Size(360, 740)]) {
    testWidgets(
      'fills the screen without a handset frame at ${size.width} px',
      (tester) async {
        appState.openDemo();
        await open(tester, '/field', size);

        expect(find.byKey(const Key('field-preview-frame')), findsNothing);
        expect(_hasPhoneFrame(tester), isFalse);
        expect(tester.getSize(find.byType(SwipeSwitcher)).width, size.width);
        expect(
          tester.getRect(find.text('Profil')).bottom,
          lessThan(size.height),
        );
        expect(tester.takeException(), isNull);
      },
    );
  }

  testWidgets('keeps the handset frame as a preview on a wide window', (
    tester,
  ) async {
    appState.openDemo();
    await open(tester, '/field', const Size(1280, 900));

    expect(find.byKey(const Key('field-preview-frame')), findsOneWidget);
    expect(_hasPhoneFrame(tester), isTrue);
    expect(find.text('Die Feld-App für unterwegs.'), findsOneWidget);
    expect(tester.takeException(), isNull);
  });

  testWidgets('the Details action of a finished visit is a 48 px target', (
    tester,
  ) async {
    appState.openDemo();
    appState.visits
      ..clear()
      ..add(_visit('done', 'completed'));
    await open(tester, '/field', const Size(390, 844));

    final size = tester.getSize(find.widgetWithText(TextButton, 'Details'));
    expect(size.height, greaterThanOrEqualTo(48));
    expect(size.width, greaterThanOrEqualTo(48));
  });

  testWidgets('a running visit shows „Läuft“ as a chip, not a dead button', (
    tester,
  ) async {
    appState.openDemo();
    appState.visits
      ..clear()
      ..add(_visit('run', 'in_progress'));
    await open(tester, '/visits/run', const Size(390, 844));

    expect(find.widgetWithText(StatusChip, 'Läuft'), findsOneWidget);
    expect(find.widgetWithText(FilledButton, 'Läuft'), findsNothing);
    expect(find.text('Navigation'), findsOneWidget);
    expect(tester.takeException(), isNull);
  });

  testWidgets('the week tab steps with the shared WeekStepper', (tester) async {
    appState.openDemo();
    await open(tester, '/field/week', const Size(390, 844));

    expect(find.byKey(const Key('week-prev')), findsOneWidget);
    expect(find.byKey(const Key('week-next')), findsOneWidget);
    expect(find.text('Heute'), findsWidgets);
  });
}
