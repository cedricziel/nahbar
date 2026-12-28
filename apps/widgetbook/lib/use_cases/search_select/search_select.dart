import 'package:material_ui/material_ui.dart';
import 'package:nahbar/demo_data.dart';
import 'package:nahbar/search_select.dart';
import 'package:widgetbook/widgetbook.dart';

import '../../fixtures.dart';
import '../../use_case.dart';

Map<String, String> _clients() => {
  for (final client in demoClients()) client.id: client.name,
};

Widget _select({
  String? initial,
  String? clearLabel,
  String? helperText,
  String? errorText,
  bool disabled = false,
  bool dense = false,
  Widget Function(String)? optionBuilder,
}) => Interactive<String?>(
  initial: initial,
  builder: (context, value, set) => capped(
    SearchSelect<String>(
      label: 'Klient',
      value: value,
      options: _clients(),
      onChanged: disabled ? null : set,
      clearLabel: clearLabel,
      helperText: helperText,
      errorText: errorText,
      dense: dense,
      optionBuilder: optionBuilder,
    ),
  ),
);

WidgetbookComponent searchSelect() => component('SearchSelect', [
  useCase('Standard', (_) => _select()),
  useCase('mit Auswahl', (_) => _select(initial: annaBerger.id)),
  useCase(
    'optional mit Leereintrag',
    (_) => _select(initial: annaBerger.id, clearLabel: 'Alle Klienten'),
  ),
  useCase('mit Hinweis', (_) => _select(helperText: 'Tippen, um zu suchen')),
  useCase('mit Fehler', (_) => _select(errorText: 'Pflichtfeld')),
  useCase('gesperrt', (_) => _select(initial: annaBerger.id, disabled: true)),
  useCase(
    'dicht als Filter',
    (_) => _select(initial: annaBerger.id, dense: true),
  ),
  useCase(
    'eigene Optionsdarstellung',
    (_) => _select(
      optionBuilder: (id) => Text(
        '${_clients()[id]} · ${demoClients().firstWhere((c) => c.id == id).city}',
      ),
    ),
  ),
]);

WidgetbookComponent multiSearchSelect() => component('MultiSearchSelect', [
  useCase(
    'Standard',
    (_) => Interactive<List<String>>(
      initial: [annaBerger.id],
      builder: (context, value, set) => capped(
        MultiSearchSelect<String>(
          label: 'Bevorzugte Klienten',
          options: _clients(),
          selected: value,
          onChanged: set,
        ),
      ),
    ),
  ),
  useCase(
    'Wert nicht mehr angeboten',
    (_) => Interactive<List<String>>(
      initial: [annaBerger.id, 'ausgeschieden'],
      builder: (context, value, set) => capped(
        MultiSearchSelect<String>(
          label: 'Bevorzugte Klienten',
          options: _clients(),
          selected: value,
          onChanged: set,
          labelOf: (id) => 'Ehemaliger Klient (deaktiviert)',
        ),
      ),
    ),
  ),
  useCase(
    'mit Fehler',
    (_) => Interactive<List<String>>(
      initial: const [],
      builder: (context, value, set) => capped(
        MultiSearchSelect<String>(
          label: 'Bevorzugte Klienten',
          options: _clients(),
          selected: value,
          onChanged: set,
          errorText: 'Mindestens ein Eintrag',
        ),
      ),
    ),
  ),
  useCase(
    'mit festem Eintrag',
    (_) => Interactive<List<String>>(
      initial: [annaBerger.id],
      builder: (context, value, set) => capped(
        MultiSearchSelect<String>(
          label: 'Person suchen',
          options: _clients(),
          selected: value,
          onChanged: set,
          fixed: const ['Nicole Hartmann (du)'],
        ),
      ),
    ),
  ),
]);
