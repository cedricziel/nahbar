import 'package:flutter/material.dart';
import 'package:intl/intl.dart';

import '../app_state.dart';
import '../theme.dart';
import '../widgets.dart';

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
            color: Colors.white,
            borderRadius: BorderRadius.circular(14),
            border: Border.all(color: NahbarColors.border),
          ),
          child: day != null && day.open
              ? Wrap(
                  spacing: 9,
                  runSpacing: 8,
                  crossAxisAlignment: WrapCrossAlignment.center,
                  children: [
                    const Icon(Icons.timer_outlined, color: NahbarColors.teal),
                    Text(
                      'Arbeitszeit läuft seit '
                      '${DateFormat('HH:mm').format(day.startedAt)} Uhr '
                      '(${day.startOrtLabel})',
                      style: AppText.small,
                    ),
                    OutlinedButton(
                      onPressed: busy
                          ? null
                          : () => runApiAction(context, appState.endWorkDay),
                      child: const Text('Arbeitstag beenden'),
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
                                '${DateFormat('HH:mm').format(day.endedAt!)} Uhr',
                      style: AppText.small,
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
                          FilledButton(
                            onPressed: busy
                                ? null
                                : () => runApiAction(
                                    context,
                                    () => appState.startWorkDay(place),
                                  ),
                            child: Text(label),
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
