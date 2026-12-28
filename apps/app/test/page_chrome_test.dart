import 'package:material_ui/material_ui.dart';
import 'package:flutter/rendering.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/router.dart';
import 'package:nahbar/theme.dart';
import 'package:nahbar/widgets.dart';
import 'package:shared_preferences/shared_preferences.dart';

import 'support/fonts.dart';

/// Office pages that start with a [PageHeader], one of them a [NahbarTable]
/// page and one a page with its own scroll view.
const _pages = [
  '/dashboard',
  '/invoices',
  '/schedule',
  '/clients',
  '/day-review',
  '/employees',
];

void main() {
  setUpAll(() async {
    await initializeDateFormatting('de_DE');
    await loadAppFonts();
  });
  setUp(() {
    SharedPreferences.setMockInitialValues({});
    appState.openDemo();
  });

  Future<void> open(WidgetTester tester, String path, Size size) async {
    tester.view.physicalSize = size;
    tester.view.devicePixelRatio = 1;
    addTearDown(tester.view.reset);
    final router = createRouter(path);
    addTearDown(router.dispose);
    await tester.pumpWidget(
      MaterialApp.router(theme: buildNahbarTheme(), routerConfig: router),
    );
    await tester.pumpAndSettle();
  }

  for (final (size, gutter, sidebar, topBar) in [
    (const Size(1280, 800), AppSpacing.xl, 252.0, 60.0),
    (const Size(390, 844), AppSpacing.lg, 0.0, 56.0),
  ]) {
    group('at ${size.width.toInt()} px', () {
      for (final path in _pages) {
        testWidgets(
          '$path starts at the shared gutter and shows its title once',
          (tester) async {
            await open(tester, path, size);

            final header = tester.getTopLeft(find.byType(PageHeader).first);
            expect(header.dx, sidebar + gutter, reason: 'left edge of $path');
            expect(header.dy, topBar + gutter, reason: 'space above $path');

            final title = tester
                .widget<PageHeader>(find.byType(PageHeader).first)
                .title;
            final outsideSidebar = find
                .text(title)
                .evaluate()
                .where(
                  (element) =>
                      (element.renderObject! as RenderBox)
                          .localToGlobal(Offset.zero)
                          .dx >=
                      sidebar,
                );
            expect(outsideSidebar, hasLength(1), reason: 'title of $path');
          },
        );
      }
    });
  }

  testWidgets('the top bar names the section in small muted text', (
    tester,
  ) async {
    await open(tester, '/invoices', const Size(1280, 800));

    final section = find.byKey(const Key('top-bar-section'));
    expect(
      tester.widget<Text>(section).data,
      'Abrechnung › Rechnungen',
      reason: 'a breadcrumb, not a second title',
    );
    expect(
      tester.widget<Text>(section).style,
      tester.element(section).smallText,
    );
  });
}
