import 'models.dart';

/// The criteria narrowing the week view. It lives in the URL query, so a
/// filtered view can be reloaded and shared.
class ScheduleFilter {
  const ScheduleFilter([this._values = const {}]);

  /// Keeps only the known, non-empty criteria of a URL query. A query without
  /// a team starts on [defaultTeam], the team the session starts on.
  factory ScheduleFilter.fromQuery(
    Map<String, String> query, {
    String defaultTeam = '',
  }) => ScheduleFilter({
    if (defaultTeam.isNotEmpty) 'team': defaultTeam,
    for (final key in keys)
      if (query[key] case final value? when value.isNotEmpty) key: value,
  });

  /// `team` and `employee` pick rows, `client`, `service` (by name) and
  /// `status` (draft, published, changed) pick slots.
  static const keys = ['team', 'employee', 'client', 'service', 'status'];

  final Map<String, String> _values;

  String? operator [](String key) => _values[key];

  bool get isActive => _values.isNotEmpty;

  int get count => _values.length;

  bool get hasSlotFilters =>
      _values.keys.any((key) => !const ['team', 'employee'].contains(key));

  Map<String, String> toQuery() => Map.of(_values);

  /// Sets one criterion, or clears it when [value] is null.
  ScheduleFilter set(String key, String? value) {
    final next = Map.of(_values)..remove(key);
    if (value != null) next[key] = value;
    return ScheduleFilter(next);
  }

  bool matchesEmployee(Employee employee) =>
      (this['team'] == null || employee.team == this['team']) &&
      (this['employee'] == null || employee.id == this['employee']);

  bool matchesSlot(Assignment slot) =>
      (this['client'] == null || slot.clientId == this['client']) &&
      (this['service'] == null || slot.serviceName == this['service']) &&
      (this['status'] == null || slot.publishState == this['status']);
}
