import 'package:nahbar/care_demand_model.dart';
import 'package:nahbar/care_slot_list.dart';
import 'package:nahbar/models.dart';
import 'package:widgetbook/widgetbook.dart';

import '../../fixtures.dart';
import '../../use_case.dart';

Client _single() => annaBerger.withCareDemand(
  const CareDemand(visits: 2, intervalWeeks: 1, minutes: 90),
);

Client _several() => annaBerger.withCareSlots([
  const CareSlot(
    id: 'slot1',
    position: 1,
    label: 'Morgens',
    demand: CareDemand(visits: 2, intervalWeeks: 1, minutes: 90),
    timeFrom: '08:00',
    timeTo: '10:00',
  ),
  CareSlot(
    id: 'slot2',
    position: 2,
    label: 'Nachmittags',
    demand: const CareDemand(visits: 1, intervalWeeks: 1, minutes: 60),
    timeFrom: '15:00',
    timeTo: '17:00',
    employeeId: thomasKlein.id,
    employeeName: thomasKlein.name,
  ),
]);

WidgetbookComponent careSlotList() => component('CareSlotList', [
  useCase('ein Einsatz', (_) => CareSlotList(client: _single(), canEdit: true)),
  useCase(
    'mehrere Einsätze',
    (_) => CareSlotList(client: _several(), canEdit: true),
  ),
  useCase('nur lesen', (_) => CareSlotList(client: _several(), canEdit: false)),
]);
