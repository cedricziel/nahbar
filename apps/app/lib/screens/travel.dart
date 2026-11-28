import 'package:flutter/material.dart';

import '../app_state.dart';
import '../models.dart';
import '../theme.dart';
import '../widgets.dart';

class TravelPage extends StatelessWidget {
  const TravelPage({super.key});

  @override
  Widget build(BuildContext context) {
    final totalKm = appState.trips.fold<double>(0, (s, t) => s + t.km);
    final totalCents = appState.trips.fold<int>(0, (s, t) => s + t.amountCents);
    final openStatements = appState.statements
        .where((s) => s.status == 'submitted')
        .length;

    return SingleChildScrollView(
      padding: const EdgeInsets.all(24),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          PageHeader(
            title: 'Fahrtkosten',
            subtitle:
                '${monthDe(DateTime.now())} · Kilometerpauschale 0,30 € · nur interne Erstattung',
            actions: [
              OutlinedButton.icon(
                onPressed: () {},
                icon: const Icon(Icons.file_download_outlined, size: 16),
                label: const Text('Lohnexport'),
              ),
              FilledButton.icon(
                onPressed: () {},
                icon: const Icon(Icons.add, size: 18),
                label: const Text('Abrechnung erzeugen'),
              ),
            ],
          ),
          const SizedBox(height: 18),
          Wrap(
            spacing: 14,
            runSpacing: 14,
            children: [
              SizedBox(
                width: 250,
                child: KpiCard(
                  label: 'Gefahrene Kilometer',
                  value:
                      '${totalKm.toStringAsFixed(1).replaceAll('.', ',')} km',
                  icon: Icons.route_outlined,
                  color: NahbarColors.teal,
                  footnote: '${appState.trips.length} Fahrten im Monat',
                ),
              ),
              SizedBox(
                width: 250,
                child: KpiCard(
                  label: 'Erstattungsbetrag',
                  value: euro(totalCents),
                  icon: Icons.euro_outlined,
                  color: NahbarColors.green,
                  footnote: '0,30 € je Kilometer',
                ),
              ),
              SizedBox(
                width: 250,
                child: KpiCard(
                  label: 'Offene Freigaben',
                  value: '$openStatements',
                  icon: Icons.pending_actions_outlined,
                  color: NahbarColors.amber,
                  footnote: 'Monatsabrechnungen',
                ),
              ),
              SizedBox(
                width: 250,
                child: KpiCard(
                  label: 'Ø je Einsatz',
                  value:
                      '${(totalKm / appState.trips.length).toStringAsFixed(1).replaceAll('.', ',')} km',
                  icon: Icons.straighten_outlined,
                  color: NahbarColors.violet,
                ),
              ),
            ],
          ),
          const SizedBox(height: 14),
          Container(
            padding: const EdgeInsets.symmetric(horizontal: 16, vertical: 12),
            decoration: BoxDecoration(
              color: NahbarColors.tealSoft,
              borderRadius: BorderRadius.circular(12),
              border: Border.all(
                color: NahbarColors.teal.withValues(alpha: 0.2),
              ),
            ),
            child: const Row(
              children: [
                Icon(Icons.lock_outline, size: 18, color: NahbarColors.teal),
                SizedBox(width: 10),
                Expanded(
                  child: Text(
                    'Geotagging nur bei Check-in und Check-out. Rohkoordinaten werden 90 Tage nach Freigabe gelöscht; Fahrtkosten erscheinen nicht auf Kundenrechnungen.',
                    style: TextStyle(
                      fontSize: 12,
                      color: Color(0xFF0B4F49),
                      height: 1.4,
                    ),
                  ),
                ),
                StatusChip('DSGVO', NahbarColors.teal),
              ],
            ),
          ),
          const SizedBox(height: 16),
          SectionCard(
            title: 'Fahrten im Monat',
            table: true,
            tableMinWidth: 1040,
            mobileChild: _MobileTripList(trips: appState.trips),
            subtitle:
                'Automatisch aus Check-in/Check-out und Routing ermittelt',
            action: Row(
              children: [
                const StatusChip('Routing', NahbarColors.teal),
                const SizedBox(width: 6),
                const StatusChip('Schätzung', NahbarColors.amber),
                const SizedBox(width: 6),
                const StatusChip('Unvollständig', NahbarColors.rose),
              ],
            ),
            child: Column(
              children: [
                Container(
                  padding: const EdgeInsets.symmetric(
                    horizontal: 12,
                    vertical: 9,
                  ),
                  decoration: BoxDecoration(
                    color: const Color(0xFFFBFAF7),
                    borderRadius: BorderRadius.circular(10),
                  ),
                  child: const Row(
                    children: [
                      Cell(Text('MITARBEITER', style: AppText.label), flex: 2),
                      Cell(Text('DATUM', style: AppText.label)),
                      Cell(Text('VON', style: AppText.label), flex: 2),
                      Cell(Text('NACH', style: AppText.label), flex: 2),
                      Cell(Text('KM', style: AppText.label)),
                      Cell(Text('BETRAG', style: AppText.label)),
                      Cell(Text('QUELLE', style: AppText.label)),
                      Cell(Text('STATUS', style: AppText.label)),
                    ],
                  ),
                ),
                for (final t in appState.trips) _TripRow(trip: t),
              ],
            ),
          ),
          const SizedBox(height: 16),
          SectionCard(
            title: 'Monatsabrechnungen',
            subtitle: 'Freigabe durch Teamleitung oder PDL',
            action: TextButton(
              onPressed: () {},
              child: const Text('Alle anzeigen'),
            ),
            child: Column(
              children: [
                for (final s in appState.statements)
                  _StatementRow(statement: s),
              ],
            ),
          ),
        ],
      ),
    );
  }
}

class _TripRow extends StatelessWidget {
  const _TripRow({required this.trip});
  final Trip trip;

  @override
  Widget build(BuildContext context) {
    final sourceColor = trip.source == 'routing'
        ? NahbarColors.teal
        : trip.status == 'incomplete'
        ? NahbarColors.rose
        : NahbarColors.amber;
    return Container(
      padding: const EdgeInsets.symmetric(horizontal: 12, vertical: 10),
      decoration: const BoxDecoration(
        border: Border(bottom: BorderSide(color: NahbarColors.border)),
      ),
      child: Row(
        children: [
          Expanded(
            flex: 2,
            child: Text(
              trip.employeeName,
              style: const TextStyle(
                fontSize: 12.5,
                fontWeight: FontWeight.w600,
              ),
            ),
          ),
          Cell(
            Text(dateShort(trip.date), style: const TextStyle(fontSize: 12)),
          ),
          Expanded(
            flex: 2,
            child: Text(
              trip.from,
              maxLines: 1,
              overflow: TextOverflow.ellipsis,
              style: const TextStyle(fontSize: 12),
            ),
          ),
          Expanded(
            flex: 2,
            child: Text(
              trip.to,
              maxLines: 1,
              overflow: TextOverflow.ellipsis,
              style: const TextStyle(fontSize: 12),
            ),
          ),
          Cell(
            Text(
              '${trip.km.toStringAsFixed(1).replaceAll('.', ',')} km',
              style: const TextStyle(fontSize: 12, fontWeight: FontWeight.w600),
            ),
          ),
          Cell(
            Text(
              euro(trip.amountCents),
              style: const TextStyle(fontSize: 12, fontWeight: FontWeight.w700),
            ),
          ),
          Cell(
            StatusChip(
              trip.source == 'routing' ? 'Routing' : 'Schätzung',
              sourceColor,
            ),
          ),
          Cell(
            StatusChip(
              trip.status == 'complete' ? 'Vollständig' : 'Prüfen',
              trip.status == 'complete'
                  ? NahbarColors.green
                  : NahbarColors.rose,
            ),
          ),
        ],
      ),
    );
  }
}

class _StatementRow extends StatelessWidget {
  const _StatementRow({required this.statement});
  final TravelStatement statement;

  @override
  Widget build(BuildContext context) {
    final color = switch (statement.status) {
      'approved' => NahbarColors.green,
      'submitted' => NahbarColors.amber,
      'rejected' => NahbarColors.rose,
      _ => NahbarColors.blue,
    };
    return Container(
      padding: const EdgeInsets.symmetric(vertical: 12),
      decoration: const BoxDecoration(
        border: Border(bottom: BorderSide(color: NahbarColors.border)),
      ),
      child: Row(
        children: [
          Avatar(
            initials: initials(
              statement.employeeName.split(' ').first,
              statement.employeeName.split(' ').last,
            ),
            color: color,
          ),
          const SizedBox(width: 10),
          Expanded(
            flex: 2,
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Text(
                  statement.employeeName,
                  style: const TextStyle(
                    fontSize: 13,
                    fontWeight: FontWeight.w600,
                  ),
                ),
                Text(
                  '${statement.period} · ${statement.km.toStringAsFixed(1).replaceAll('.', ',')} km',
                  style: AppText.small,
                ),
              ],
            ),
          ),
          Text(
            euro(statement.amountCents),
            style: const TextStyle(fontSize: 14, fontWeight: FontWeight.w700),
          ),
          const SizedBox(width: 18),
          StatusChip(statement.statusLabel, color),
          const SizedBox(width: 12),
          if (statement.status == 'submitted')
            FilledButton(
              onPressed: appState.connected
                  ? null
                  : () {
                      appState.statements.removeWhere(
                        (s) => s.id == statement.id,
                      );
                      appState.statements.add(
                        TravelStatement(
                          id: statement.id,
                          employeeName: statement.employeeName,
                          period: statement.period,
                          km: statement.km,
                          status: 'approved',
                        ),
                      );
                      appState.refresh();
                    },
              style: FilledButton.styleFrom(
                padding: const EdgeInsets.symmetric(
                  horizontal: 12,
                  vertical: 9,
                ),
              ),
              child: const Text('Genehmigen'),
            )
          else
            OutlinedButton(
              onPressed: () {},
              style: OutlinedButton.styleFrom(
                padding: const EdgeInsets.symmetric(
                  horizontal: 12,
                  vertical: 9,
                ),
              ),
              child: const Text('Details'),
            ),
        ],
      ),
    );
  }
}

class _MobileTripList extends StatelessWidget {
  const _MobileTripList({required this.trips});
  final List<Trip> trips;

  @override
  Widget build(BuildContext context) {
    return Column(
      children: [
        for (final t in trips)
          MobileCard(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [
                Row(
                  children: [
                    Text(t.employeeName, style: const TextStyle(fontSize: 12.5, fontWeight: FontWeight.w700)),
                    const Spacer(),
                    Text(dateShort(t.date), style: AppText.small),
                  ],
                ),
                const SizedBox(height: 6),
                Text('${t.from} → ${t.to}', maxLines: 2, overflow: TextOverflow.ellipsis, style: const TextStyle(fontSize: 12)),
                const SizedBox(height: 6),
                Row(
                  children: [
                    Text('${t.km.toStringAsFixed(1).replaceAll('.', ',')} km', style: const TextStyle(fontSize: 12, fontWeight: FontWeight.w600)),
                    const SizedBox(width: 8),
                    Text(euro(t.amountCents), style: const TextStyle(fontSize: 12, fontWeight: FontWeight.w700)),
                    const Spacer(),
                    StatusChip(
                      t.source == 'routing' ? 'Routing' : 'Schätzung',
                      t.source == 'routing' ? NahbarColors.teal : NahbarColors.amber,
                    ),
                  ],
                ),
              ],
            ),
          ),
      ],
    );
  }
}
