import 'package:material_ui/material_ui.dart';

import 'buttons.dart';
import 'models.dart';

/// How many whole minutes a visit may run over or under its plan before the
/// check-out needs a comment. The API applies the same rule.
const maxUncommentedDeviationMinutes = 30;

/// Whole minutes the visit lasted longer or shorter than planned, as a signed
/// count: positive when it ran over.
int visitDeviationMinutes({
  required DateTime plannedStart,
  required DateTime plannedEnd,
  required DateTime actualStart,
  required DateTime stop,
}) {
  final difference =
      stop.difference(actualStart) - plannedEnd.difference(plannedStart);
  final minutes = difference.abs().inMinutes;
  return difference.isNegative ? -minutes : minutes;
}

bool needsDeviationComment(int deviationMinutes) =>
    deviationMinutes.abs() > maxUncommentedDeviationMinutes;

/// The deviation of stopping [visit] at [stop], or null when the app does not
/// know when the visit started.
int? deviationAt(Visit visit, DateTime stop) {
  final start = visit.actualStart;
  if (start == null) return null;
  return visitDeviationMinutes(
    plannedStart: visit.start,
    plannedEnd: visit.end,
    actualStart: start,
    stop: stop,
  );
}

/// Asks for the comment a check-out with a large deviation needs. Returns the
/// trimmed text, or null when the user backs out.
Future<String?> askDeviationComment(
  BuildContext context, {
  required int deviationMinutes,
}) => showDialog<String>(
  context: context,
  builder: (_) => _DeviationDialog(deviationMinutes: deviationMinutes),
);

class _DeviationDialog extends StatefulWidget {
  const _DeviationDialog({required this.deviationMinutes});
  final int deviationMinutes;

  @override
  State<_DeviationDialog> createState() => _DeviationDialogState();
}

class _DeviationDialogState extends State<_DeviationDialog> {
  final _comment = TextEditingController();

  @override
  void dispose() {
    _comment.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final minutes = widget.deviationMinutes.abs();
    final direction = widget.deviationMinutes > 0 ? 'länger' : 'kürzer';
    return AlertDialog(
      title: const Text('Einsatz beenden'),
      content: SingleChildScrollView(
        child: Column(
          mainAxisSize: MainAxisSize.min,
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Text('Der Einsatz war $minutes Minuten $direction als geplant.'),
            const SizedBox(height: 12),
            TextField(
              controller: _comment,
              autofocus: true,
              minLines: 2,
              maxLines: 4,
              textCapitalization: TextCapitalization.sentences,
              decoration: const InputDecoration(
                labelText: 'Kommentar zur Abweichung',
                helperText: 'Pflichtangabe ab 31 Minuten Abweichung',
              ),
              onChanged: (_) => setState(() {}),
            ),
          ],
        ),
      ),
      actions: [
        AppButton.tertiary(
          label: 'Abbrechen',
          onPressed: () => Navigator.of(context).pop(),
        ),
        AppButton.primary(
          label: 'Einsatz beenden',
          onPressed: _comment.text.trim().isEmpty
              ? null
              : () => Navigator.of(context).pop(_comment.text.trim()),
          tone: ButtonTone.warning,
        ),
      ],
    );
  }
}
