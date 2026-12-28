import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:nahbar/filter_bar.dart';
import 'package:nahbar/theme.dart';

void main() {
  for (final width in [320.0, 1280.0]) {
    group('FilterPanel at $width px', () {
      Future<void> pump(
        WidgetTester tester, {
        int active = 0,
        VoidCallback? onReset,
        ValueChanged<String>? onStatus,
      }) async {
        tester.view.physicalSize = Size(width, 900);
        tester.view.devicePixelRatio = 1;
        addTearDown(tester.view.reset);
        await tester.pumpWidget(
          MaterialApp(
            theme: buildNahbarTheme(),
            home: Scaffold(
              body: SingleChildScrollView(
                child: FilterPanel(
                  activeCount: active,
                  onReset: onReset ?? () {},
                  children: [
                    FilterDropdown(
                      width: 210,
                      label: 'Status',
                      value: '',
                      options: const {'draft': 'Entwurf'},
                      onChanged: onStatus ?? (_) {},
                    ),
                    const FilterSearchSelect(
                      width: 210,
                      label: 'Team',
                      value: '',
                      options: {'Essen': 'Essen'},
                      onChanged: _ignore,
                    ),
                  ],
                ),
              ),
            ),
          ),
        );
      }

      testWidgets('starts closed without a filter and opens on a tap', (
        tester,
      ) async {
        await pump(tester);

        expect(find.text('aktiv'), findsNothing);
        expect(find.text('Zurücksetzen'), findsNothing);
        expect(find.widgetWithText(FilterDropdown, 'Status'), findsNothing);

        await tester.tap(find.text('Filter'));
        await tester.pumpAndSettle();

        expect(find.widgetWithText(FilterDropdown, 'Status'), findsOneWidget);
        expect(find.widgetWithText(TextField, 'Team'), findsOneWidget);
        expect(tester.takeException(), isNull);
      });

      testWidgets('with a filter set it is open, counts and resets', (
        tester,
      ) async {
        var resets = 0;
        await pump(tester, active: 2, onReset: () => resets++);

        expect(find.text('2 aktiv'), findsOneWidget);
        expect(find.widgetWithText(FilterDropdown, 'Status'), findsOneWidget);

        await tester.tap(find.text('Zurücksetzen'));
        expect(resets, 1);
        expect(tester.takeException(), isNull);
      });
    });
  }
}

void _ignore(String _) {}
