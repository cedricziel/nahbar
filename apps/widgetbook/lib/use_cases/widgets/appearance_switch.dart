import 'package:material_ui/material_ui.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/theme.dart';
import 'package:nahbar/widgets.dart';
import 'package:widgetbook/widgetbook.dart';

import '../../use_case.dart';

/// The switch hides itself until the app releases the dark theme, so the
/// catalog releases it for these use cases.
Widget _switch(ThemeMode chosen) => capped(
  DarkThemeScope(
    released: true,
    child: AppearanceSwitch(state: AppState()..appearance = chosen),
  ),
);

WidgetbookComponent appearanceSwitch() => component('AppearanceSwitch', [
  useCase('Standard', (_) => _switch(ThemeMode.system)),
  useCase('Hell gewählt', (_) => _switch(ThemeMode.light)),
  useCase('Dunkel gewählt', (_) => _switch(ThemeMode.dark)),
]);
