import 'package:nahbar_widgetbook/catalog.dart';
import 'package:widgetbook/widgetbook.dart';

/// Where the inventory lives; the tests run in `apps/widgetbook`.
const inventoryPath = '../../.claude/skills/ui-components/SKILL.md';

/// Companion types of the inventory that have no picture of their own, each
/// with the component whose use cases show it.
const shownBy = {
  'ButtonSize': 'AppButton',
  'ButtonTone': 'AppButton',
  'NahbarTableColumn': 'NahbarTable',
  'TimelineRow': 'DayTimeline',
  'TimelineBar': 'DayTimeline',
  'SollIstRow': 'SollIstTable',
  'QuickPick': 'QuickPickChips',
  'CareSlotDraft': 'CareSlotList',
  'EditableListItem': 'EditableList',
  'LegendEntry': 'Legend',
  'DropBar': 'PlanningBoard',
  'KpiDelta': 'KpiCard',
  'KpiLayout': 'KpiCard',
  'KpiDirection': 'KpiCard',
  'ViewSegment': 'ViewSwitch',
  'textField': 'FormDialog',
  'dropdownField': 'FormDialog',
  'SignatureDialog': 'showSignatureDialog',
};

/// Fewer identifiers than this mean the table format was not recognised.
const minimumIdentifiers = 20;

/// The identifiers in the first column of the table under `## Inventory`,
/// without type arguments (`SearchSelect<T>` becomes `SearchSelect`).
List<String> inventoryIdentifiers(String skill) {
  final section = RegExp(
    r'^## Inventory\s*$(.*?)(?=^## |(?![\s\S]))',
    multiLine: true,
    dotAll: true,
  ).firstMatch(skill)?.group(1);
  if (section == null) return const [];
  final identifiers = <String>[];
  for (final line in section.split('\n')) {
    if (!line.startsWith('|')) continue;
    final cells = line.split('|');
    if (cells.length < 3 || cells[1].contains('---')) continue;
    for (final match in RegExp(r'`([^`]+)`').allMatches(cells[1])) {
      identifiers.add(match.group(1)!.replaceAll(RegExp(r'<.*>'), ''));
    }
  }
  return identifiers;
}

/// What is wrong between the [skill] inventory and the catalog's [components];
/// empty when they agree.
List<String> inventoryProblems(
  String skill,
  Iterable<WidgetbookComponent> components, {
  Map<String, String> companions = shownBy,
}) {
  final inventory = inventoryIdentifiers(skill);
  if (inventory.length < minimumIdentifiers) {
    return [
      'Das Tabellenformat des Inventars wurde nicht erkannt: nur '
          '${inventory.length} Bezeichner gefunden, erwartet mindestens '
          '$minimumIdentifiers.',
    ];
  }
  final catalog = {for (final c in components) c.name: c};
  final problems = <String>[];
  for (final name in inventory) {
    if (!catalog.containsKey(name) && !companions.containsKey(name)) {
      problems.add('`$name` fehlt im Katalog.');
    }
  }
  for (final name in catalog.keys) {
    if (!inventory.contains(name)) problems.add('`$name` fehlt im Inventar.');
  }
  for (final MapEntry(key: companion, value: shown) in companions.entries) {
    if (!inventory.contains(companion)) {
      problems.add(
        '`$companion` steht in der Ausnahmeliste, aber nicht mehr im Inventar.',
      );
    } else if (!catalog.containsKey(shown)) {
      problems.add(
        '`$companion` soll von `$shown` gezeigt werden, die im Katalog fehlt.',
      );
    }
  }
  for (final component in catalog.values) {
    if (component.useCases.isEmpty) {
      problems.add('`${component.name}` hat keinen Anwendungsfall.');
    }
  }
  return problems;
}

/// The components of the real catalog.
Iterable<WidgetbookComponent> get catalogComponents => componentsOf(catalog);
