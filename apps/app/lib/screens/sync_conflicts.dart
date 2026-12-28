import 'package:material_ui/material_ui.dart';
import 'package:go_router/go_router.dart';
import 'package:intl/intl.dart';

import '../buttons.dart';
import '../models.dart' show monthDe, shoppingTripText;
import '../app_state.dart';
import '../offline_queue.dart';
import '../theme.dart';

/// Strip in the field app that points at changes the server refused.
class SyncConflictBanner extends StatelessWidget {
  const SyncConflictBanner({super.key});

  @override
  Widget build(BuildContext context) {
    final count = appState.conflicts.length;
    return Container(
      width: double.infinity,
      padding: const EdgeInsets.symmetric(horizontal: 16, vertical: 9),
      color: context.colors.roseSoft,
      child: Row(
        children: [
          Icon(Icons.error_outline, size: 15, color: context.colors.rose),
          const SizedBox(width: 7),
          Expanded(
            child: Text(
              count == 1 ? '1 Sync-Konflikt' : '$count Sync-Konflikte',
              style: TextStyle(fontSize: 11, color: context.colors.rose),
            ),
          ),
          AppButton.tertiary(
            label: 'Ansehen',
            onPressed: () => context.push(SyncConflictsPage.path),
            size: ButtonSize.small,
          ),
        ],
      ),
    );
  }
}

class SyncConflictsPage extends StatelessWidget {
  const SyncConflictsPage({super.key});

  static const path = '/field/sync-conflicts';

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      appBar: AppBar(
        leading: BackButton(
          onPressed: () =>
              context.canPop() ? context.pop() : context.go('/field'),
        ),
        title: const Text('Sync-Konflikte'),
      ),
      body: AnimatedBuilder(
        animation: appState,
        builder: (context, _) {
          final conflicts = appState.conflicts;
          if (conflicts.isEmpty) {
            return Center(
              child: Padding(
                padding: EdgeInsets.all(24),
                child: Text(
                  'Keine Konflikte',
                  style: TextStyle(color: context.colors.muted),
                ),
              ),
            );
          }
          return ListView(
            padding: const EdgeInsets.all(16),
            children: [
              Text(
                'Diese Erfassungen konnte der Server nicht übernehmen. Sie werden nicht erneut gesendet.',
                style: TextStyle(fontSize: 12, color: context.colors.muted),
              ),
              const SizedBox(height: 12),
              for (final conflict in conflicts)
                _ConflictCard(
                  key: ValueKey(conflict.mutation.key),
                  conflict: conflict,
                ),
            ],
          );
        },
      ),
    );
  }
}

class _ConflictCard extends StatefulWidget {
  const _ConflictCard({super.key, required this.conflict});
  final SyncConflict conflict;

  @override
  State<_ConflictCard> createState() => _ConflictCardState();
}

class _ConflictCardState extends State<_ConflictCard> {
  bool _open = false;

  @override
  Widget build(BuildContext context) {
    final conflict = widget.conflict;
    final mutation = conflict.mutation;
    final day = DateFormat('dd.MM. HH:mm', 'de_DE');
    final payload = mutation.payload;
    final notes = payload['notes'] as String? ?? '';
    final at = DateTime.tryParse(payload['timestamp'] as String? ?? '');
    return Card(
      margin: const EdgeInsets.only(bottom: 12),
      child: Padding(
        padding: const EdgeInsets.all(14),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Text(
              mutation.clientName,
              style: const TextStyle(fontSize: 14, fontWeight: FontWeight.w700),
            ),
            Text(
              mutation.action == VisitAction.statementSignature
                  ? '${mutation.actionLabel} · Abrechnung ${monthDe(mutation.visitStart)}'
                  : '${mutation.actionLabel} · Einsatz ${day.format(mutation.visitStart)}',
              style: TextStyle(fontSize: 11, color: context.colors.muted),
            ),
            const SizedBox(height: 8),
            Text(conflict.reasonLabel, style: const TextStyle(fontSize: 13)),
            if (_open) ...[
              const SizedBox(height: 8),
              if (at != null)
                Text(
                  'Erfasst um ${day.format(at.toLocal())} Uhr',
                  style: const TextStyle(fontSize: 12),
                ),
              if (notes.isNotEmpty)
                Text(notes, style: const TextStyle(fontSize: 12)),
              if (mutation.action == VisitAction.shoppingTrip)
                Text(
                  shoppingTripText(
                    (payload['distanceKm'] as num).toDouble(),
                    payload['companyCar'] == true,
                  ),
                  style: context.smallText,
                )
              else if (mutation.action == VisitAction.statementSignature)
                const Text(
                  'Unterschrift erfasst',
                  style: TextStyle(fontSize: 12),
                )
              else if (mutation.action == VisitAction.attachment)
                Text(
                  payload['filename'] as String? ?? '',
                  style: const TextStyle(fontSize: 12),
                )
              else ...[
                if (mutation.action == VisitAction.checkOut)
                  Text(
                    payload['signatureData'] == null
                        ? 'Keine Unterschrift'
                        : 'Unterschrift erfasst',
                    style: const TextStyle(fontSize: 12),
                  ),
                Text(
                  payload['lat'] == null
                      ? 'Standort fehlt'
                      : 'Standort erfasst',
                  style: const TextStyle(fontSize: 12),
                ),
              ],
            ],
            const SizedBox(height: 6),
            Wrap(
              spacing: 8,
              children: [
                AppButton.tertiary(
                  label: 'Details',
                  onPressed: () => setState(() => _open = !_open),
                  size: ButtonSize.small,
                ),
                AppButton.tertiary(
                  label: 'Verwerfen',
                  onPressed: () => appState.discardConflict(conflict),
                  size: ButtonSize.small,
                  tone: ButtonTone.destructive,
                ),
              ],
            ),
          ],
        ),
      ),
    );
  }
}
