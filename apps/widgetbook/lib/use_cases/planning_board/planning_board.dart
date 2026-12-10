import 'package:nahbar/planning_board.dart';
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
