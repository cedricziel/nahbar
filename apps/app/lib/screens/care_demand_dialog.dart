import 'package:flutter/material.dart';

import '../app_state.dart';
import '../care_demand_model.dart';
import '../models.dart';
import '../search_select.dart';
import 'form_dialog.dart';

const careMinutesMessage =
    'Die Dauer je Besuch muss zwischen $minCareMinutes und '
    '$maxCareMinutes Minuten liegen.';
const careVisitsMessage = 'Gib 1 bis $maxCareVisits Besuche je Woche an.';

enum CareRhythm { none, weekly, fortnight }

/// The fields of a care demand, for the dialog of the client page and the
/// dialog for a new client. A widget owns an instance, calls [dispose] and
/// puts [fields] into its form.
class CareDemandDraft {
  CareDemandDraft([CareDemand? demand])
    : rhythm = switch (demand?.intervalWeeks) {
        2 => CareRhythm.fortnight,
        1 => CareRhythm.weekly,
        _ => CareRhythm.none,
      },
      visits = TextEditingController(text: '${demand?.visits ?? 1}'),
      minutes = TextEditingController(text: demand?.minutes?.toString() ?? ''),
      needsTwo = demand?.needsTwo ?? false,
      serviceTypeId = demand?.serviceTypeId;

  CareRhythm rhythm;
  String? serviceTypeId;

  /// The client needs two carers at every visit.
  bool needsTwo;
  final TextEditingController visits;
  final TextEditingController minutes;

  void dispose() {
    visits.dispose();
    minutes.dispose();
  }

  int? get _visits =>
      rhythm == CareRhythm.weekly ? int.tryParse(visits.text.trim()) : 1;
  int? get _minutes => int.tryParse(minutes.text.trim());

  /// Field name to message of what cannot be saved; keys match the API's.
  Map<String, String> get problems => {
    if (rhythm == CareRhythm.weekly &&
        (_visits == null || _visits! < 1 || _visits! > maxCareVisits))
      'careDemand.visits': careVisitsMessage,
    if (minutes.text.trim().isNotEmpty &&
        (_minutes == null ||
            _minutes! < minCareMinutes ||
            _minutes! > maxCareMinutes))
      'careDemand.minutes': careMinutesMessage,
  };

  /// The catalog entries to choose from: the active ones and the one the
  /// demand already has, which may have been switched off since.
  List<ServiceType> get _choices => [
    for (final item in appState.serviceTypes)
      if (item.active || item.id == serviceTypeId) item,
  ];

  /// What the fields say; null while they are all empty.
  CareDemand? get demand {
    final service = _choices.where((s) => s.id == serviceTypeId).firstOrNull;
    final result = CareDemand(
      serviceTypeId: serviceTypeId,
      serviceTypeName: service?.name,
      serviceTypeActive: service?.active ?? true,
      visits: rhythm == CareRhythm.none ? null : _visits,
      intervalWeeks: switch (rhythm) {
        CareRhythm.none => null,
        CareRhythm.weekly => 1,
        CareRhythm.fortnight => 2,
      },
      minutes: _minutes,
      staff: needsTwo ? 2 : 1,
    );
    return result.isEmpty ? null : result;
  }

  /// The form fields; [changed] rebuilds the form, [errorFor] gives the
  /// message of a field the form marks as wrong.
  List<Widget> fields(
    VoidCallback changed,
    String? Function(String field) errorFor,
  ) => [
    ..._rhythmFields(changed, errorFor),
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
    VoidCallback changed,
    String? Function(String field) errorFor,
  ) => [
    dropdownField<CareRhythm>(
      label: 'Besuchsrhythmus',
      value: rhythm,
      options: const {
        CareRhythm.none: 'Kein Rhythmus',
        CareRhythm.weekly: 'Wöchentlich',
        CareRhythm.fortnight: '14-tägig',
      },
      onChanged: (value) {
        rhythm = value ?? rhythm;
        changed();
      },
    ),
    if (rhythm == CareRhythm.weekly)
      textField(
        visits,
        'Besuche je Woche (1–$maxCareVisits)',
        errorText: errorFor('careDemand.visits'),
        keyboard: TextInputType.number,
      ),
    textField(
      minutes,
      'Dauer je Besuch in Minuten ($minCareMinutes–$maxCareMinutes)',
      errorText: errorFor('careDemand.minutes'),
      keyboard: TextInputType.number,
    ),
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

/// Edit the care demand of [client] on its own, which a team lead may do
/// without editing the other client data.
Future<bool> showCareDemandDialog(BuildContext context, Client client) async {
  final saved = await showDialog<bool>(
    context: context,
    builder: (_) => _CareDemandDialog(client),
  );
  return saved ?? false;
}

class _CareDemandDialog extends StatefulWidget {
  const _CareDemandDialog(this.client);
  final Client client;

  @override
  State<_CareDemandDialog> createState() => _CareDemandDialogState();
}

class _CareDemandDialogState extends State<_CareDemandDialog>
    with SaveFlow<_CareDemandDialog> {
  late final draft = CareDemandDraft(widget.client.careDemand);

  @override
  void dispose() {
    draft.dispose();
    super.dispose();
  }

  Future<void> save() => submit(
    draft.problems,
    () => appState.saveCareDemand(widget.client, draft.demand),
  );

  @override
  Widget build(BuildContext context) => FormDialog(
    title: 'Betreuungsbedarf',
    saveLabel: 'Speichern',
    saving: saving,
    onSave: save,
    error: error,
    history: (entity: 'client', id: widget.client.id),
    children: draft.fields(() => setState(() {}), fieldError),
  );
}
