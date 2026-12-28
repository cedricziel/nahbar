import 'package:material_ui/material_ui.dart';

import '../app_state.dart';
import '../care_demand_model.dart';
import '../date_time_fields.dart';
import '../models.dart';
import '../search_select.dart';
import '../series_pattern.dart';
import '../series_rhythm_fields.dart';
import '../theme.dart';
import '../form_dialog.dart';

const careMinutesMessage =
    'Die Dauer je Besuch muss zwischen $minCareMinutes und '
    '$maxCareMinutes Minuten liegen.';
const careVisitsMessage = 'Gib 1 bis $maxCareVisits Besuche je Woche an.';

enum CareRhythm { none, weekly, daily, monthly, onDemand }

String careWishDaysMessage(int visits) =>
    'Bitte genau $visits Wunschtage wählen oder keine';

/// The fields of a care demand, for the dialog of the client page and the
/// dialog for a new client. A widget owns an instance, calls [dispose] and
/// puts [fields] into its form.
class CareDemandDraft {
  CareDemandDraft([CareDemand? demand])
    : rhythm = switch (demand?.pattern) {
        'daily' => CareRhythm.daily,
        'monthly' => CareRhythm.monthly,
        'on_demand' => CareRhythm.onDemand,
        _ =>
          demand?.visits != null || demand?.intervalWeeks != null
              ? CareRhythm.weekly
              : CareRhythm.none,
      },
      intervalWeeks = demand?.intervalWeeks ?? 1,
      weekdays = [...?demand?.weekdays],
      series = _seriesOf(demand),
      visits = TextEditingController(text: '${demand?.visits ?? 1}'),
      minutes = TextEditingController(text: demand?.minutes?.toString() ?? ''),
      needsTwo = demand?.needsTwo ?? false,
      serviceTypeId = demand?.serviceTypeId;

  static SeriesRhythm _seriesOf(CareDemand? demand) {
    final pattern = demand?.pattern ?? '';
    return SeriesRhythm(
      1,
      null,
      pattern: pattern == 'daily' || pattern == 'monthly' ? pattern : 'weekly',
      dailyKind: demand?.dailyKind.isNotEmpty == true
          ? demand!.dailyKind
          : dailyEveryN,
      intervalDays: demand?.intervalDays ?? 1,
      monthOrdinal: demand?.monthOrdinal ?? 1,
      monthWeekday: demand?.weekday ?? 1,
      skipHolidays: demand?.skipHolidays ?? false,
    );
  }

  CareRhythm rhythm;
  int intervalWeeks;

  /// The wish days of a weekly rhythm, 1 (Monday) to 7; none or as many as
  /// visits.
  List<int> weekdays;

  /// The daily or monthly pattern, and "Nicht an Feiertagen" of every pattern.
  SeriesRhythm series;
  String? serviceTypeId;

  /// The client needs two carers at every visit.
  bool needsTwo;
  final TextEditingController visits;
  final TextEditingController minutes;

  void dispose() {
    visits.dispose();
    minutes.dispose();
  }

  int? get _visits => int.tryParse(visits.text.trim());
  int? get _minutes => int.tryParse(minutes.text.trim());

  /// Field name to message of what cannot be saved; keys match the API's.
  Map<String, String> get problems {
    final count = _visits;
    final countOk = count != null && count >= 1 && count <= maxCareVisits;
    return {
      if (rhythm == CareRhythm.weekly && !countOk)
        'careDemand.visits': careVisitsMessage,
      if (rhythm == CareRhythm.weekly &&
          countOk &&
          weekdays.isNotEmpty &&
          weekdays.length != count)
        'careDemand.weekdays': careWishDaysMessage(count),
      if (minutes.text.trim().isNotEmpty &&
          (_minutes == null ||
              _minutes! < minCareMinutes ||
              _minutes! > maxCareMinutes))
        'careDemand.minutes': careMinutesMessage,
    };
  }

  /// The catalog entries to choose from: the active ones and the one the
  /// demand already has, which may have been switched off since.
  List<ServiceType> get _choices => [
    for (final item in appState.serviceTypes)
      if (item.active || item.id == serviceTypeId) item,
  ];

  /// What the fields say; null while they are all empty.
  CareDemand? get demand {
    final service = _choices.where((s) => s.id == serviceTypeId).firstOrNull;
    final weekly = rhythm == CareRhythm.weekly;
    final daily = rhythm == CareRhythm.daily;
    final monthly = rhythm == CareRhythm.monthly;
    final result = CareDemand(
      serviceTypeId: serviceTypeId,
      serviceTypeName: service?.name,
      serviceTypeActive: service?.active ?? true,
      visits: weekly ? _visits : null,
      intervalWeeks: weekly ? intervalWeeks : null,
      minutes: _minutes,
      staff: needsTwo ? 2 : 1,
      pattern: switch (rhythm) {
        CareRhythm.daily => 'daily',
        CareRhythm.monthly => 'monthly',
        CareRhythm.onDemand => 'on_demand',
        _ => '',
      },
      weekdays: weekly ? ([...weekdays]..sort()) : const [],
      dailyKind: daily ? series.dailyKind : '',
      intervalDays: daily && series.dailyKind == dailyEveryN
          ? series.intervalDays
          : null,
      monthOrdinal: monthly ? series.monthOrdinal : null,
      weekday: monthly ? series.monthWeekday : null,
      skipHolidays:
          (weekly || daily || monthly) &&
          !series.includesHolidays &&
          series.skipHolidays,
    );
    return result.isEmpty ? null : result;
  }

  /// The form fields; [changed] rebuilds the form, [errorFor] gives the
  /// message of a field the form marks as wrong. [offerTwoCarers] is off where
  /// the number of carers is decided later.
  List<Widget> fields(
    BuildContext context,
    VoidCallback changed,
    String? Function(String field) errorFor, {
    bool offerTwoCarers = true,
  }) => [
    ..._rhythmFields(context, changed, errorFor, offerTwoCarers),
    if (appState.serviceTypes.isNotEmpty)
      SearchSelect<ServiceType>(
        key: const Key('care-service-type'),
        label: 'Leistungsart',
        value: _choices.where((s) => s.id == serviceTypeId).firstOrNull,
        options: {
          for (final item in _choices)
            item: item.active ? item.name : '${item.name} (inaktiv)',
        },
        clearLabel: 'Nicht erfasst',
        errorText: errorFor('careDemand.serviceTypeId'),
        onChanged: (item) {
          serviceTypeId = item?.id;
          changed();
        },
      ),
  ];

  List<Widget> _rhythmFields(
    BuildContext context,
    VoidCallback changed,
    String? Function(String field) errorFor,
    bool offerTwoCarers,
  ) => [
    dropdownField<CareRhythm>(
      label: 'Besuchsrhythmus',
      value: rhythm,
      options: const {
        CareRhythm.none: 'Kein Rhythmus',
        CareRhythm.weekly: 'Wöchentlich',
        CareRhythm.daily: 'Täglich',
        CareRhythm.monthly: 'Monatlich',
        CareRhythm.onDemand: 'Nach Bedarf',
      },
      onChanged: (value) {
        rhythm = value ?? rhythm;
        changed();
      },
    ),
    if (rhythm == CareRhythm.weekly) ...[
      const SizedBox(height: AppSpacing.md),
      IntervalWeeksSelect(
        value: intervalWeeks,
        onChanged: (weeks) {
          intervalWeeks = weeks;
          changed();
        },
      ),
      textField(
        visits,
        'Besuche je Intervall (1–$maxCareVisits)',
        errorText: errorFor('careDemand.visits'),
        keyboard: TextInputType.number,
      ),
      Text('Wunschtage (optional)', style: context.labelText),
      const SizedBox(height: AppSpacing.xs),
      WeekdayChips(
        selected: weekdays,
        onChanged: (days) {
          weekdays = days;
          changed();
        },
      ),
      if (errorFor('careDemand.weekdays') case final message?)
        Padding(
          padding: const EdgeInsets.only(top: AppSpacing.xs),
          child: Text(
            message,
            style: context.smallText.copyWith(color: context.colors.rose),
          ),
        ),
    ],
    if (rhythm == CareRhythm.daily)
      DailyPatternFields(
        value: series,
        onChanged: (next) {
          series = next;
          changed();
        },
      ),
    if (rhythm == CareRhythm.monthly)
      MonthlyPatternFields(
        value: series,
        onChanged: (next) {
          series = next;
          changed();
        },
      ),
    if (rhythm != CareRhythm.none && rhythm != CareRhythm.onDemand)
      HolidaySwitch(
        value: series,
        onChanged: (next) {
          series = next;
          changed();
        },
      ),
    textField(
      minutes,
      'Dauer je Besuch in Minuten ($minCareMinutes–$maxCareMinutes)',
      errorText: errorFor('careDemand.minutes'),
      keyboard: TextInputType.number,
    ),
    if (offerTwoCarers)
      CheckboxListTile(
        contentPadding: EdgeInsets.zero,
        controlAffinity: ListTileControlAffinity.leading,
        title: const Text('Braucht 2 Kräfte'),
        subtitle: const Text(
          'Ein Besuch zählt erst, wenn beide Kräfte geplant sind.',
        ),
        value: needsTwo,
        onChanged: (value) {
          needsTwo = value ?? false;
          changed();
        },
      ),
  ];
}

const careSlotLabelMessage =
    'Die Bezeichnung darf höchstens $maxCareSlotLabel Zeichen lang sein.';
const careSlotWindowMessage = 'Das Zeitfenster muss vor seinem Ende beginnen';
const maxCareSlotLabel = 40;

String _clock(TimeOfDay time) =>
    timeDe(DateTime(0, 1, 1, time.hour, time.minute));

TimeOfDay? _parseClock(String? text) {
  final parts = text?.split(':');
  if (parts == null || parts.length != 2) return null;
  final hour = int.tryParse(parts[0]);
  final minute = int.tryParse(parts[1]);
  return hour == null || minute == null
      ? null
      : TimeOfDay(hour: hour, minute: minute);
}

/// The fields of one Einsatz: its label, the demand ([demand] is the
/// [CareDemandDraft] it owns), a start time or time window and the regular
/// carer (Stammkraft). A widget owns an instance and calls [dispose].
class CareSlotDraft {
  CareSlotDraft(this.slot)
    : demand = CareDemandDraft(slot.demand.isEmpty ? null : slot.demand),
      label = TextEditingController(text: slot.label),
      timeFrom = _parseClock(slot.timeFrom),
      timeTo = _parseClock(slot.timeTo),
      employeeId = slot.employeeId;

  final CareSlot slot;
  final CareDemandDraft demand;
  final TextEditingController label;
  TimeOfDay? timeFrom;
  TimeOfDay? timeTo;
  String? employeeId;

  void dispose() {
    demand.dispose();
    label.dispose();
  }

  Map<String, String> get problems => {
    ...demand.problems,
    if (label.text.trim().length > maxCareSlotLabel)
      'careSlot.label': careSlotLabelMessage,
    if (timeFrom != null &&
        timeTo != null &&
        _clock(timeFrom!).compareTo(_clock(timeTo!)) >= 0)
      'careSlot.time': careSlotWindowMessage,
  };

  /// What the fields say, with the id and position of the slot being edited.
  CareSlot get result {
    final carer = appState.employees
        .where((e) => e.id == employeeId)
        .firstOrNull;
    return CareSlot(
      id: slot.id,
      position: slot.position,
      label: label.text.trim(),
      demand: demand.demand ?? const CareDemand(),
      timeFrom: timeFrom == null ? null : _clock(timeFrom!),
      timeTo: timeFrom == null || timeTo == null ? null : _clock(timeTo!),
      employeeId: employeeId,
      employeeName: carer?.name ?? slot.employeeName,
      employeeActive: carer?.active ?? slot.employeeActive,
    );
  }

  /// The carers to choose from: the active ones and the one the Einsatz
  /// already has, who may have left since.
  List<Employee> get _carers => [
    for (final e in appState.employees)
      if (e.active || e.id == employeeId) e,
  ];

  List<Widget> fields(
    BuildContext context,
    VoidCallback changed,
    String? Function(String field) errorFor,
  ) => [
    textField(
      label,
      'Bezeichnung (optional, z. B. „morgens“)',
      errorText: errorFor('careSlot.label'),
    ),
    ...demand.fields(context, changed, errorFor),
    const SizedBox(height: AppSpacing.md),
    TimeField(
      key: const Key('care-slot-from'),
      label: 'Beginn (optional)',
      value: timeFrom,
      clearable: true,
      emptyText: 'Keine feste Zeit',
      onChanged: (value) {
        timeFrom = value;
        if (value == null) timeTo = null;
        changed();
      },
    ),
    if (timeFrom != null) ...[
      const SizedBox(height: AppSpacing.md),
      TimeField(
        key: const Key('care-slot-to'),
        label: 'Zeitfenster bis (optional)',
        value: timeTo,
        clearable: true,
        emptyText: 'Nur Beginn, kein Fenster',
        errorText: errorFor('careSlot.time'),
        onChanged: (value) {
          timeTo = value;
          changed();
        },
      ),
    ],
    const SizedBox(height: AppSpacing.md),
    SearchSelect<Employee>(
      key: const Key('care-slot-carer'),
      label: 'Stammkraft',
      value: _carers.where((e) => e.id == employeeId).firstOrNull,
      options: {
        for (final e in _carers)
          e: e.active ? e.name : '${e.name} (ausgeschieden)',
      },
      clearLabel: 'Keine Stammkraft',
      errorText: errorFor('careSlot.employeeId'),
      onChanged: (value) {
        employeeId = value?.id;
        changed();
      },
    ),
  ];
}

/// Edit an Einsatz of the care demand of [client] on its own, which a team
/// lead may do without editing the other client data. Without [slot] it adds
/// one, or edits the only one a client with a single Einsatz has.
Future<bool> showCareDemandDialog(
  BuildContext context,
  Client client, {
  CareSlot? slot,
  bool add = false,
}) async {
  final slots = client.slots;
  final editing = add
      ? CareSlot(position: slots.length + 1)
      : slot ?? (slots.isEmpty ? const CareSlot() : slots.first);
  final saved = await showDialog<bool>(
    context: context,
    builder: (_) => _CareDemandDialog(
      client,
      editing,
      title: add
          ? 'Einsatz hinzufügen'
          : slots.length > 1
          ? 'Einsatz bearbeiten'
          : 'Betreuungsbedarf',
    ),
  );
  return saved ?? false;
}

class _CareDemandDialog extends StatefulWidget {
  const _CareDemandDialog(this.client, this.slot, {required this.title});
  final Client client;
  final CareSlot slot;
  final String title;

  @override
  State<_CareDemandDialog> createState() => _CareDemandDialogState();
}

class _CareDemandDialogState extends State<_CareDemandDialog>
    with SaveFlow<_CareDemandDialog> {
  late final draft = CareSlotDraft(widget.slot);

  @override
  void dispose() {
    draft.dispose();
    super.dispose();
  }

  Future<void> save() => submit(
    draft.problems,
    () => appState.saveCareSlot(widget.client, draft.result),
  );

  @override
  Widget build(BuildContext context) => FormDialog(
    title: widget.title,
    saveLabel: 'Speichern',
    saving: saving,
    onSave: save,
    error: error,
    history: (entity: 'client', id: widget.client.id),
    children: draft.fields(context, () => setState(() {}), fieldError),
  );
}
