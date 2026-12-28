import 'dart:io';

import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/theme.dart';
import 'package:nahbar_widgetbook/addons.dart';
import 'package:nahbar_widgetbook/catalog.dart';
import 'package:widgetbook/widgetbook.dart';

/// Refuses every attempt to open an HTTP connection and counts them: the
/// catalog is public and no use case may talk to an API, even when it catches
/// the error.
class NetworkGuard extends HttpOverrides {
  static int attempts = 0;

  @override
  HttpClient createHttpClient(SecurityContext? context) {
    attempts++;
    throw StateError('Ein Anwendungsfall öffnet eine HTTP-Verbindung.');
  }

  /// The attempts since the last call.
  static int take() {
    final taken = attempts;
    attempts = 0;
    return taken;
  }
}

Future<void> initCatalogTests() async {
  TestWidgetsFlutterBinding.ensureInitialized();
  HttpOverrides.global = NetworkGuard();
  await initializeDateFormatting('de_DE', null);
}

/// The use case [useCaseName] of the component [componentName].
WidgetbookUseCase findUseCase(String componentName, String useCaseName) =>
    componentsOf(catalog)
        .firstWhere((component) => component.name == componentName)
        .useCases
        .firstWhere((useCase) => useCase.name == useCaseName);

/// Opens [useCase] the way the catalog does: the app's theme (light or dark
/// by [brightness]) and German locale around it, in a view of the given size.
Future<void> pumpUseCase(
  WidgetTester tester,
  WidgetbookUseCase useCase, {
  Size size = const Size(1280, 800),
  double textScale = 1,
  Brightness brightness = Brightness.light,
}) async {
  tester.view.physicalSize = size;
  tester.view.devicePixelRatio = 1;
  addTearDown(tester.view.reset);

  await tester.pumpWidget(
    MaterialApp(
      theme: buildNahbarTheme(brightness),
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
  expect(
    NetworkGuard.take(),
    0,
    reason: 'Der Anwendungsfall "${useCase.name}" öffnet eine HTTP-Verbindung.',
  );
}
