import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:material_ui/material_ui.dart';
import 'package:nahbar/theme.dart';

import 'fonts.dart';

/// The two widths of the house rule.
const chatWidths = [320.0, 1280.0];

/// Loads the fonts and the German date names the chat widgets need.
Future<void> initChatTests() async {
  TestWidgetsFlutterBinding.ensureInitialized();
  await loadAppFonts();
  await initializeDateFormatting('de_DE', null);
}

/// Opens [child] in the app's theme and German locale in a view [width] wide.
Future<void> pumpChat(
  WidgetTester tester,
  Widget child, {
  double width = 1280,
  double height = 800,
  Brightness brightness = Brightness.light,
  double textScale = 1,
}) async {
  tester.view.physicalSize = Size(width, height);
  tester.view.devicePixelRatio = 1;
  addTearDown(tester.view.reset);
  await tester.pumpWidget(
    MaterialApp(
      theme: buildNahbarTheme(brightness),
      locale: const Locale('de', 'DE'),
      supportedLocales: const [Locale('de', 'DE')],
      localizationsDelegates: GlobalMaterialLocalizations.delegates,
      builder: (context, child) => MediaQuery(
        data: MediaQuery.of(context)
            .copyWith(textScaler: TextScaler.linear(textScale)),
        child: child!,
      ),
      home: Scaffold(body: child),
    ),
  );
}
