import 'package:material_ui/material_ui.dart';

import '../app_state.dart';
import '../buttons.dart';
import '../models.dart';
import '../theme.dart';
import '../widgets.dart';
import 'work_day_dialogs.dart';

/// The carer's working time on the day plan: one tap starts it from home or
/// the office, and it runs over every visit until she ends it.
class WorkDayCard extends StatelessWidget {
  const WorkDayCard({super.key});

  @override
  Widget build(BuildContext context) {
    return ListenableBuilder(
      listenable: appState,
      builder: (context, _) {
        final day = appState.workDay;
        final busy = appState.saving('work-day');
        return Container(
          padding: const EdgeInsets.all(14),
          decoration: BoxDecoration(
            color: context.colors.surface,
            borderRadius: BorderRadius.circular(14),
            border: Border.all(color: context.colors.border),
          ),
          child: day != null && day.open
              ? Wrap(
                  spacing: 9,
                  runSpacing: 8,
                  crossAxisAlignment: WrapCrossAlignment.center,
                  children: [
                    Icon(Icons.timer_outlined, color: context.colors.teal),
                    Text(
                      'Arbeitszeit läuft seit '
                      '${timeDe(day.startedAt)} Uhr '
                      '(${day.startOrtLabel})',
                      style: context.smallText,
                    ),
                    if (day.backfilled)
                      StatusChip('nachgetragen', context.colors.amber),
                    AppButton.secondary(
                      label: 'Arbeitstag beenden',
                      onPressed: busy
                          ? null
                          : () => runApiAction(context, appState.endWorkDay),
                      size: ButtonSize.large,
                      tone: ButtonTone.warning,
                    ),
                  ],
                )
              : Column(
                  crossAxisAlignment: CrossAxisAlignment.stretch,
                  children: [
                    Text(
                      day == null
                          ? 'Arbeitszeit starten'
                          : 'Arbeitstag beendet um '
                                '${timeDe(day.endedAt!)} Uhr',
                      style: context.smallText,
                    ),
                    const SizedBox(height: 8),
                    Wrap(
                      spacing: 8,
                      runSpacing: 8,
                      children: [
                        for (final (place, label) in const [
                          ('home', 'Von zu Hause starten'),
                          ('office', 'Vom Büro starten'),
                        ])
                          AppButton.primary(
                            label: label,
                            onPressed: busy
                                ? null
                                : () => runApiAction(
                                    context,
                                    () => appState.startWorkDay(place),
                                  ),
                            size: ButtonSize.large,
                          ),
                        if (day == null)
                          AppButton.tertiary(
                            label: 'Start nachtragen',
                            onPressed: busy
                                ? null
                                : () => showBackfillStartDialog(context),
                            size: ButtonSize.large,
                          ),
                      ],
                    ),
                  ],
                ),
        );
      },
    );
  }
}
