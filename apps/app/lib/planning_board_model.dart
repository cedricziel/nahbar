import 'models.dart';
import 'open_demand_model.dart';
import 'two_weeks_model.dart';

/// The traffic light of the plus and minus hours. The API decides the level
/// (its thresholds live in one place there); the app only maps it to colours.
enum PlusMinusLevel {
  under,
  ok,
  over;

  static PlusMinusLevel parse(String? value) => switch (value) {
    'under' => under,
    'over' => over,
    _ => ok,
  };
}

/// Why a carer cannot be planned on a day. The board never shows the reason of
/// an absence, only that the carer is absent.
enum BoardBlock {
  absent('abwesend'),
  unavailable('nicht verfügbar'),
  notEmployed('nicht beschäftigt');

  const BoardBlock(this.label);
  final String label;

  static BoardBlock? parse(String? value) => switch (value) {
    'absent' => absent,
    'unavailable' => unavailable,
    'not_employed' => notEmployed,
    _ => null,
  };
}

/// One entry of a tour: a visit of a series or a single visit.
class BoardVisit {
  const BoardVisit({
    required this.clientId,
    required this.clientName,
    required this.start,
    required this.end,
    required this.hours,
    this.assignmentId,
    this.visitId,
    this.intervalWeeks = 1,
    this.pairedWith,
  });

  final String clientId;
  final String clientName;

  /// `HH:MM`.
  final String start;
  final String end;
  final double hours;

  /// Set for visits of a series; [visitId] for single visits.
  final String? assignmentId;
  final String? visitId;
  final int intervalWeeks;

  /// First name of the second carer of a double staffing.
  final String? pairedWith;

  /// "Helga Schneider · 2,0 · 10:15–12:15", the way a cell lists it.
  String get label =>
      '$clientName · ${hours.toStringAsFixed(1).replaceAll('.', ',')} · '
      '$start–$end';
}

/// The cell of one carer on one day.
class BoardDay {
  const BoardDay({required this.weekday, this.blocked, this.visits = const []});

  /// 1 = Monday … 7 = Sunday.
  final int weekday;
  final BoardBlock? blocked;
  final List<BoardVisit> visits;
}

/// The planned hours (Ist) of one week of a carer.
class BoardWeek {
  const BoardWeek({required this.istHours, this.overMax = false});

  final double istHours;

  /// Ist above the carer's maximum weekly hours.
  final bool overMax;
}

/// A carer with Soll, Ist of both weeks and the tour of every day.
class BoardRow {
  const BoardRow({
    required this.employeeId,
    required this.name,
    required this.weeklyHours,
    required this.a,
    required this.b,
    required this.plusMinus,
    required this.level,
    required this.daysA,
    required this.daysB,
    this.team = '',
    this.location = '',
    this.employmentType = '',
    this.editable = false,
    this.maxWeeklyHours,
    this.unavailableWeekdays = const [],
    this.planningNote = '',
    this.uneven = false,
  });

  final String employeeId;
  final String name;
  final String team;
  final String location;
  final String employmentType;

  /// Whether the caller may plan this carer: teamleads only their team.
  final bool editable;
  final double weeklyHours;
  final double? maxWeeklyHours;
  final List<int> unavailableWeekdays;
  final String planningNote;
  final BoardWeek a;
  final BoardWeek b;

  /// Ist of both weeks minus twice the Soll.
  final double plusMinus;
  final PlusMinusLevel level;
  final bool uneven;
  final List<BoardDay> daysA;
  final List<BoardDay> daysB;

  /// The days of week A or B.
  List<BoardDay> days({required bool weekA}) => weekA ? daysA : daysB;
}

/// A card of the open demand: an Einsatz that week A leaves uncovered.
class BoardCard {
  const BoardCard({required this.demand, required this.draggable});

  final OpenDemand demand;

  /// Weekly and 14-day rhythms can be laid into a cell; every other rhythm
  /// offers "Einplanen" instead.
  final bool draggable;

  /// "Helga Schneider · vormittags · wöchentlich 1x · 2,0 Std. · 10:00–13:00 ·
  /// Neuss", the way the card reads as one line.
  String get summary => [
    demand.clientName,
    demand.slotName,
    demand.rhythm,
    if (demand.demand.minutes != null)
      '${(demand.demand.minutes! / 60).toStringAsFixed(1).replaceAll('.', ',')} Std.',
    if (demand.timeText.isNotEmpty) demand.timeText,
    if (demand.city.isNotEmpty) demand.city,
  ].join(' · ');

  /// "0 von 1 Besuchen", how much of the need the series cover.
  String get coverage {
    final needed = amountDe(demand.neededVisits);
    return '${amountDe(demand.plannedVisits)} von $needed '
        '${needed == '1' ? 'Besuch' : 'Besuchen'}';
  }
}

/// How a cell judges a card: where the visit would start and end, what speaks
/// against it and for it. A cell that does not [fits] is blocked, named by
/// [conflicts]; [warnings] ask for "Trotzdem anlegen".
class BoardSuggestion {
  const BoardSuggestion({
    required this.employeeId,
    required this.weekA,
    required this.weekday,
    required this.rank,
    required this.start,
    required this.end,
    required this.fits,
    this.detourKm,
    this.detourMinutes,
    this.remainingHours = 0,
    this.conflicts = const [],
    this.warnings = const [],
    this.reasons = const [],
  });

  final String employeeId;
  final bool weekA;

  /// 1 = Monday.
  final int weekday;

  /// 1 for the best cell, 0 for a cell that is blocked.
  final int rank;
  final String start;
  final String end;
  final bool fits;
  final double? detourKm;
  final int? detourMinutes;
  final double remainingHours;
  final List<String> conflicts;
  final List<String> warnings;
  final List<String> reasons;

  /// The key of the cell the suggestion is for, as the cells name themselves.
  String get cellKey => boardCellKey(employeeId, weekA, weekday);

  /// "Petra · Di A · 10:15–12:15 · +4 km · 3 Std. bis Soll": the cell and
  /// what speaks for it, in one line for [name].
  String line(String name) => [
    name.split(' ').first,
    '${weekdayNames[weekday - 1].substring(0, 2)} ${weekA ? 'A' : 'B'}',
    '$start–$end',
    detourKm == null ? 'Weg unbekannt' : '+${amountDe(detourKm!)} km',
    '${amountDe(remainingHours)} Std. bis Soll',
  ].join(' · ');
}

/// The best [limit] cells of the answer, in its order: the ones that fit.
List<BoardSuggestion> bestSuggestions(
  List<BoardSuggestion> cells, {
  int limit = 5,
}) => [
  for (final cell in cells)
    if (cell.fits && cell.rank > 0) cell,
].take(limit).toList();

String boardCellKey(String employeeId, bool weekA, int weekday) =>
    '$employeeId-${weekA ? 'a' : 'b'}-$weekday';

/// The rows and cards a route that changes the plan answers with.
class BoardChanges {
  const BoardChanges({required this.rows, required this.demand});

  /// The rows of the carers that were touched.
  final List<BoardRow> rows;

  /// All open cards.
  final List<BoardCard> demand;
}

/// What a card dropped on a cell asks for: the rhythm (1 = every week, 2 = one
/// week in two, starting in the week of the cell) and the start time.
class BoardDrop {
  const BoardDrop({
    required this.card,
    required this.row,
    required this.weekA,
    required this.weekday,
    required this.intervalWeeks,
    this.start,
  });

  final BoardCard card;
  final BoardRow row;
  final bool weekA;
  final int weekday;
  final int intervalWeeks;

  /// A start time the user chose; null while the board proposes one.
  final String? start;

  /// Only a weekly demand offers the choice of the rhythm.
  bool get choosesRhythm => card.demand.demand.intervalWeeks == 1;

  BoardDrop copyWith({int? intervalWeeks, String? start}) => BoardDrop(
    card: card,
    row: row,
    weekA: weekA,
    weekday: weekday,
    intervalWeeks: intervalWeeks ?? this.intervalWeeks,
    start: start ?? this.start,
  );

  /// The first day the series takes place: the weekday of the cell, in the
  /// weeks the rhythm counts, from [from] on. [weekAStart] is the Monday of
  /// week A.
  DateTime firstDay(DateTime weekAStart, DateTime from) {
    final monday = intervalWeeks == 1 || weekA
        ? weekAStart
        : _plusDays(weekAStart, 7);
    var day = _plusDays(monday, weekday - 1);
    final step = 7 * intervalWeeks;
    while (day.isBefore(from)) {
      day = _plusDays(day, step);
    }
    return day;
  }

  /// The series is valid from today, or from week A if that lies ahead, so
  /// that the card counts as planned in week A.
  DateTime validFrom(DateTime weekAStart, DateTime today) =>
      weekAStart.isAfter(today) ? weekAStart : today;

  /// The Monday of the week the series starts in, for a 14-day rhythm.
  DateTime anchorWeek(DateTime weekAStart) =>
      weekA ? weekAStart : _plusDays(weekAStart, 7);
}

/// An entry of a tour that was picked up to move its series: the cell it
/// stands in and the entry itself.
class BoardMove {
  const BoardMove({
    required this.visit,
    required this.row,
    required this.weekA,
    required this.weekday,
  });

  final BoardVisit visit;
  final BoardRow row;
  final bool weekA;
  final int weekday;

  bool get fortnightly => visit.intervalWeeks == 2;

  /// The first day of the series from [from] on that stands in the cell the
  /// entry was picked up from. [weekAStart] is the Monday of week A.
  DateTime firstDay(DateTime weekAStart, DateTime from) {
    final monday = !fortnightly || weekA
        ? weekAStart
        : _plusDays(weekAStart, 7);
    var day = _plusDays(monday, weekday - 1);
    final step = 7 * visit.intervalWeeks;
    while (day.isBefore(from)) {
      day = _plusDays(day, step);
    }
    return day;
  }
}

/// A [move] let go on a cell: from [from] on the series belongs to the carer
/// of the cell, on its weekday and, if it runs every second week, in its week.
class BoardMoveDrop {
  const BoardMoveDrop({
    required this.move,
    required this.row,
    required this.weekA,
    required this.weekday,
    required this.from,
  });

  final BoardMove move;
  final BoardRow row;
  final bool weekA;
  final int weekday;

  /// The first day the series takes place in its new cell.
  final DateTime from;

  BoardMoveDrop withFrom(DateTime from) => BoardMoveDrop(
    move: move,
    row: row,
    weekA: weekA,
    weekday: weekday,
    from: from,
  );

  /// The Monday of the week a 14-day series counts from.
  DateTime anchorWeek(DateTime weekAStart) =>
      weekA ? weekAStart : _plusDays(weekAStart, 7);
}

DateTime _plusDays(DateTime day, int days) =>
    DateTime(day.year, day.month, day.day + days);

class BoardQuery {
  const BoardQuery({
    required this.week,
    this.team = '',
    this.employmentType = '',
    this.location = '',
  });

  /// A day of the pair the board is looked up for.
  final DateTime week;
  final String team;
  final String employmentType;
  final String location;

  BoardQuery copyWith({
    DateTime? week,
    String? team,
    String? employmentType,
    String? location,
  }) => BoardQuery(
    week: week ?? this.week,
    team: team ?? this.team,
    employmentType: employmentType ?? this.employmentType,
    location: location ?? this.location,
  );
}

class BoardReport {
  const BoardReport({
    required this.weekA,
    required this.weekB,
    required this.rows,
    this.demand = const [],
    this.hiddenWeekendVisits = 0,
    this.teams = const [],
    this.locations = const [],
  });

  /// Mondays of the two weeks.
  final DateTime weekA;
  final DateTime weekB;
  final List<BoardRow> rows;
  final List<BoardCard> demand;

  /// Visits on Saturdays and Sundays, which count towards Ist but are not
  /// shown until the weekend is switched on.
  final int hiddenWeekendVisits;
  final List<String> teams;
  final List<String> locations;

  /// The report with the rows of [changes] in place of those of the same
  /// carers and its cards in place of the open ones.
  BoardReport withChanges(BoardChanges changes) {
    final changed = {for (final row in changes.rows) row.employeeId: row};
    return BoardReport(
      weekA: weekA,
      weekB: weekB,
      rows: [for (final row in rows) changed[row.employeeId] ?? row],
      demand: changes.demand,
      hiddenWeekendVisits: hiddenWeekendVisits,
      teams: teams,
      locations: locations,
    );
  }
}

/// The board computed from the local employees and series, for the demo
/// session: tours come from the series that run on each day, Ist is their
/// length, and no day is blocked and no demand open.
BoardReport demoBoard(
  List<Employee> employees,
  List<Assignment> series,
  BoardQuery query,
) {
  final weekA = weekPairStart(query.week);
  final weekB = DateTime(weekA.year, weekA.month, weekA.day + 7);
  BoardDay dayOf(Employee e, DateTime day) {
    final visits = <BoardVisit>[];
    for (final s in series.where((s) => s.employeeId == e.id)) {
      final from = DateTime.tryParse(s.validFrom);
      final to = DateTime.tryParse(s.validTo);
      final inside =
          (from == null || !day.isBefore(from)) &&
          (to == null || !day.isAfter(to));
      if (!inside || !s.rhythm.runsOn(day, from ?? weekA)) continue;
      visits.add(
        BoardVisit(
          clientId: s.clientId ?? '',
          clientName: s.clientName,
          start: s.start,
          end: s.end,
          hours: (_minutes(s.end) - _minutes(s.start)) / 60,
          assignmentId: s.id,
        ),
      );
    }
    visits.sort((x, y) => x.start.compareTo(y.start));
    return BoardDay(weekday: day.weekday, visits: visits);
  }

  List<BoardDay> daysOf(Employee e, DateTime monday) => [
    for (var i = 0; i < 7; i++)
      dayOf(e, DateTime(monday.year, monday.month, monday.day + i)),
  ];
  double ist(List<BoardDay> days) => round2(
    days.fold(0.0, (sum, d) => sum + d.visits.fold(0.0, (s, v) => s + v.hours)),
  );

  final rows = <BoardRow>[];
  for (final e in employees) {
    if (!e.active ||
        (query.team.isNotEmpty && e.team != query.team) ||
        (query.employmentType.isNotEmpty &&
            e.employmentType != query.employmentType) ||
        (query.location.isNotEmpty && e.location != query.location)) {
      continue;
    }
    final daysA = daysOf(e, weekA);
    final daysB = daysOf(e, weekB);
    final a = ist(daysA);
    final b = ist(daysB);
    final plusMinus = round2(a + b - 2 * e.weeklyHours);
    rows.add(
      BoardRow(
        employeeId: e.id,
        name: e.name,
        team: e.team,
        location: e.location,
        employmentType: e.employmentType,
        editable: true,
        weeklyHours: e.weeklyHours,
        a: BoardWeek(istHours: a),
        b: BoardWeek(istHours: b),
        plusMinus: plusMinus,
        level: plusMinus < -1
            ? PlusMinusLevel.under
            : plusMinus > 1
            ? PlusMinusLevel.over
            : PlusMinusLevel.ok,
        uneven: (a - b).abs() > unevenAboveHours,
        daysA: daysA,
        daysB: daysB,
      ),
    );
  }
  List<String> options(String Function(Employee) of) => {
    for (final e in employees.where((e) => e.active))
      if (of(e).isNotEmpty) of(e),
  }.toList()..sort();
  return BoardReport(
    weekA: weekA,
    weekB: weekB,
    rows: rows,
    teams: options((e) => e.team),
    locations: options((e) => e.location),
  );
}

int _minutes(String time) {
  final parts = time.split(':');
  return int.parse(parts[0]) * 60 + int.parse(parts[1]);
}
