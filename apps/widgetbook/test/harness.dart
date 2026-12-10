import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/theme.dart';
import 'package:nahbar_widgetbook/addons.dart';
import 'package:nahbar_widgetbook/catalog.dart';
import 'package:widgetbook/widgetbook.dart';

Future<void> initCatalogTests() => initializeDateFormatting('de_DE', null);

/// The use case [useCaseName] of the component [componentName].
WidgetbookUseCase findUseCase(String componentName, String useCaseName) =>
    componentsOf(catalog)
        .firstWhere((component) => component.name == componentName)
        .useCases
        .firstWhere((useCase) => useCase.name == useCaseName);

/// Opens [useCase] the way the catalog does: the app's theme and German locale
/// around it, in a view of the given size.
Future<void> pumpUseCase(
  WidgetTester tester,
  WidgetbookUseCase useCase, {
  Size size = const Size(1280, 800),
  double textScale = 1,
}) async {
  tester.view.physicalSize = size;
  tester.view.devicePixelRatio = 1;
  addTearDown(tester.view.reset);

  await tester.pumpWidget(
    MaterialApp(
      theme: buildNahbarTheme(),
      locale: catalogLocale,
      supportedLocales: const [catalogLocale],
      localizationsDelegates: catalogLocalizationsDelegates,
      builder: (context, child) => MediaQuery(
        data: MediaQuery.of(context)
            .copyWith(textScaler: TextScaler.linear(textScale)),
        child: child!,
      ),
      home: Material(child: Builder(builder: useCase.builder)),
    ),
  );
  // Endless animations (a loading bar) never settle: step in time instead.
  await tester.pump(const Duration(milliseconds: 500));
}
