import 'package:flutter/material.dart';

import '../app_state.dart';
import '../models.dart';
import '../theme.dart';
import '../widgets.dart';
import '../signature_dialog.dart';

/// One card per approved travel statement of the signed-in employee that still
/// waits for the signature: period, all trips, rate, kilometres and amount,
/// and a button that asks for the signature. Empty when none is open.
class TravelSignatureCards extends StatelessWidget {
  const TravelSignatureCards({super.key, this.state});

  /// Defaults to the global app state.
  final AppState? state;

  @override
  Widget build(BuildContext context) {
    final app = state ?? appState;
    return ListenableBuilder(
      listenable: app,
      builder: (context, _) {
        final open = app.statementsToSign;
        if (open.isEmpty) return const SizedBox.shrink();
        return Padding(
          padding: const EdgeInsets.only(bottom: 14),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              for (final statement in open) ...[
                _TravelSignatureCard(statement: statement, state: app),
                const SizedBox(height: AppSpacing.sm),
              ],
            ],
          ),
        );
      },
    );
  }
}

class _TravelSignatureCard extends StatelessWidget {
  const _TravelSignatureCard({required this.statement, required this.state});
  final TravelStatement statement;
  final AppState state;

  Future<void> _sign(BuildContext context) async {
    final data = await showSignatureDialog(
      context,
      title: 'Fahrtkosten ${statement.period}',
      message:
          'Mit deiner Unterschrift bestätigst du, dass du die aufgeführten '
          'Fahrten dienstlich durchgeführt hast.',
    );
    if (data == null || !context.mounted) return;
    await runApiAction(context, () => state.signStatement(statement, data));
  }

  @override
  Widget build(BuildContext context) {
    final trips = state.tripsOf(statement);
    final km = statement.km.toStringAsFixed(1).replaceAll('.', ',');
    return SectionCard(
      title: 'Fahrtkosten unterschreiben',
      subtitle: '${statement.period} · genehmigt',
      padding: const EdgeInsets.all(AppSpacing.lg),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          for (final t in trips)
            Padding(
              padding: const EdgeInsets.symmetric(vertical: 4),
              child: Row(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  SizedBox(
                    width: 48,
                    child: Text(dateShort(t.date), style: context.smallText),
                  ),
                  Expanded(
                    child: Text(
                      '${t.from} → ${t.to}',
                      style: context.smallText.copyWith(
                        color: context.colors.ink,
                      ),
                    ),
                  ),
                  const SizedBox(width: AppSpacing.sm),
                  Text(
                    '${t.km.toStringAsFixed(1).replaceAll('.', ',')} km',
                    style: context.smallText.copyWith(
                      color: context.colors.ink,
                      fontWeight: FontWeight.w600,
                    ),
                  ),
                ],
              ),
            ),
          const Divider(height: 20),
          Wrap(
            spacing: AppSpacing.lg,
            runSpacing: AppSpacing.xs,
            children: [
              Text(
                'Kilometersatz ${euro(state.mileageRateCents, precise: true)}',
                style: context.smallText,
              ),
              Text(
                '$km km',
                style: AppText.body.copyWith(fontWeight: FontWeight.w600),
              ),
              Text(
                euro(statement.amountCents, precise: true),
                style: AppText.body.copyWith(fontWeight: FontWeight.w700),
              ),
            ],
          ),
          const SizedBox(height: AppSpacing.md),
          FilledButton.icon(
            onPressed: state.saving(statement.id) ? null : () => _sign(context),
            icon: const Icon(Icons.draw_outlined, size: AppIconSize.md),
            label: const Text('Unterschreiben'),
          ),
        ],
      ),
    );
  }
}
