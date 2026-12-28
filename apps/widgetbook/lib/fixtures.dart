import 'dart:convert';
import 'dart:typed_data';

import 'package:nahbar/care_demand_model.dart';
import 'package:nahbar/demo_data.dart';
import 'package:nahbar/models.dart';
import 'package:nahbar/open_demand_model.dart';
import 'package:nahbar/planning_board_model.dart';

/// Fixed day of every use case, so weeks and months render the same on each
/// open: Monday, 7 December 2026.
final stichtag = DateTime(2026, 12, 7);

/// Anna Berger, Düsseldorf: the first person of the demo data.
Client get annaBerger => demoClients().first;

/// A second client for lists, taken from the same demo data.
Client get helmutKrause => demoClients()[1];

/// A carer from the demo data.
Employee get thomasKlein => demoEmployees()[1];

/// Everybody the fixtures show, by full name. The fixture test holds each to
/// the demo data: a public page names no real person.
List<String> get fixturePersonNames => [
  annaBerger.name,
  helmutKrause.name,
  thomasKlein.name,
];

/// Every name the demo data knows.
Set<String> get demoPersonNames => {
  for (final client in demoClients()) client.name,
  for (final employee in demoEmployees()) employee.name,
};

/// A tiny teal picture, the stand-in for a client's photo.
final Uint8List demoPhoto = base64Decode(
  'iVBORw0KGgoAAAANSUhEUgAAAAgAAAAICAIAAABLbSncAAAAEUlEQVR4nGPgL8vDihiGlgQApWE8wfekj3cAAAAASUVORK5CYII=',
);

/// Carers of the planning fixtures: the first four of the demo data.
List<Employee> get fixtureCarers => demoEmployees().take(4).toList();

/// Absences of the year planner, dated in December 2026.
List<Absence> get fixtureAbsences => [
  Absence(
    id: 'a1',
    employeeName: thomasKlein.name,
    type: 'vacation',
    start: DateTime(2026, 12, 21),
    end: DateTime(2026, 12, 31),
    days: 7,
    status: 'approved',
  ),
  Absence(
    id: 'a2',
    employeeName: fixtureCarers[2].name,
    type: 'sick',
    start: DateTime(2026, 12, 2),
    end: DateTime(2026, 12, 4),
    days: 3,
    status: 'approved',
  ),
  Absence(
    id: 'a3',
    employeeName: fixtureCarers[0].name,
    type: 'vacation',
    start: DateTime(2026, 12, 14),
    end: DateTime(2026, 12, 18),
    days: 5,
    status: 'requested',
  ),
  Absence(
    id: 'a4',
    employeeName: fixtureCarers[3].name,
    type: 'other',
    start: DateTime(2026, 12, 10),
    end: DateTime(2026, 12, 10),
    days: 1,
    status: 'approved',
  ),
];

/// The holiday name of a day of December 2026, or null.
String? fixtureHoliday(DateTime day) => switch ((day.month, day.day)) {
  (12, 25) => '1. Weihnachtstag',
  (12, 26) => '2. Weihnachtstag',
  (1, 1) => 'Neujahr',
  _ => null,
};

/// The two weeks of the planning board: week A starts on Monday, 30 November.
final boardWeekA = DateTime(2026, 11, 30);
final boardWeekB = DateTime(2026, 12, 7);

BoardVisit _boardVisit(Client client, String start, String end, double hours) =>
    BoardVisit(
      clientId: client.id,
      clientName: client.name,
      start: start,
      end: end,
      hours: hours,
    );

List<BoardDay> _boardDays(List<BoardDay> workdays) => [
  ...workdays,
  for (var weekday = workdays.length + 1; weekday <= 7; weekday++)
    BoardDay(weekday: weekday),
];

/// Three carers of the planning board, one per traffic-light level, with a
/// blocked day in the second week.
List<BoardRow> get fixtureBoardRows {
  final carers = fixtureCarers;
  final tour = [
    for (var weekday = 1; weekday <= 4; weekday++)
      BoardDay(
        weekday: weekday,
        visits: [
          _boardVisit(annaBerger, '08:30', '10:00', 1.5),
          _boardVisit(helmutKrause, '10:30', '12:00', 1.5),
        ],
      ),
  ];
  return [
    BoardRow(
      employeeId: carers[0].id,
      name: carers[0].name,
      weeklyHours: 12,
      a: const BoardWeek(istHours: 12),
      b: const BoardWeek(istHours: 12),
      plusMinus: 0,
      level: PlusMinusLevel.ok,
      daysA: _boardDays(tour),
      daysB: _boardDays(tour),
      team: 'Düsseldorf',
      editable: true,
    ),
    BoardRow(
      employeeId: carers[1].id,
      name: carers[1].name,
      weeklyHours: 20,
      a: const BoardWeek(istHours: 12),
      b: const BoardWeek(istHours: 9),
      plusMinus: -19,
      level: PlusMinusLevel.under,
      daysA: _boardDays(tour),
      daysB: _boardDays([
        BoardDay(
          weekday: 1,
          visits: [_boardVisit(annaBerger, '08:30', '10:00', 1.5)],
        ),
        const BoardDay(weekday: 2, blocked: BoardBlock.absent),
        const BoardDay(weekday: 3, blocked: BoardBlock.absent),
      ]),
      team: 'Düsseldorf',
      editable: true,
    ),
    BoardRow(
      employeeId: carers[2].id,
      name: carers[2].name,
      weeklyHours: 8,
      a: const BoardWeek(istHours: 12, overMax: true),
      b: const BoardWeek(istHours: 12),
      plusMinus: 8,
      level: PlusMinusLevel.over,
      daysA: _boardDays(tour),
      daysB: _boardDays(tour),
      team: 'Essen',
      editable: true,
    ),
  ];
}

/// An open Einsatz of Anna Berger: two visits a week needed, one planned.
BoardCard fixtureDemandCard({bool draggable = false, String? carer}) =>
    BoardCard(
      draggable: draggable,
      demand: OpenDemand(
        clientId: annaBerger.id,
        clientName: annaBerger.name,
        city: annaBerger.city,
        demand: const CareDemand(visits: 2, intervalWeeks: 1, minutes: 90),
        neededVisits: 2,
        plannedVisits: 1,
        neededMinutes: 180,
        plannedMinutes: 90,
        slotId: 'slot1',
        slotLabel: 'Morgens',
        timeFrom: '08:00',
        timeTo: '10:00',
        employeeName: carer,
      ),
    );

/// The first entry of the first carer's Monday, moved to Wednesday of week B
/// of the second carer.
BoardMoveDrop fixtureMoveDrop() => BoardMoveDrop(
  move: BoardMove(
    visit: fixtureBoardRows[0].daysA.first.visits.first,
    row: fixtureBoardRows[0],
    weekA: true,
    weekday: 1,
  ),
  row: fixtureBoardRows[1],
  weekA: false,
  weekday: 3,
  from: DateTime(2027, 1, 5),
);

/// Three cells that fit the card, for the carers of the board.
List<BoardSuggestion> get fixtureBoardSuggestions {
  final rows = fixtureBoardRows;
  BoardSuggestion cell(int index, bool weekA, int weekday, String start) =>
      BoardSuggestion(
        employeeId: rows[index].employeeId,
        weekA: weekA,
        weekday: weekday,
        start: start,
        end: '12:15',
        fits: true,
        detourKm: index == 2 ? null : 4.0 + index,
        remainingHours: 3.0 - index,
        reasons: [
          index == 1 ? 'Stammkraft' : 'noch nie bei diesem Kunden',
          'passt $start–12:15',
          index == 2 ? 'Weg unbekannt' : '+${4 + index} km Umweg',
          '${3 - index} Std. bis Soll',
        ],
        warnings: index == 2 ? const ['Über dem Soll der Woche'] : const [],
      );
  return [
    cell(1, true, 2, '10:15'),
    cell(0, true, 4, '10:00'),
    cell(2, false, 1, '10:30'),
  ];
}
