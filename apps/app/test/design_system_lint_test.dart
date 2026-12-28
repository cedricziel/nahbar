import 'dart:io';

import 'package:flutter_test/flutter_test.dart';

/// Source files under lib/, read once.
final _sources = {
  for (final file in Directory('lib').listSync(recursive: true))
    if (file is File && file.path.endsWith('.dart'))
      file.path.replaceAll(r'\', '/'): file.readAsStringSync(),
};

/// A pattern screens must not hand-roll because the kit provides it.
///
/// [budget] is the number of known leftovers. The count may not grow, and
/// when a cleanup shrinks it the budget must shrink too, so it cannot creep
/// back. Files in [home] define the shared version and are not counted.
class _Rule {
  const _Rule(this.name, this.pattern, this.useInstead, this.budget, this.home);
  final String name;
  final String pattern;
  final String useInstead;
  final int budget;
  final List<String> home;
}

const _numericArgument =
    r'[+-]?(?:\d+(?:\.\d+)?|\.\d+)(?:[eE][+-]?\d+)?\s*[,)]';
const _iconArgument = r'(?:[^(),;]|\([^();]*\))*';

const _rules = [
  _Rule(
    'confirm dialogs',
    r'showDialog<bool>\([^;]*?AlertDialog\(',
    'confirmAction() from widgets.dart',
    0,
    ['lib/widgets.dart'],
  ),
  _Rule(
    'raw table widgets',
    r'\b(Table|DataTable|PaginatedDataTable)\(',
    'NahbarTable from nahbar_table.dart',
    1,
    ['lib/widgets.dart'],
  ),
  _Rule(
    'screen-local table shells',
    r'DataTableShell\s*\(',
    'NahbarTable from nahbar_table.dart',
    0,
    ['lib/nahbar_table.dart'],
  ),
  _Rule(
    'screen-local stat or chip classes',
    r'^class _?\w*(Chip|Stat|Kpi|Empty)\b',
    'a shared component from widgets.dart',
    1,
    ['lib/widgets.dart', 'lib/theme.dart'],
  ),
  _Rule(
    'screen-local filter widgets',
    r'^class _?\w*Filter\w* extends (StatelessWidget|StatefulWidget)',
    'MonthStepper, FilterDropdown or FilterSearchSelect from filter_bar.dart',
    2,
    ['lib/filter_bar.dart', 'lib/widgets.dart'],
  ),
  _Rule(
    'screen-local legend widgets',
    r'^class _?\w*Legend\w* extends (StatelessWidget|StatefulWidget)',
    'Legend and LegendEntry from legend.dart',
    0,
    ['lib/legend.dart'],
  ),
  _Rule(
    'screen-local bar charts',
    r'\bBarChart\s*\(',
    'UtilizationChart from utilization_chart.dart',
    0,
    ['lib/utilization_chart.dart'],
  ),
  _Rule(
    'raw dropdowns',
    r'\bDropdownButton(?:FormField)?<',
    'dropdownField() from form_dialog.dart for up to five fixed '
        'options, SearchSelect for more or data-driven ones, FilterDropdown for '
        'a filter; the budget is the compact scope picker in a role\'s '
        'permission list',
    1,
    ['lib/filter_bar.dart', 'lib/form_dialog.dart'],
  ),
  _Rule(
    'segmented buttons',
    r'\bSegmentedButton<',
    'ViewSwitch from filter_bar.dart for views of a page; the budget is the '
        'form inputs (a choice inside a dialog or form)',
    11,
    ['lib/filter_bar.dart'],
  ),
  _Rule(
    'hand-rolled steppers',
    r'\bIcons\.chevron_left\b',
    'MonthStepper, WeekStepper, WeekPairStepper or DayStepper from '
        'filter_bar.dart; the budget is the year stepper of the vacation '
        'planner and the week buttons of the field app',
    1,
    ['lib/filter_bar.dart'],
  ),
  _Rule(
    'direct date pickers',
    r'\bshowDatePicker\s*\(',
    'DateField from date_time_fields.dart',
    0,
    ['lib/date_time_fields.dart'],
  ),
  _Rule(
    'direct time pickers',
    r'\bshowTimePicker\s*\(',
    'TimeField from date_time_fields.dart',
    0,
    ['lib/date_time_fields.dart'],
  ),
  _Rule(
    'raw linear progress indicators',
    r'\bLinearProgressIndicator\s*\(',
    'SoftProgress from widgets.dart',
    0,
    ['lib/widgets.dart'],
  ),
  _Rule(
    'raw circular progress indicators',
    r'\bCircularProgressIndicator\s*\(',
    'LoadingState from widgets.dart (busy buttons: AppButton)',
    1,
    ['lib/widgets.dart', 'lib/buttons.dart'],
  ),
  _Rule(
    'direct file saves',
    r'\bsaveFile\s*\(',
    'ExportButton from widgets.dart',
    0,
    ['lib/widgets.dart', 'lib/app_state.dart', 'lib/offline_queue.dart'],
  ),
  _Rule(
    'raw filter chips',
    r'\bFilterChip\s*\(',
    'StatusChip.filter from widgets.dart',
    0,
    ['lib/widgets.dart'],
  ),
  _Rule(
    'raw snackbars',
    r'\b(SnackBar|SnackBarAction|showSnackBar)\s*\(',
    'showNotice() from widgets.dart',
    0,
    ['lib/widgets.dart'],
  ),
  _Rule(
    'notice after pop without a messenger',
    r'Navigator\.pop\([^;]*\);\s*showNotice\((?:(?!messenger:)[\s\S])*?\)',
    'capture ScaffoldMessenger.maybeOf(context) before pop and pass messenger:',
    0,
    ['lib/widgets.dart'],
  ),
  _Rule(
    'hand-padded clock times',
    r"\.minute\.toString\(\)\.padLeft",
    'timeDe() from models.dart',
    1,
    ['lib/models.dart'],
  ),
  _Rule(
    'ad-hoc DateFormat',
    r'DateFormat\(',
    'the formatters in models.dart or api_mapping.dart',
    5,
    ['lib/models.dart', 'lib/api_mapping.dart'],
  ),
  _Rule(
    'hand-built move arrows (the sort indicator and the send button remain; KpiCard draws its delta arrow)',
    r'Icons\.arrow_upward',
    'EditableList from editable_list.dart for lists of named entries',
    2,
    ['lib/editable_list.dart', 'lib/kpi.dart'],
  ),
  _Rule(
    'tinted notice boxes',
    r'BoxDecoration\(\s*color: context\.colors\.(amber|rose|teal|blue)Soft,\s*borderRadius',
    'WarningNotice with a NoticeTone from widgets.dart',
    13,
    ['lib/widgets.dart'],
  ),
  _Rule(
    'hand-styled buttons',
    r'\b(Filled|Outlined|Text|Icon)Button\.styleFrom\s*\(',
    'AppButton or AppIconButton from buttons.dart with a size and tone',
    0,
    ['lib/theme.dart', 'lib/buttons.dart'],
  ),
  _Rule(
    'raw Material buttons',
    r'\b(FilledButton|OutlinedButton|TextButton|IconButton)'
        r'(\.(icon|filled|filledTonal|tonal|outlined))?\s*\(',
    'AppButton or AppIconButton from buttons.dart',
    7,
    ['lib/buttons.dart'],
  ),
  _Rule(
    'colour literals',
    r'Color\(0x',
    'a role from context.colors (NahbarPalette in theme.dart)',
    0,
    ['lib/theme.dart'],
  ),
  _Rule(
    'secondary text styles without a colour',
    r'AppText\.(?:small|label)\b',
    'context.smallText or context.labelText from theme.dart',
    0,
    ['lib/theme.dart'],
  ),
  _Rule(
    'material colour constants',
    r'(?<![A-Za-z_])Colors\.(?!transparent\b)',
    'a role from context.colors (NahbarPalette in theme.dart)',
    0,
    ['lib/theme.dart'],
  ),
  _Rule(
    'bare button text styles',
    r'\btextStyle:\s*(?:const\s+)?TextStyle\(',
    'textTheme.labelLarge?.copyWith(...): a button replaces its text style, so '
        'a bare TextStyle drops the family and renders in the platform font',
    0,
    [],
  ),
  _Rule(
    'hand-set page gutters',
    r'\b(?:SingleChildScrollView|ListView)\(\s*padding:\s*(?:const\s+)?'
        r'EdgeInsets\.all\(\s*(?:24|16|AppSpacing\.(?:xl|lg))\s*\)',
    'context.pagePadding from theme.dart, so every office page shares one '
        'gutter (the field app, sign-in and customer views have their own)',
    0,
    [
      'lib/screens/field.dart',
      'lib/screens/sync_conflicts.dart',
      'lib/screens/password.dart',
      'lib/screens/client_home.dart',
    ],
  ),
  _Rule(
    'inline font sizes',
    r'fontSize:',
    'an AppText style from theme.dart',
    209,
    ['lib/theme.dart'],
  ),
  _Rule(
    'breakpoint literals',
    r'(maxWidth|\.width) *[<>]=? *\d{3,}',
    'one shared breakpoint per layout change',
    18,
    [],
  ),
  _Rule(
    'uniform padding literals',
    r'\bEdgeInsets\s*\.\s*all\s*\(\s*'
        '$_numericArgument',
    'an AppSpacing token from theme.dart',
    62,
    [],
  ),
  _Rule(
    'corner radius literals',
    r'\bBorderRadius\s*\.\s*circular\s*\(\s*'
        '$_numericArgument',
    'an AppRadius token from theme.dart',
    67,
    [],
  ),
  _Rule(
    'explicit icon size literals',
    r'\bIcon\s*\('
        '$_iconArgument,'
        r'(?:\s*\w+\s*:'
        '$_iconArgument,)*'
        r'\s*size\s*:\s*'
        '$_numericArgument',
    'an AppIconSize token from theme.dart',
    34,
    [],
  ),
];

const _componentHomes = [
  'lib/widgets.dart',
  'lib/buttons.dart',
  'lib/kpi.dart',
  'lib/nahbar_table.dart',
  'lib/search_select.dart',
  'lib/date_time_fields.dart',
  'lib/filter_bar.dart',
  'lib/editable_list.dart',
  'lib/chat_rooms.dart',
  'lib/chat_visit.dart',
  'lib/chat_emoji.dart',
  'lib/chat_message.dart',
  'lib/chat_timeline.dart',
  'lib/chat_composer.dart',
  'lib/chat_new_room.dart',
];

int _count(_Rule rule) {
  final pattern = RegExp(rule.pattern, dotAll: true, multiLine: true);
  return _sources.entries
      .where((entry) => !rule.home.contains(entry.key))
      .fold(0, (sum, entry) => sum + pattern.allMatches(entry.value).length);
}

/// The part of [source] outside the argument lists of `KpiGrid(`.
String _withoutKpiGrids(String source) {
  var rest = source.replaceAll(RegExp(r'//.*'), '');
  final grid = RegExp(r'(?<![A-Za-z_])KpiGrid\(');
  for (var start = rest.indexOf(grid); start >= 0;) {
    var depth = 0;
    String? quote;
    var end = start + 'KpiGrid'.length;
    for (; end < rest.length; end++) {
      final char = rest[end];
      if (quote != null) {
        if (char == '\\') {
          end++;
        } else if (char == quote) {
          quote = null;
        }
      } else if (char == "'" || char == '"') {
        quote = char;
      } else if (char == '(') {
        depth++;
      } else if (char == ')' && --depth == 0) {
        break;
      }
    }
    rest = rest.replaceRange(start, end + 1, '');
    start = rest.indexOf(grid);
  }
  return rest;
}

/// Statistics that are laid out singly, outside a `KpiGrid`: the open-demand
/// link above the schedule and the forecast card of a client's budget account.
const _kpiCardsOutsideGridBudget = 2;

void main() {
  test('KpiCards are laid out by KpiGrid', () {
    final count = _sources.entries
        .where((entry) => entry.key != 'lib/kpi.dart')
        .fold(
          0,
          (sum, entry) =>
              sum +
              RegExp(r'\bKpiCard\(')
                  .allMatches(_withoutKpiGrids(entry.value))
                  .length,
        );
    expect(
      count,
      _kpiCardsOutsideGridBudget,
      reason:
          'KpiCard( outside KpiGrid( (budget $_kpiCardsOutsideGridBudget): '
          'lay statistics out with KpiGrid from kpi.dart.',
    );
  });

  test('shared components are listed in the UI skill inventory', () {
    final skill = File('../../.claude/skills/ui-components/SKILL.md')
        .readAsStringSync();
    for (final path in _componentHomes) {
      final source = File(path).readAsStringSync();
      for (final match in RegExp(
        r'^class ([A-Z]\w+)',
        multiLine: true,
      ).allMatches(source)) {
        final name = match.group(1)!;
        expect(
          skill.contains('`$name`'),
          isTrue,
          reason:
              'Add $name to the inventory in .claude/skills/ui-components/SKILL.md.',
        );
      }
    }
  });

  for (final rule in _rules) {
    test('${rule.name} stay within budget', () {
      final count = _count(rule);
      expect(
        count,
        lessThanOrEqualTo(rule.budget),
        reason: 'New ${rule.name}: use ${rule.useInstead}.',
      );
      expect(
        count,
        rule.budget,
        reason:
            'Fewer ${rule.name} than budgeted: lower the budget in '
            'test/design_system_lint_test.dart to $count.',
      );
    });
  }
}
