import 'package:material_ui/material_ui.dart';
import 'package:nahbar/day_timeline.dart';
import 'package:nahbar/widgets.dart';
import 'package:widgetbook/widgetbook.dart';

import '../../fixtures.dart';
import '../../use_case.dart';

DateTime _at(int hour, int minute) =>
    DateTime(stichtag.year, stichtag.month, stichtag.day, hour, minute);

TimelineBar _bar(
  String id,
  TimelineBarKind kind,
  DateTime start,
  DateTime end, {
  String label = '',
  bool muted = false,
  bool open = false,
  bool highlighted = false,
  bool reviewed = false,
  String besonderheit = '',
  VoidCallback? onTap,
}) => TimelineBar(
  id: id,
  kind: kind,
  start: start,
  end: end,
  label: label,
  tooltip: label,
  muted: muted,
  open: open,
  highlighted: highlighted,
  reviewed: reviewed,
  besonderheit: besonderheit,
  onTap: onTap,
);

TimelineRow _plainRow() => TimelineRow(
  id: thomasKlein.id,
  title: thomasKlein.name,
  workPlan: [_bar('wp', TimelineBarKind.workPlan, _at(8, 30), _at(12, 0))],
  workActual: [_bar('wa', TimelineBarKind.workActual, _at(8, 32), _at(12, 50))],
  plan: [
    _bar(
      'p1',
      TimelineBarKind.plan,
      _at(8, 30),
      _at(10, 0),
      label: 'Anna Berger',
    ),
    _bar(
      'p2',
      TimelineBarKind.plan,
      _at(10, 30),
      _at(12, 0),
      label: 'Helmut Krause',
    ),
  ],
  actual: [
    _bar(
      'a1',
      TimelineBarKind.actual,
      _at(8, 32),
      _at(10, 1),
      label: 'Anna Berger',
    ),
    _bar(
      'a2',
      TimelineBarKind.actual,
      _at(10, 30),
      _at(11, 55),
      label: 'Helmut Krause',
    ),
  ],
);

TimelineRow _markedRow(BuildContext context) => TimelineRow(
  id: fixtureCarers[2].id,
  title: fixtureCarers[2].name,
  marks: [StatusChip.doubleStaffed(thomasKlein.firstName)],
  plan: [
    _bar(
      'p1',
      TimelineBarKind.plan,
      _at(8, 0),
      _at(9, 30),
      label: 'Anna Berger',
    ),
    _bar(
      'p2',
      TimelineBarKind.plan,
      _at(10, 0),
      _at(11, 0),
      label: 'Helmut Krause',
    ),
    _bar(
      'p3',
      TimelineBarKind.plan,
      _at(13, 0),
      _at(14, 30),
      label: 'Maria Schulte',
    ),
    _bar(
      'p4',
      TimelineBarKind.plan,
      _at(15, 0),
      _at(16, 0),
      label: 'Günther Weber',
    ),
  ],
  actual: [
    _bar(
      'a1',
      TimelineBarKind.actual,
      _at(8, 0),
      _at(9, 30),
      label: 'Anna Berger',
      reviewed: true,
      onTap: tapped(context, 'Einsatz geöffnet'),
    ),
    _bar(
      'a2',
      TimelineBarKind.actual,
      _at(10, 0),
      _at(11, 0),
      label: 'Helmut Krause',
      muted: true,
    ),
    _bar(
      'a3',
      TimelineBarKind.actual,
      _at(13, 0),
      _at(15, 10),
      label: 'Maria Schulte',
      highlighted: true,
    ),
    _bar(
      'a4',
      TimelineBarKind.actual,
      _at(15, 0),
      _at(16, 0),
      label: 'Günther Weber',
      open: true,
      besonderheit: 'Büro: Schlüssel beim Nachbarn · Kraft: Tür war offen',
    ),
  ],
);

TimelineRow _draggableRow(BuildContext context) => TimelineRow(
  id: thomasKlein.id,
  title: thomasKlein.name,
  actual: [
    TimelineBar(
      id: 'a1',
      kind: TimelineBarKind.actual,
      start: _at(8, 30),
      end: _at(10, 0),
      label: 'Anna Berger',
      onChangeTimes: (_, _) async => tapped(context, 'Zeiten gezogen')(),
    ),
  ],
);

WidgetbookComponent dayTimeline() => component('DayTimeline', [
  useCase(
    'Soll und Ist',
    (_) => DayTimeline(day: stichtag, rows: [_plainRow()]),
  ),
  useCase(
    'alle Markierungen',
    (context) =>
        DayTimeline(day: stichtag, rows: [_markedRow(context), _plainRow()]),
  ),
  useCase(
    'Ist ziehen',
    (context) => DayTimeline(
      day: stichtag,
      // The fixtures' day may still lie ahead, and no bar moves then.
      now: DateTime(stichtag.year, stichtag.month, stichtag.day + 1),
      rows: [_draggableRow(context)],
    ),
  ),
  useCase('ohne Einsätze', (_) => DayTimeline(day: stichtag, rows: const [])),
]);
