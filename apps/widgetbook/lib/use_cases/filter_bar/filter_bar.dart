import 'package:material_ui/material_ui.dart';
import 'package:nahbar/demo_data.dart';
import 'package:nahbar/filter_bar.dart';
import 'package:nahbar/theme.dart';
import 'package:widgetbook/widgetbook.dart';

import '../../fixtures.dart';
import '../../use_case.dart';

WidgetbookComponent weekStepper() => component('WeekStepper', [
  useCase(
    'Standard',
    (_) => Interactive<DateTime>(
      initial: stichtag,
      builder: (_, week, set) => WeekStepper(week: week, onChanged: set),
    ),
  ),
  useCase(
    'mit Beschriftung',
    (_) => Interactive<DateTime>(
      initial: stichtag,
      builder: (_, week, set) =>
          WeekStepper(week: week, onChanged: set, label: 'KW 50'),
    ),
  ),
  useCase(
    'gesperrt',
    (context) => WeekStepper(
      week: stichtag,
      onChanged: (_) => tapped(context)(),
      enabled: false,
    ),
  ),
]);

WidgetbookComponent dayStepper() => component('DayStepper', [
  useCase(
    'Standard',
    (_) => Interactive<DateTime>(
      initial: stichtag,
      builder: (_, day, set) => DayStepper(day: day, onChanged: set),
    ),
  ),
  useCase(
    'gesperrt',
    (context) => DayStepper(
      day: stichtag,
      onChanged: (_) => tapped(context)(),
      enabled: false,
    ),
  ),
]);

WidgetbookComponent weekPairStepper() => component('WeekPairStepper', [
  useCase(
    'Standard',
    (_) => Interactive<DateTime>(
      initial: DateTime(2026, 11, 30),
      builder: (_, weekA, set) => WeekPairStepper(weekA: weekA, onChanged: set),
    ),
  ),
  useCase(
    'gesperrt',
    (context) => WeekPairStepper(
      weekA: DateTime(2026, 11, 30),
      onChanged: (_) => tapped(context)(),
      enabled: false,
    ),
  ),
]);

WidgetbookComponent viewSwitch() => component('ViewSwitch', [
  useCase(
    'Standard',
    (_) => Interactive<bool>(
      initial: false,
      builder: (_, showAccess, set) => ViewSwitch<bool>(
        segments: const [
          ViewSegment(false, 'Änderungen'),
          ViewSegment(true, 'Zugriffe'),
        ],
        selected: showAccess,
        onChanged: set,
      ),
    ),
  ),
  useCase(
    'mit Symbolen',
    (_) => Interactive<String>(
      initial: 'list',
      builder: (_, view, set) => ViewSwitch<String>(
        segments: const [
          ViewSegment('list', 'Liste', icon: Icons.view_list_outlined),
          ViewSegment('timeline', 'Zeitstrahl', icon: Icons.timeline),
        ],
        selected: view,
        onChanged: set,
      ),
    ),
  ),
  useCase(
    'drei Ansichten',
    (_) => Interactive<String>(
      initial: 'a',
      builder: (_, view, set) => ViewSwitch<String>(
        segments: const [
          ViewSegment('a', 'Monat'),
          ViewSegment('b', 'Zwei Wochen'),
          ViewSegment('c', 'Planungstafel'),
        ],
        selected: view,
        onChanged: set,
      ),
    ),
  ),
]);

WidgetbookComponent utilizationViewSwitch() =>
    component('UtilizationViewSwitch', [
      for (final view in UtilizationView.values)
        useCase(
          view.label,
          (_) => Interactive<UtilizationView>(
            initial: view,
            builder: (_, current, set) =>
                UtilizationViewSwitch(view: current, onChanged: set),
          ),
        ),
    ]);

WidgetbookComponent filterDropdown() => component('FilterDropdown', [
  useCase(
    'Standard',
    (_) => Interactive<String>(
      initial: '',
      builder: (_, value, set) => FilterDropdown(
        label: 'Status',
        value: value,
        options: const {
          'planned': 'Geplant',
          'completed': 'Abgeschlossen',
          'cancelled': 'Abgesagt',
        },
        onChanged: set,
      ),
    ),
  ),
  useCase(
    'breit',
    (_) => Interactive<String>(
      initial: 'planned',
      builder: (_, value, set) => FilterDropdown(
        width: 210,
        label: 'Status',
        value: value,
        options: const {
          'planned': 'Geplant',
          'completed': 'Abgeschlossen',
          'cancelled': 'Abgesagt',
        },
        onChanged: set,
      ),
    ),
  ),
]);

Widget _columnFilter(Map<String, String>? options, {String? value}) =>
    Interactive<String?>(
      initial: value,
      builder: (_, value, set) => ColumnFilterButton(
        label: 'Klient',
        value: value,
        options: options,
        onChanged: set,
      ),
    );

WidgetbookComponent columnFilterButton() => component('ColumnFilterButton', [
  useCase('Freitext', (_) => _columnFilter(null)),
  useCase(
    'wenige Werte',
    (_) => _columnFilter(const {'open': 'Offen', 'closed': 'Geschlossen'}),
  ),
  useCase(
    'lange Liste',
    (_) => _columnFilter({for (final c in demoClients()) c.id: c.name}),
  ),
  useCase(
    'aktiv',
    (_) => _columnFilter(const {
      'open': 'Offen',
      'closed': 'Geschlossen',
    }, value: 'open'),
  ),
]);

Widget _clientSearch({double width = filterFieldWidth}) => Interactive<String>(
  initial: '',
  builder: (_, query, onChanged) => Column(
    crossAxisAlignment: CrossAxisAlignment.start,
    mainAxisSize: MainAxisSize.min,
    spacing: AppSpacing.sm,
    children: [
      FilterSearchField(
        width: width,
        hint: 'Name oder Ort',
        onChanged: onChanged,
      ),
      for (final client in demoClients())
        if ('${client.name} ${client.city}'.toLowerCase().contains(
          query.toLowerCase(),
        ))
          Text('${client.name}, ${client.city}'),
    ],
  ),
);

WidgetbookComponent filterSearchField() => component('FilterSearchField', [
  useCase('Standard', (_) => _clientSearch()),
  useCase('breit', (_) => _clientSearch(width: 240)),
  useCase(
    'Spaltenfilter',
    (_) => Interactive<String>(
      initial: '0201',
      builder: (_, value, set) => FilterSearchField.column(
        label: 'Telefon',
        value: value,
        onChanged: set,
      ),
    ),
  ),
]);

WidgetbookComponent filterSearchSelect() => component('FilterSearchSelect', [
  useCase(
    'Standard',
    (_) => Interactive<String>(
      initial: '',
      builder: (_, value, set) => capped(
        FilterSearchSelect(
          label: 'Klient',
          value: value,
          options: {for (final c in demoClients()) c.id: c.name},
          onChanged: set,
        ),
      ),
    ),
  ),
  useCase(
    'mit Auswahl',
    (_) => Interactive<String>(
      initial: annaBerger.id,
      builder: (_, value, set) => capped(
        FilterSearchSelect(
          label: 'Klient',
          value: value,
          options: {for (final c in demoClients()) c.id: c.name},
          onChanged: set,
          clearLabel: 'Alle Klienten',
        ),
      ),
    ),
  ),
  useCase(
    'breit',
    (_) => Interactive<String>(
      initial: '',
      builder: (_, value, set) => FilterSearchSelect(
        width: 210,
        label: 'Mitarbeiter:in',
        value: value,
        options: {for (final e in demoEmployees()) e.id: e.name},
        onChanged: set,
      ),
    ),
  ),
]);

WidgetbookComponent filterPanel() => component('FilterPanel', [
  useCase('Standard', (_) => const _PanelExample()),
  useCase('mit aktiven Filtern', (_) => const _PanelExample(team: 'Essen')),
]);

class _PanelExample extends StatefulWidget {
  const _PanelExample({this.team = ''});

  final String team;

  @override
  State<_PanelExample> createState() => _PanelExampleState();
}

class _PanelExampleState extends State<_PanelExample> {
  late String team = widget.team;
  String status = '';

  @override
  Widget build(BuildContext context) => FilterPanel(
    activeCount: [team, status].where((v) => v.isNotEmpty).length,
    onReset: () => setState(() {
      team = '';
      status = '';
    }),
    children: [
      FilterSearchSelect(
        width: 210,
        label: 'Team',
        value: team,
        options: const {'Essen': 'Essen', 'Bochum': 'Bochum'},
        clearLabel: 'Alle Teams',
        onChanged: (v) => setState(() => team = v),
      ),
      FilterDropdown(
        width: 210,
        label: 'Status',
        value: status,
        options: const {'draft': 'Entwurf', 'published': 'Veröffentlicht'},
        onChanged: (v) => setState(() => status = v),
      ),
    ],
  );
}
