import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:nahbar/theme.dart';
import 'package:nahbar/widgets.dart';

Future<void> pump(WidgetTester tester, double width, Widget child) async {
  tester.view.physicalSize = Size(width, 800);
  tester.view.devicePixelRatio = 1;
  addTearDown(tester.view.reset);
  await tester.pumpWidget(
    MaterialApp(
      theme: buildNahbarTheme(),
      home: Scaffold(body: child),
    ),
  );
}

void main() {
  for (final width in [320.0, 1280.0]) {
    group('at $width px', () {
      testWidgets('centres a spinner and announces it', (tester) async {
        final semantics = tester.ensureSemantics();
        await pump(tester, width, const LoadingState());

        final spinner = tester.getCenter(
          find.byType(CircularProgressIndicator),
        );
        expect(spinner.dx, closeTo(width / 2, 0.5));
        expect(find.bySemanticsLabel('Lädt …'), findsOneWidget);
        expect(tester.takeException(), isNull);
        semantics.dispose();
      });

      testWidgets('shows the label under the spinner', (tester) async {
        await pump(
          tester,
          width,
          const LoadingState(label: 'Rechnungen laden'),
        );

        expect(find.text('Rechnungen laden'), findsOneWidget);
        expect(
          tester.getTopLeft(find.text('Rechnungen laden')).dy,
          greaterThan(
            tester.getBottomLeft(find.byType(CircularProgressIndicator)).dy,
          ),
        );
      });

      testWidgets('inline stays token sized', (tester) async {
        await pump(
          tester,
          width,
          const Align(
            alignment: Alignment.topLeft,
            child: LoadingState.inline(),
          ),
        );

        expect(
          tester.getSize(find.byType(CircularProgressIndicator)),
          const Size.square(AppSpacing.xl),
        );
      });
    });
  }
}
