import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:nahbar/api_client.dart';
import 'package:nahbar/widgets.dart';

Future<void> pumpPage(
  WidgetTester tester,
  Future<void> Function() onRefresh, {
  bool enabled = true,
}) {
  return tester.pumpWidget(
    MaterialApp(
      home: Scaffold(
        body: PullToRefresh(
          enabled: enabled,
          onRefresh: onRefresh,
          child: ListView(children: const [Text('Kurze Seite')]),
        ),
      ),
    ),
  );
}

Future<void> pull(WidgetTester tester) async {
  await tester.fling(find.text('Kurze Seite'), const Offset(0, 400), 1000);
  await tester.pumpAndSettle();
}

void main() {
  testWidgets('pulling a short page down reloads it', (tester) async {
    var calls = 0;
    await pumpPage(tester, () async => calls++);

    await pull(tester);

    expect(calls, 1);
  });

  testWidgets('a failed reload is shown, not thrown', (tester) async {
    await pumpPage(
      tester,
      () => Future.error(const ApiError('Keine Verbindung')),
    );

    await pull(tester);

    expect(find.text('Keine Verbindung'), findsOne);
    expect(tester.takeException(), isNull);
  });

  testWidgets('a disabled page ignores the pull', (tester) async {
    var calls = 0;
    await pumpPage(tester, () async => calls++, enabled: false);

    await pull(tester);

    expect(calls, 0);
  });
}
