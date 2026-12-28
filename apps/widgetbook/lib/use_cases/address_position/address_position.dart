import 'package:nahbar/address_position.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/models.dart';
import 'package:widgetbook/widgetbook.dart';

import '../../use_case.dart';

final _demo = AppState()..openDemo();

WidgetbookUseCase _status(
  String name,
  PositionStatus status, {
  PositionOwner owner = PositionOwner.client,
}) => useCase(
  name,
  (_) => capped(
    AddressPosition(owner: owner, id: 'demo', status: status, state: _demo),
  ),
);

WidgetbookComponent addressPosition() => component('AddressPosition', [
  _status('gefunden', PositionStatus.found),
  _status('von Hand gesetzt', PositionStatus.manual),
  _status('noch nicht ermittelt', PositionStatus.open),
  _status('nicht gefunden', PositionStatus.notFound),
  _status('mehrdeutig', PositionStatus.ambiguous),
  _status(
    'außerhalb von NRW',
    PositionStatus.outside,
    owner: PositionOwner.employee,
  ),
]);

WidgetbookComponent addressPositionDialog() =>
    component('AddressPositionDialog', [
      useCase(
        'Standard',
        (_) => capped(
          AddressPositionDialog(
            owner: PositionOwner.client,
            id: 'demo',
            state: _demo,
          ),
          maxWidth: 520,
        ),
      ),
    ]);
