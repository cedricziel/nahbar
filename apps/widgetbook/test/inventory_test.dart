import 'dart:io';

import 'package:flutter_test/flutter_test.dart';
import 'package:widgetbook/widgetbook.dart';

import 'support/inventory.dart';

/// An inventory table with [names] in its first column.
String _inventory(Iterable<String> names) => [
  '## Inventory',
  '',
  '| Component | Home | What it is for |',
  '| --- | --- | --- |',
  for (final name in names) '| `$name` | `widgets.dart` | text |',
  '',
  '## Layout tokens',
].join('\n');

WidgetbookComponent _component(String name, {bool useCase = true}) =>
    WidgetbookComponent(
      name: name,
      useCases: [
        if (useCase)
          WidgetbookUseCase(
            name: 'Standard',
            builder: (_) => const Object() as dynamic,
          ),
      ],
    );

void main() {
  final names = [for (final c in catalogComponents) c.name];
  final companions = shownBy.keys;

  test('the inventory of the skill and the catalog agree', () {
    final skill = File(inventoryPath).readAsStringSync();

    expect(inventoryProblems(skill, catalogComponents), isEmpty);
  });

  test('a new inventory entry without a use case fails and names it', () {
    final skill = _inventory([...names, ...companions, 'WeekPairStepperX']);

    expect(inventoryProblems(skill, catalogComponents), [
      '`WeekPairStepperX` fehlt im Katalog.',
    ]);
  });

  test('the real WeekPairStepper is part of the catalog', () {
    expect(names, contains('WeekPairStepper'));
    final withoutIt = catalogComponents.where(
      (c) => c.name != 'WeekPairStepper',
    );
    final skill = _inventory([...names, ...companions]);

    expect(
      inventoryProblems(skill, withoutIt),
      contains('`WeekPairStepper` fehlt im Katalog.'),
    );
  });

  test('a catalog component missing in the inventory fails and names it', () {
    final skill = _inventory([...names, ...companions]);
    final catalogWithExtra = [
      ...catalogComponents,
      _component('StundenBalken'),
    ];

    expect(inventoryProblems(skill, catalogWithExtra), [
      '`StundenBalken` fehlt im Inventar.',
    ]);
  });

  test('a companion type needs no use case of its own', () {
    final skill = _inventory([...names, 'NahbarTableColumn']);

    expect(
      inventoryProblems(
        skill,
        catalogComponents,
        companions: const {'NahbarTableColumn': 'NahbarTable'},
      ),
      isEmpty,
    );
  });

  test('an exception that left the inventory fails', () {
    final skill = _inventory(names);

    expect(
      inventoryProblems(
        skill,
        catalogComponents,
        companions: const {'NahbarTableColumn': 'NahbarTable'},
      ),
      [
        '`NahbarTableColumn` steht in der Ausnahmeliste, aber nicht mehr im Inventar.',
      ],
    );
  });

  test('a component without a use case fails', () {
    final skill = _inventory([...names, 'Leer', ...companions]);
    final empty = [...catalogComponents, _component('Leer', useCase: false)];

    expect(inventoryProblems(skill, empty), [
      '`Leer` hat keinen Anwendungsfall.',
    ]);
  });

  test('an unreadable inventory fails with a hint on the table format', () {
    final problems = inventoryProblems(
      '## Inventory\n\nKeine Tabelle mehr, nur `PageHeader` und `KpiCard`.',
      catalogComponents,
    );

    expect(problems, hasLength(1));
    expect(problems.single, contains('Tabellenformat des Inventars'));
  });

  test('type arguments of an identifier are dropped', () {
    expect(inventoryIdentifiers(_inventory(['SearchSelect<T>'])), [
      'SearchSelect',
    ]);
  });
}
