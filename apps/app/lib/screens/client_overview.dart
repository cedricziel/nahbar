import 'package:go_router/go_router.dart';
import 'package:material_ui/material_ui.dart';

import '../access.dart';
import '../address_position.dart';
import '../app_state.dart';
import '../budget_account_view.dart';
import '../buttons.dart';
import '../care_slot_list.dart';
import '../client_deadlines.dart';
import '../models.dart';
import '../theme.dart';
import '../widgets.dart';
import 'client_absences.dart';
import 'payer_detail.dart';

/// The tab "Übersicht" of the client page: the Besonderheiten, then tiles in
/// two columns, one below the other on a narrow page.
class ClientOverview extends StatelessWidget {
  const ClientOverview({
    super.key,
    required this.client,
    required this.onOpenBudgets,
  });

  final Client client;
  final VoidCallback onOpenBudgets;

  @override
  Widget build(BuildContext context) => LayoutBuilder(
    builder: (context, constraints) {
      final areas = _areas(context);
      final budget = SectionCard(
        title: 'Budget ${client.account.year}',
        inlineAction: true,
        action: AppButton.tertiary(
          onPressed: onOpenBudgets,
          label: 'Details',
          size: ButtonSize.small,
        ),
        child: ClientBudgetSummary(client),
      );
      final deadlines = _Deadlines(client);
      final visits = _ClientVisits(key: ValueKey(client.id), client: client);
      final absences =
          appState.connected && appState.can('dienstplan.bearbeiten')
          ? ClientAbsencesCard(client: client)
          : null;
      final twoColumns =
          constraints.maxWidth - 2 * context.pageGutter >= wideWidth;
      return SingleChildScrollView(
        padding: context.pagePadding,
        child: _stack([
          if (client.careHints.isNotEmpty)
            WarningNotice(
              client.careHints,
              title: 'Besonderheiten des Kunden',
              icon: Icons.priority_high_outlined,
            ),
          if (client.positionStatus?.known == false)
            AddressPosition(
              owner: PositionOwner.client,
              id: client.id,
              status: client.positionStatus,
            ),
          // The wide header shows these already.
          if (!PageHeader.recordIsWide(context, constraints.maxWidth))
            _keyData(),
          if (twoColumns)
            Row(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Expanded(child: _stack([areas, deadlines, ?absences])),
                const SizedBox(width: AppSpacing.lg),
                Expanded(child: _stack([budget, visits])),
              ],
            )
          else ...[
            areas,
            budget,
            deadlines,
            visits,
            ?absences,
          ],
        ]),
      );
    },
  );

  Widget _stack(List<Widget> cards) => Column(
    crossAxisAlignment: CrossAxisAlignment.stretch,
    children: [
      for (final (index, card) in cards.indexed) ...[
        if (index > 0) const SizedBox(height: AppSpacing.lg),
        card,
      ],
    ],
  );

  Widget _areas(BuildContext context) => SectionCard(
    title: 'Bereiche',
    child: Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        Row(
          children: [
            const Expanded(child: Text(clientArea, style: AppText.infoValue)),
            StatusChip(
              client.statusLabel,
              client.status == 'active'
                  ? context.colors.green
                  : context.colors.amber,
            ),
          ],
        ),
        CareSlotList(client: client, canEdit: false),
        const SizedBox(height: AppSpacing.xs),
        Text('Stunden in diesem Monat', style: context.smallText),
        PlanActualLine(client),
      ],
    ),
  );

  Widget _keyData() => SectionCard(
    title: 'Auf einen Blick',
    child: Column(
      children: [
        InfoRow(
          label: 'Anschrift',
          value: client.address,
          icon: Icons.location_on_outlined,
        ),
        InfoRow(
          label: 'Telefon',
          value: client.phone,
          icon: Icons.phone_outlined,
        ),
        InfoRow(
          label: 'Geburtsdatum',
          value: dateDe(client.birthDate),
          icon: Icons.cake_outlined,
        ),
        ClientPayerRow(client),
      ],
    ),
  );
}

/// The payer of a client, with its contacts one tap away.
class ClientPayerRow extends StatelessWidget {
  const ClientPayerRow(this.client, {super.key});
  final Client client;

  @override
  Widget build(BuildContext context) {
    final payerId = client.payerId ?? '';
    return InfoRow(
      label: 'Kostenträger',
      value: client.payer,
      icon: Icons.account_balance_outlined,
      trailing: payerId.isEmpty || !mayOpen(appState.access, '/payers')
          ? null
          : AppIconButton(
              tooltip: 'Kostenträger und Ansprechpartner öffnen',
              icon: Icons.chevron_right,
              onPressed: () => context.push(payerPath(payerId)),
            ),
    );
  }
}

class _Deadlines extends StatelessWidget {
  const _Deadlines(this.client);
  final Client client;

  @override
  Widget build(BuildContext context) {
    final colors = context.colors;
    final deadlines = clientDeadlines(client, DateTime.now());
    return SectionCard(
      title: 'Fristen',
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          for (final deadline in deadlines)
            _TileRow(
              title: deadline.label,
              detail: deadline.date == null ? null : dateDe(deadline.date!),
              chip: StatusChip(deadline.status, switch (deadline.urgency) {
                DeadlineUrgency.passed => colors.rose,
                DeadlineUrgency.soon => colors.amber,
                DeadlineUrgency.later => colors.muted,
              }),
            ),
          if (deadlines.isEmpty)
            Text('Keine Fristen hinterlegt.', style: context.smallText),
        ],
      ),
    );
  }
}

/// A line of a tile: what it is, a detail below, its state on the right.
class _TileRow extends StatelessWidget {
  const _TileRow({required this.title, this.detail, required this.chip});
  final String title;
  final String? detail;
  final Widget chip;

  @override
  Widget build(BuildContext context) => Padding(
    padding: const EdgeInsets.symmetric(vertical: AppSpacing.sm),
    child: Row(
      children: [
        Expanded(
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Text(title, style: AppText.infoValue),
              if (detail case final text?) Text(text, style: context.smallText),
            ],
          ),
        ),
        const SizedBox(width: AppSpacing.sm),
        chip,
      ],
    ),
  );
}

/// The next planned and the last visits of a client.
class _ClientVisits extends StatefulWidget {
  const _ClientVisits({super.key, required this.client});
  final Client client;

  @override
  State<_ClientVisits> createState() => _ClientVisitsState();
}

class _ClientVisitsState extends State<_ClientVisits> {
  static const _shown = 3;

  late Future<List<Visit>> _visits = _load();

  Future<List<Visit>> _load() {
    final now = DateTime.now();
    return appState.visitsOfClient(
      widget.client,
      DateTime(now.year, now.month - 3, now.day),
      DateTime(now.year, now.month + 2, now.day),
    );
  }

  @override
  Widget build(BuildContext context) => SectionCard(
    title: 'Einsätze',
    inlineAction: true,
    action: AppButton.tertiary(
      onPressed: () => context.go(
        Uri(
          path: '/termine',
          queryParameters: {'client': widget.client.id},
        ).toString(),
      ),
      label: 'Alle anzeigen',
      size: ButtonSize.small,
    ),
    child: FutureBuilder<List<Visit>>(
      future: _visits,
      builder: (context, snapshot) {
        if (snapshot.hasError) {
          return LoadError(
            title: 'Die Einsätze konnten nicht geladen werden.',
            error: snapshot.error,
            onRetry: () => setState(() => _visits = _load()),
          );
        }
        final visits = snapshot.data;
        if (visits == null) return const SoftProgress.loading();
        final now = DateTime.now();
        final next =
            visits
                .where(
                  (v) =>
                      v.end.isAfter(now) &&
                      (v.status == 'planned' || v.status == 'in_progress'),
                )
                .toList()
              ..sort((a, b) => a.start.compareTo(b.start));
        final last =
            visits
                .where((v) => !next.contains(v) && v.start.isBefore(now))
                .toList()
              ..sort((a, b) => b.start.compareTo(a.start));
        return Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            ..._rows('Nächste Einsätze', next, 'Keine Einsätze geplant.'),
            const Divider(height: AppSpacing.xl),
            ..._rows('Letzte Einsätze', last, 'Noch keine Einsätze erfasst.'),
          ],
        );
      },
    ),
  );

  List<Widget> _rows(String title, List<Visit> visits, String empty) => [
    Text(title, style: context.labelText),
    for (final visit in visits.take(_shown)) _visit(visit),
    if (visits.isEmpty)
      Padding(
        padding: const EdgeInsets.only(top: AppSpacing.xs),
        child: Text(empty, style: context.smallText),
      ),
  ];

  Widget _visit(Visit visit) {
    final status = visitStatusStyle(context, visit.status);
    return _TileRow(
      title:
          '${dateDe(visit.start)} · '
          '${timeDe(visit.start)}–${timeDe(visit.end)}',
      detail: '${visit.serviceName} · ${visit.employeeName}',
      chip: StatusChip(status.label, status.color),
    );
  }
}

/// The month's planned (Soll) and completed (Ist) hours of a client with the
/// difference between them.
class PlanActualLine extends StatelessWidget {
  const PlanActualLine(this.client, {super.key});
  final Client client;

  @override
  Widget build(BuildContext context) => Text(
    '${hours(client.plannedHours)} Soll · ${hours(client.actualHours)} Ist · '
    'Abweichung ${signedHours(client.actualHours - client.plannedHours)}',
    key: const Key('plan-actual'),
  );
}
