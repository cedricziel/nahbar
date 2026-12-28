import 'package:material_ui/material_ui.dart';
import 'package:flutter_localizations/flutter_localizations.dart' as sdk;
import 'package:nahbar/theme.dart';
import 'package:widgetbook/widgetbook.dart';

const catalogLocale = Locale('de', 'DE');

const catalogLocalizationsDelegates = <LocalizationsDelegate<dynamic>>[
  sdk.GlobalMaterialLocalizations.delegate,
  sdk.GlobalWidgetsLocalizations.delegate,
  sdk.GlobalCupertinoLocalizations.delegate,
];

/// Viewport widths of the house rule for widget tests (320 and 1280 px) and
/// 800 px between the app's layout switches at 720 and 1000 px.
const catalogViewports = <ViewportData>[
  ViewportData(
    name: 'Schmal 320 px',
    width: 320,
    height: 640,
    pixelRatio: 1,
    platform: TargetPlatform.android,
  ),
  ViewportData(
    name: 'Mittel 800 px',
    width: 800,
    height: 800,
    pixelRatio: 1,
    platform: TargetPlatform.android,
  ),
  ViewportData(
    name: 'Breit 1280 px',
    width: 1280,
    height: 800,
    pixelRatio: 1,
    platform: TargetPlatform.android,
  ),
];

/// Both themes of `theme.dart`.
final catalogThemes = <WidgetbookTheme<ThemeData>>[
  WidgetbookTheme(name: 'Hell', data: buildNahbarTheme()),
  WidgetbookTheme(name: 'Dunkel', data: buildNahbarTheme(Brightness.dark)),
];

List<WidgetbookAddon> catalogAddons() => [
  ThemeAddon<ThemeData>(
    themes: catalogThemes,
    themeBuilder: (context, theme, child) => Theme(
      data: theme,
      child: ColoredBox(
        color: theme.scaffoldBackgroundColor,
        child: DefaultTextStyle(
          style: theme.textTheme.bodyMedium!,
          child: child,
        ),
      ),
    ),
  ),
  ViewportAddon(catalogViewports),
  TextScaleAddon(initialScale: 1.0, min: 1.0, max: 2.0, divisions: 10),
  LocalizationAddon(
    locales: const [catalogLocale],
    initialLocale: catalogLocale,
    localizationsDelegates: catalogLocalizationsDelegates,
  ),
];

/// The app shell around every use case: the app's theme and German locale also
/// reach dialogs and snack bars, which open above the use case.
Widget catalogAppBuilder(BuildContext context, Widget child) => MaterialApp(
  debugShowCheckedModeBanner: false,
  theme: buildNahbarTheme(),
  locale: catalogLocale,
  supportedLocales: const [catalogLocale],
  localizationsDelegates: catalogLocalizationsDelegates,
  home: Material(child: child),
);

/// Title block above the navigation tree.
class CatalogHeader extends StatelessWidget {
  const CatalogHeader({super.key});

  @override
  Widget build(BuildContext context) => const Padding(
    padding: EdgeInsets.all(AppSpacing.md),
    child: Text('Nahbar Komponentenkatalog', style: AppText.h3),
  );
}
