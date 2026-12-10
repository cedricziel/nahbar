import 'package:nahbar/day_review_table.dart';
import 'package:nahbar/visit_review_model.dart';
import 'package:widgetbook/widgetbook.dart';

import '../../fixtures.dart';
import '../../use_case.dart';

DateTime _at(int hour, int minute) =>
    DateTime(stichtag.year, stichtag.month, stichtag.day, hour, minute);

ReviewVisit _visit(
  String id,
  String client,
  String carer,
  DateTime start,
  DateTime end, {
  String status = 'completed',
  DateTime? actualStart,
  DateTime? actualEnd,
  double? km,
  String notes = '',
}) => ReviewVisit(
  id: id,
  clientName: client,
  employeeName: carer,
  serviceName: 'Einzelbetreuung',
  status: status,
  plannedStart: start,
  plannedEnd: end,
  actualStart: actualStart,
  actualEnd: actualEnd,
  km: km,
  notes: notes,
);

List<ReviewVisit> _visits() => [
  _visit(
    'r1',
    annaBerger.name,
    thomasKlein.name,
    _at(8, 30),
    _at(10, 0),
    actualStart: _at(8, 32),
    actualEnd: _at(10, 1),
    km: 4.2,
  ),
  _visit(
    'r2',
    helmutKrause.name,
    thomasKlein.name,
    _at(10, 30),
    _at(12, 0),
    actualStart: _at(10, 30),
    actualEnd: _at(11, 20),
    km: 6.8,
  ),
  _visit(
    'r3',
    annaBerger.name,
    fixtureCarers[2].name,
    _at(13, 0),
    _at(14, 30),
    status: 'cancelled',
  ),
  _visit(
    'r4',
    helmutKrause.name,
    fixtureCarers[2].name,
    _at(15, 0),
    _at(16, 0),
    status: 'in_progress',
    actualStart: _at(15, 2),
  ),
  _visit(
    'r5',
    annaBerger.name,
    fixtureCarers[3].name,
    _at(9, 0),
    _at(10, 0),
    actualStart: _at(9, 0),
    actualEnd: _at(10, 0),
    km: 2.5,
    notes: 'Spaziergang an der Düssel, gute Stimmung.',
  ),
];

WidgetbookComponent sollIstTable() => component('SollIstTable', [
  useCase(
    'Soll und Ist',
    (context) => SollIstTable(
      visits: _visits(),
      day: stichtag,
      onOpen: (visit) => tapped(context, visit.clientName)(),
      save: (file) async => tapped(context, '${file.name} gespeichert')(),
    ),
    scroll: false,
  ),
  useCase(
    'ohne Einsätze',
    (context) => SollIstTable(
      visits: const [],
      day: stichtag,
      onOpen: (visit) => tapped(context, visit.clientName)(),
    ),
    scroll: false,
  ),
]);
