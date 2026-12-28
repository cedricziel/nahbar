import 'package:material_ui/material_ui.dart';

import '../api_client.dart';
import '../app_state.dart';
import '../buttons.dart';
import '../contract_decision_model.dart';
import '../models.dart';
import '../theme.dart';
import '../widgets.dart';
import '../form_dialog.dart';

/// "Befristungen entscheiden" of the overview: the employees whose fixed term
/// ends within four months and awaits an answer. Empty when there is none, and
/// only given to logins that may decide.
class ContractQuestionsCard extends StatelessWidget {
  const ContractQuestionsCard({
    super.key,
    required this.questions,
    required this.onDecided,
  });

  final List<ContractQuestion> questions;
  final VoidCallback onDecided;

  @override
  Widget build(BuildContext context) {
    if (questions.isEmpty) return const SizedBox.shrink();
    return SectionCard(
      key: const Key('contract-questions'),
      title: 'Befristungen entscheiden',
      subtitle: 'Übernehmen, verlängern oder auslaufen lassen? Die Frage steht vier Monate vor dem Vertragsende.',
      child: Column(
        children: [
          for (final q in questions)
            Container(
              key: Key('contract-question-${q.employeeId}'),
              padding: const EdgeInsets.symmetric(vertical: AppSpacing.sm),
              decoration: BoxDecoration(
                border: Border(
                  bottom: BorderSide(color: context.colors.border),
                ),
              ),
              child: Row(
                children: [
                  Expanded(
                    child: Column(
                      crossAxisAlignment: CrossAxisAlignment.start,
                      children: [
                        Text(
                          q.name,
                          style: AppText.body.copyWith(
                            fontWeight: FontWeight.w600,
                          ),
                          overflow: TextOverflow.ellipsis,
                        ),
                        Text(
                          [
                            if (q.team.isNotEmpty) q.team,
                            'befristet bis ${dateDe(q.contractEnd)}',
                          ].join(' · '),
                          style: context.smallText,
                        ),
                      ],
                    ),
                  ),
                  AppButton.tertiary(
                    size: ButtonSize.small,
                    onPressed: () async {
                      final decided = await showContractDecisionDialog(
                        context,
                        employeeId: q.employeeId,
                        name: q.name,
                        contractEnd: q.contractEnd,
                      );
                      if (decided == true) onDecided();
                    },
                    label: 'Entscheiden',
                  ),
                ],
              ),
            ),
        ],
      ),
    );
  }
}

/// The decision on one employee's page: the open question with its button and
/// the answers given so far, newest first.
class EmployeeContractSection extends StatefulWidget {
  const EmployeeContractSection({super.key, required this.employee});
  final Employee employee;

  @override
  State<EmployeeContractSection> createState() =>
      _EmployeeContractSectionState();
}

class _EmployeeContractSectionState extends State<EmployeeContractSection> {
  List<ContractDecision> _decisions = const [];
  bool _open = false;
  String? _loadError;

  @override
  void initState() {
    super.initState();
    _load();
  }

  @override
  void didUpdateWidget(EmployeeContractSection old) {
    super.didUpdateWidget(old);
    if (old.employee.contractEnd != widget.employee.contractEnd) _load();
  }

  Future<void> _load() async {
    try {
      final (decisions, questions) = await (
        appState.contractDecisions(widget.employee.id),
        appState.openContractQuestions(),
      ).wait;
      if (!mounted) return;
      setState(() {
        _decisions = decisions;
        _open = questions.any((q) => q.employeeId == widget.employee.id);
        _loadError = null;
      });
    } on ApiError catch (error) {
      if (mounted) setState(() => _loadError = error.message);
    }
  }

  Future<void> _decide() async {
    final end = widget.employee.contractEnd;
    if (end == null) return;
    final decided = await showContractDecisionDialog(
      context,
      employeeId: widget.employee.id,
      name: widget.employee.name,
      contractEnd: end,
    );
    if (decided == true) await _load();
  }

  @override
  Widget build(BuildContext context) {
    final end = widget.employee.contractEnd;
    if (_decisions.isEmpty && !_open) return const SizedBox.shrink();
    return SectionCard(
      key: const Key('contract-decisions'),
      title: 'Befristung',
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          if (_open && end != null)
            WarningNotice(
              'Die Befristung endet am ${dateDe(end)}. Soll die Kraft übernommen, verlängert oder auslaufen gelassen werden?',
              icon: Icons.event_repeat_outlined,
              action: appState.can('mitarbeitende.bearbeiten')
                  ? AppButton.tertiary(
                      key: const Key('decide-contract'),
                      onPressed: _decide,
                      label: 'Entscheiden',
                    )
                  : null,
            ),
          if (_loadError != null) Text(_loadError!, style: context.smallText),
          for (final d in _decisions)
            Padding(
              padding: const EdgeInsets.only(top: AppSpacing.sm),
              child: EntryCard(
                children: [
                  Text(
                    'Befristung bis ${dateDe(d.contractEnd)}: ${d.answer.past}'
                    '${d.newContractEnd == null ? '' : ' bis ${dateDe(d.newContractEnd!)}'}',
                    style: AppText.body.copyWith(fontWeight: FontWeight.w600),
                  ),
                  Text(
                    '${d.decidedBy.isEmpty ? 'Unbekannt' : d.decidedBy} · ${dateDe(d.decidedAt)}',
                    style: context.smallText,
                  ),
                  if (d.note.isNotEmpty) Text(d.note, style: AppText.body),
                ],
              ),
            ),
        ],
      ),
    );
  }
}

/// The short decision on a fixed term. Closes with `true` once it is saved.
Future<bool?> showContractDecisionDialog(
  BuildContext context, {
  required String employeeId,
  required String name,
  required DateTime contractEnd,
}) => showDialog<bool>(
  context: context,
  builder: (_) => _ContractDecisionDialog(
    employeeId: employeeId,
    name: name,
    contractEnd: contractEnd,
  ),
);

class _ContractDecisionDialog extends StatefulWidget {
  const _ContractDecisionDialog({
    required this.employeeId,
    required this.name,
    required this.contractEnd,
  });
  final String employeeId;
  final String name;
  final DateTime contractEnd;

  @override
  State<_ContractDecisionDialog> createState() =>
      _ContractDecisionDialogState();
}

class _ContractDecisionDialogState extends State<_ContractDecisionDialog>
    with SaveFlow<_ContractDecisionDialog> {
  final _note = TextEditingController();
  ContractAnswer? _answer;
  DateTime? _newEnd;

  @override
  void dispose() {
    _note.dispose();
    super.dispose();
  }

  void _save() {
    final answer = _answer;
    final extension = _newEnd;
    submit(
      {
        if (answer == null) 'answer': 'Bitte eine Antwort wählen.',
        if (answer == ContractAnswer.extend && extension == null)
          'newContractEnd': 'Bitte das neue Vertragsende angeben.'
        else if (answer == ContractAnswer.extend &&
            !extension!.isAfter(widget.contractEnd))
          'newContractEnd':
              'Die Verlängerung muss nach dem bisherigen Vertragsende liegen',
      },
      () => appState.decideContract(
        widget.employeeId,
        answer!,
        newContractEnd: answer == ContractAnswer.extend ? extension : null,
        note: _note.text.trim(),
      ),
    );
  }

  @override
  Widget build(BuildContext context) {
    return FormDialog(
      title: 'Befristung entscheiden',
      saveLabel: 'Speichern',
      saving: saving,
      error: error,
      onSave: _save,
      children: [
        Text(
          '${widget.name} ist befristet bis ${dateDe(widget.contractEnd)}.',
          style: AppText.body,
        ),
        RadioGroup<ContractAnswer>(
          groupValue: _answer,
          onChanged: (v) => setState(() => _answer = v),
          child: Column(
            children: [
              for (final answer in ContractAnswer.values)
                RadioListTile<ContractAnswer>(
                  key: Key('answer-${answer.key}'),
                  value: answer,
                  enabled: !saving,
                  contentPadding: EdgeInsets.zero,
                  title: Text(answer.label),
                  subtitle: Text(switch (answer) {
                    ContractAnswer.takeOn => 'Die Befristung entfällt.',
                    ContractAnswer.extend => 'Ein späteres Vertragsende gilt.',
                    ContractAnswer.expire =>
                      'Das Vertragsende wird zum Austrittsdatum.',
                  }),
                ),
            ],
          ),
        ),
        if (fieldError('answer') case final problem?)
          Text(problem, style: TextStyle(color: context.colors.rose)),
        if (_answer == ContractAnswer.extend)
          DateField(
            key: const Key('new-contract-end'),
            label: 'Neues Vertragsende',
            value: _newEnd,
            firstDate: widget.contractEnd.add(const Duration(days: 1)),
            initialDate: DateTime(
              widget.contractEnd.year + 1,
              widget.contractEnd.month,
              widget.contractEnd.day,
            ),
            errorText: fieldError('newContractEnd'),
            onChanged: (d) => setState(() => _newEnd = d),
          ),
        textField(_note, 'Notiz (optional)'),
      ],
    );
  }
}
