import 'package:material_ui/material_ui.dart';

import '../app_state.dart';
import '../client_intake_model.dart';
import '../search_select.dart';
import '../theme.dart';
import '../form_dialog.dart';

/// The fields of the section "Erstgespräch" in the client dialog: what the
/// edited [ClientIntake] holds while it is typed. Choices come from the
/// tenant's lists; a choice a deactivated entry made stays chosen.
class IntakeDraft {
  IntakeDraft(ClientIntake? start)
    : billingEmail = TextEditingController(text: start?.billingEmail),
      directions = TextEditingController(text: start?.directions),
      homeCareServiceName = TextEditingController(
        text: start?.homeCareServiceName,
      ),
      gpName = TextEditingController(text: start?.gpName),
      gpPhone = TextEditingController(text: start?.gpPhone),
      tasksNote = TextEditingController(text: start?.tasksNote),
      agreements = TextEditingController(text: start?.agreements),
      healthNote = TextEditingController(text: start?.healthNote),
      referralNote = TextEditingController(text: start?.referralNote),
      advanceDirectivePlace = TextEditingController(
        text: start?.advanceDirectivePlace,
      ),
      homeCareService = start?.homeCareService ?? 'unknown',
      tasks = [...?start?.tasks],
      healthNotes = [...?start?.healthNotes],
      referral = start?.referral ?? '',
      insuranceKind = start?.insuranceKind ?? '',
      advanceDirective = start?.advanceDirective ?? 'unknown';

  final TextEditingController billingEmail;
  final TextEditingController directions;
  final TextEditingController homeCareServiceName;
  final TextEditingController gpName;
  final TextEditingController gpPhone;
  final TextEditingController tasksNote;
  final TextEditingController agreements;
  final TextEditingController healthNote;
  final TextEditingController referralNote;
  final TextEditingController advanceDirectivePlace;
  String homeCareService;
  final List<String> tasks;
  final List<String> healthNotes;
  String referral;
  String insuranceKind;
  String advanceDirective;

  static const _keys = [
    'directions',
    'homeCareService',
    'homeCareServiceName',
    'gpName',
    'gpPhone',
    'tasks',
    'tasksNote',
    'agreements',
    'healthNotes',
    'healthNote',
    'referral',
    'referralNote',
    'advanceDirective',
    'advanceDirectivePlace',
  ];

  /// Whether the server rejected one of the Erstgespräch fields, so the
  /// folded section must open to show it.
  static bool hasError(String? Function(String) fieldError) =>
      _keys.any((key) => fieldError(key) != null);

  bool get otherReferral =>
      referral.toLowerCase() == referralOther.toLowerCase();

  ClientIntake get intake => ClientIntake(
    billingEmail: billingEmail.text.trim(),
    directions: directions.text.trim(),
    homeCareService: homeCareService,
    homeCareServiceName: homeCareServiceName.text.trim(),
    gpName: gpName.text.trim(),
    gpPhone: gpPhone.text.trim(),
    tasks: tasks,
    tasksNote: tasksNote.text.trim(),
    agreements: agreements.text.trim(),
    healthNotes: healthNotes,
    healthNote: healthNote.text.trim(),
    referral: referral,
    referralNote: otherReferral ? referralNote.text.trim() : '',
    insuranceKind: insuranceKind,
    advanceDirective: advanceDirective,
    advanceDirectivePlace: advanceDirectivePlace.text.trim(),
  );

  void dispose() {
    for (final controller in [
      billingEmail,
      directions,
      homeCareServiceName,
      gpName,
      gpPhone,
      tasksNote,
      agreements,
      healthNote,
      referralNote,
      advanceDirectivePlace,
    ]) {
      controller.dispose();
    }
  }

  Map<String, String> _labels(ChoiceKind kind, [String keep = '']) => {
    for (final entry in appState.activeChoices(kind)) entry.label: entry.label,
    if (keep.isNotEmpty) keep: keep,
  };

  Widget _area(
    TextEditingController controller,
    String label,
    int maxLength,
    String? errorText,
  ) => TextField(
    controller: controller,
    minLines: 2,
    maxLines: 4,
    maxLength: maxLength,
    decoration: InputDecoration(labelText: label, errorText: errorText),
  );

  // Part of the intake, but shown with the client's master data.
  Widget billingEmailField(String? errorText) => textField(
    billingEmail,
    'E-Mail für Rechnungen',
    errorText: errorText,
    keyboard: TextInputType.emailAddress,
  );

  Widget insuranceKindField(VoidCallback changed, String? errorText) =>
      dropdownField<String>(
        label: 'Versicherungsart',
        value: insuranceKind,
        options: {'': 'Nicht erfasst', ...insuranceKindLabels},
        errorText: errorText,
        onChanged: (value) {
          insuranceKind = value ?? '';
          changed();
        },
      );

  /// The section: a plain heading on a wide screen, a folded one on a narrow
  /// screen unless asked to open or the server rejected a field.
  Widget section(
    BuildContext context, {
    required VoidCallback changed,
    required String? Function(String) fieldError,
    bool expand = false,
  }) {
    final fields = _fields(changed, fieldError);
    const title = Text('Erstgespräch', style: AppText.h3);
    if (MediaQuery.sizeOf(context).width >= compactWidth) {
      return Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          title,
          const SizedBox(height: AppSpacing.md),
          ...fields,
        ],
      );
    }
    final open = expand || hasError(fieldError);
    return ExpansionTile(
      key: ValueKey(open),
      initiallyExpanded: open,
      title: title,
      tilePadding: EdgeInsets.zero,
      childrenPadding: EdgeInsets.zero,
      shape: const Border(),
      collapsedShape: const Border(),
      children: fields,
    );
  }

  List<Widget> _fields(
    VoidCallback changed,
    String? Function(String) fieldError,
  ) {
    Widget gap(Widget child) => Padding(
      padding: const EdgeInsets.only(bottom: AppSpacing.md),
      child: child,
    );
    // Yes, no or unknown, with a text that only belongs to a yes.
    List<Widget> answerWithText(
      String label,
      String name,
      String value,
      ValueChanged<String> set,
      String textLabel,
      String textName,
      TextEditingController text,
    ) => [
      gap(
        dropdownField<String>(
          label: label,
          value: value,
          options: yesNoUnknownLabels,
          errorText: fieldError(name),
          onChanged: (picked) {
            if (picked != null) set(picked);
            if ((picked ?? value) != 'yes') text.clear();
            changed();
          },
        ),
      ),
      if (value == 'yes')
        gap(textField(text, textLabel, errorText: fieldError(textName))),
    ];
    return [
      gap(_area(directions, 'Wegbeschreibung', 1000, fieldError('directions'))),
      ...answerWithText(
        'Ambulanter Dienst im Haus',
        'homeCareService',
        homeCareService,
        (value) => homeCareService = value,
        'Name des Dienstes',
        'homeCareServiceName',
        homeCareServiceName,
      ),
      gap(textField(gpName, 'Hausarzt', errorText: fieldError('gpName'))),
      gap(
        textField(
          gpPhone,
          'Telefon des Hausarztes',
          errorText: fieldError('gpPhone'),
          keyboard: TextInputType.phone,
        ),
      ),
      gap(
        MultiSearchSelect<String>(
          label: 'Aufgaben',
          options: _labels(ChoiceKind.task),
          selected: tasks,
          errorText: fieldError('tasks'),
          onChanged: (values) {
            tasks
              ..clear()
              ..addAll(values);
            changed();
          },
        ),
      ),
      gap(_area(tasksNote, 'Aufgaben, weitere', 1000, fieldError('tasksNote'))),
      gap(_area(agreements, 'Absprachen', 2000, fieldError('agreements'))),
      gap(
        MultiSearchSelect<String>(
          label: 'Gesundheitliche Besonderheiten',
          options: _labels(ChoiceKind.health),
          selected: healthNotes,
          errorText: fieldError('healthNotes'),
          onChanged: (values) {
            healthNotes
              ..clear()
              ..addAll(values);
            changed();
          },
        ),
      ),
      gap(
        _area(
          healthNote,
          'Besonderheiten, weitere',
          2000,
          fieldError('healthNote'),
        ),
      ),
      ...answerWithText(
        'Patientenverfügung vorhanden',
        'advanceDirective',
        advanceDirective,
        (value) => advanceDirective = value,
        'Wo liegt sie?',
        'advanceDirectivePlace',
        advanceDirectivePlace,
      ),
      gap(
        SearchSelect<String>(
          label: 'Woher kennen Sie uns?',
          value: referral.isEmpty ? null : referral,
          options: _labels(ChoiceKind.referral, referral),
          clearLabel: 'Keine Angabe',
          errorText: fieldError('referral'),
          onChanged: (value) {
            referral = value ?? '';
            changed();
          },
        ),
      ),
      if (otherReferral)
        gap(
          textField(
            referralNote,
            'Sonstiges, bitte angeben',
            errorText: fieldError('referralNote'),
          ),
        ),
    ];
  }
}
