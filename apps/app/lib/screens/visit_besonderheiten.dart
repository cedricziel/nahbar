import 'package:material_ui/material_ui.dart';

import '../app_state.dart';
import '../models.dart';
import '../theme.dart';

/// The two Besonderheiten of a visit side by side for someone who reads it:
/// the office's and the carer's, each with author and time. Read-only; the
/// office text is edited through „Besonderheit bearbeiten“. While the visit
/// loads, or where the API refuses it, only [officeText] from the plan shows.
class VisitBesonderheiten extends StatefulWidget {
  const VisitBesonderheiten({
    super.key,
    required this.visitId,
    this.officeText = '',
  });

  final String visitId;
  final String officeText;

  @override
  State<VisitBesonderheiten> createState() => _VisitBesonderheitenState();
}

class _VisitBesonderheitenState extends State<VisitBesonderheiten> {
  late final Future<Visit?> _visit = appState.visitDetail(widget.visitId);

  static String _byline(String by, DateTime? at) => [
    if (by.isNotEmpty) firstNameOf(by),
    if (at != null) dateTimeDe(at),
  ].join(', ');

  @override
  Widget build(BuildContext context) => FutureBuilder<Visit?>(
    future: _visit,
    builder: (context, snapshot) {
      final visit = snapshot.data;
      final office = visit?.teamHint ?? widget.officeText;
      final notes = visit?.notes ?? '';
      final carer = visit == null || visit.employeeName.isEmpty
          ? 'der Betreuungskraft'
          : firstNameOf(visit.employeeName);
      final entries = [
        if (office.isNotEmpty)
          (
            label: 'Besonderheit vom Büro',
            text: office,
            byline: visit == null
                ? ''
                : _byline(visit.teamHintBy, visit.teamHintAt),
          ),
        if (notes.isNotEmpty)
          (
            label: 'Besonderheit von $carer',
            text: notes,
            byline: _byline(visit!.notesBy, visit.notesAt),
          ),
      ];
      if (entries.isEmpty) return const SizedBox.shrink();
      return Padding(
        padding: const EdgeInsets.symmetric(
          horizontal: AppSpacing.xl,
          vertical: AppSpacing.sm,
        ),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            for (final (index, entry) in entries.indexed) ...[
              if (index > 0) const SizedBox(height: AppSpacing.sm),
              Text(entry.label, style: context.labelText),
              Text(entry.text, style: AppText.body),
              if (entry.byline.isNotEmpty)
                Text(entry.byline, style: context.smallText),
            ],
          ],
        ),
      );
    },
  );
}
