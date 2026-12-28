import 'package:material_ui/material_ui.dart';
import 'package:nahbar/planning_board.dart';
import 'package:nahbar/planning_board_model.dart';
import 'package:widgetbook/widgetbook.dart';

import '../../fixtures.dart';
import '../../use_case.dart';

WidgetbookComponent plusMinusCell() => component('PlusMinusCell', [
  for (final (index, name) in const ['ausgeglichen', 'Minus', 'Plus'].indexed)
    useCase(name, (_) => PlusMinusCell(row: fixtureBoardRows[index])),
]);

WidgetbookComponent demandCard() => component('DemandCard', [
  useCase(
    'mit Einplanen',
    (context) => capped(
      DemandCard(
        card: fixtureDemandCard(),
        onPlan: tapped(context, 'Einplanen'),
      ),
    ),
  ),
  useCase(
    'ziehbar',
    (_) => capped(DemandCard(card: fixtureDemandCard(draggable: true))),
  ),
  useCase(
    'Einplanen im Listenmodus',
    (context) => capped(
      DemandCard(
        card: fixtureDemandCard(draggable: true),
        onSuggest: tapped(context, 'Einplanen'),
      ),
    ),
  ),
  useCase(
    'mit Stammkraft',
    (context) => capped(
      DemandCard(
        card: fixtureDemandCard(carer: thomasKlein.name),
        onPlan: tapped(context, 'Einplanen'),
      ),
    ),
  ),
]);

WidgetbookComponent planningBoard() => component('PlanningBoard', [
  useCase(
    'zwei Wochen',
    (_) => PlanningBoard(
      rows: fixtureBoardRows,
      weekA: boardWeekA,
      weekB: boardWeekB,
    ),
  ),
  useCase(
    'mit Wochenende',
    (_) => PlanningBoard(
      rows: fixtureBoardRows,
      weekA: boardWeekA,
      weekB: boardWeekB,
      showWeekend: true,
    ),
  ),
  useCase(
    'mit Vorschlägen',
    (context) => PlanningBoard(
      rows: fixtureBoardRows,
      weekA: boardWeekA,
      weekB: boardWeekB,
      picked: fixtureDemandCard(draggable: true),
      suggested: {
        for (final (index, cell) in fixtureBoardSuggestions.indexed)
          cell.cellKey: index + 1,
      },
      blocked: {
        boardCellKey(fixtureBoardRows[2].employeeId, true, 4):
            'Überschneidung 09:00',
      },
      onDrop: (_, _, _) => tapped(context, 'Karte abgelegt')(),
    ),
  ),
  useCase(
    'ohne Kräfte',
    (_) => PlanningBoard(rows: const [], weekA: boardWeekA, weekB: boardWeekB),
  ),
]);

WidgetbookComponent planningBoardList() => component('PlanningBoardList', [
  useCase(
    'Woche A',
    (_) => PlanningBoardList(rows: fixtureBoardRows, weekA: true),
  ),
  useCase(
    'Woche B mit gesperrten Tagen',
    (_) => PlanningBoardList(rows: fixtureBoardRows, weekA: false),
  ),
  useCase(
    'mit Wochenende',
    (_) => PlanningBoardList(
      rows: fixtureBoardRows,
      weekA: true,
      showWeekend: true,
    ),
  ),
]);

BoardDrop _drop() => BoardDrop(
  card: fixtureDemandCard(draggable: true),
  row: fixtureBoardRows.first,
  weekA: true,
  weekday: 1,
  intervalWeeks: 1,
);

BoardSuggestion _check({
  bool fits = true,
  List<String> conflicts = const [],
  List<String> warnings = const [],
}) => BoardSuggestion(
  employeeId: fixtureBoardRows.first.employeeId,
  weekA: true,
  weekday: 1,
  rank: fits ? 1 : 0,
  start: '08:00',
  end: '09:30',
  fits: fits,
  conflicts: conflicts,
  warnings: warnings,
);

Widget _dropBar(
  BuildContext context, {
  BoardSuggestion? check,
  bool checking = false,
}) => DropBar(
  drop: _drop(),
  firstDay: boardWeekA,
  check: check,
  checking: checking,
  onRhythm: (_) => tapped(context, 'Rhythmus')(),
  onStart: (_) => tapped(context, 'Beginn')(),
  onConfirm: tapped(context, 'Einplanen'),
  onCancel: tapped(context, 'Abbrechen'),
);

WidgetbookComponent dropBar() => component('DropBar', [
  useCase('passt', (context) => _dropBar(context, check: _check())),
  useCase(
    'mit Warnung',
    (context) => _dropBar(
      context,
      check: _check(warnings: const ['Über der Höchststunden-Grenze']),
    ),
  ),
  useCase(
    'mit Konflikt',
    (context) => _dropBar(
      context,
      check: _check(
        fits: false,
        conflicts: const ['Überschneidung mit 08:30–09:30'],
      ),
    ),
  ),
  useCase('prüft', (context) => _dropBar(context, checking: true)),
]);

WidgetbookComponent moveBar() => component('MoveBar', [
  useCase(
    'Standard',
    (context) => MoveBar(
      drop: fixtureMoveDrop(),
      today: DateTime(2026, 12, 10),
      saving: false,
      problems: const [],
      onFrom: (_) => tapped(context, 'Datum gewählt')(),
      onConfirm: tapped(context, 'Verschieben'),
      onCancel: tapped(context, 'Abbrechen'),
    ),
  ),
  useCase(
    'Konflikt',
    (context) => MoveBar(
      drop: fixtureMoveDrop(),
      today: DateTime(2026, 12, 10),
      saving: false,
      problems: const ['Überschneidung mit einem Einsatz um 09:00'],
      onFrom: (_) => tapped(context, 'Datum gewählt')(),
      onConfirm: tapped(context, 'Verschieben'),
      onCancel: tapped(context, 'Abbrechen'),
    ),
  ),
  useCase(
    'verschiebt',
    (context) => MoveBar(
      drop: fixtureMoveDrop(),
      today: DateTime(2026, 12, 10),
      saving: true,
      problems: const [],
      onFrom: (_) => tapped(context, 'Datum gewählt')(),
      onConfirm: tapped(context, 'Verschieben'),
      onCancel: tapped(context, 'Abbrechen'),
    ),
  ),
]);

WidgetbookComponent suggestionBadge() => component('SuggestionBadge', [
  for (final number in const [1, 5])
    useCase('Nummer $number', (_) => SuggestionBadge(number)),
]);

WidgetbookComponent suggestionPanel() => component('SuggestionPanel', [
  useCase(
    'Standard',
    (context) => capped(
      SuggestionPanel(
        suggestions: fixtureBoardSuggestions,
        rows: fixtureBoardRows,
        loading: false,
        onChoose: (_) => tapped(context, 'Zelle gewählt')(),
        onClose: tapped(context, 'Schließen'),
      ),
    ),
  ),
  useCase(
    'lädt',
    (context) => capped(
      SuggestionPanel(
        suggestions: const [],
        rows: fixtureBoardRows,
        loading: true,
        onChoose: (_) => tapped(context, 'Zelle gewählt')(),
        onClose: tapped(context, 'Schließen'),
      ),
    ),
  ),
  useCase(
    'leer',
    (context) => capped(
      SuggestionPanel(
        suggestions: const [],
        rows: fixtureBoardRows,
        loading: false,
        onChoose: (_) => tapped(context, 'Zelle gewählt')(),
        onClose: tapped(context, 'Schließen'),
      ),
    ),
  ),
  useCase(
    'Fehler',
    (context) => capped(
      SuggestionPanel(
        suggestions: const [],
        rows: fixtureBoardRows,
        loading: false,
        failed: true,
        onChoose: (_) => tapped(context, 'Zelle gewählt')(),
        onClose: tapped(context, 'Schließen'),
      ),
    ),
  ),
]);
