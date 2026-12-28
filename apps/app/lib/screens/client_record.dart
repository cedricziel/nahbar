import 'package:material_ui/material_ui.dart';
import 'package:go_router/go_router.dart';

import '../access.dart';
import '../app_state.dart';
import '../budget_account_view.dart';
import '../budget_adjustments.dart';
import '../buttons.dart';
import '../care_slot_list.dart';
import '../models.dart';
import '../record_tabs.dart';
import '../theme.dart';
import '../widgets.dart';
import 'client_absences.dart';
import 'client_addon_prices.dart';
import 'client_documents.dart';
import 'client_intake_card.dart';
import 'history.dart';

/// The tabs of the client page (the "Kundenakte"). A tab whose content the
/// role may not see is left out.
class ClientRecord extends StatelessWidget {
  const ClientRecord({
    super.key,
    required this.client,
    required this.canEditCareDemand,
    this.tab,
  });

  final Client client;
  final bool canEditCareDemand;
  final String? tab;

  /// Replaces the location, so the open tab survives a reload and can be
  /// linked. Without a router the tabs still switch.
  void _show(BuildContext context, String id) => GoRouter.maybeOf(context)?.go(
    Uri(path: '/clients/${client.id}', queryParameters: {'tab': id}).toString(),
  );

  @override
  Widget build(BuildContext context) {
    Widget page(List<Widget> cards) => SingleChildScrollView(
      padding: context.pagePadding,
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          for (final (index, card) in cards.indexed) ...[
            if (index > 0) const SizedBox(height: AppSpacing.lg),
            card,
          ],
        ],
      ),
    );
    return RecordTabs(
      scrollable: true,
      selected: tab,
      onSelected: (id) => _show(context, id),
      tabs: [
        RecordTab(
          id: 'uebersicht',
          label: 'Übersicht',
          child: page([
            if (client.careHints.isNotEmpty)
              WarningNotice(
                client.careHints,
                title: 'Besonderheiten des Kunden',
                icon: Icons.priority_high_outlined,
              ),
            _Pair(_keyData(), _shortBudget(context)),
            _ClientVisits(key: ValueKey(client.id), client: client),
            SectionCard(
              title: 'Einsatzbedarf',
              child: CareSlotList(client: client, canEdit: canEditCareDemand),
            ),
            if (appState.connected && appState.can('dienstplan.bearbeiten'))
              ClientAbsencesCard(client: client),
          ]),
        ),
        RecordTab(
          id: 'stammdaten',
          label: 'Stammdaten',
          child: page([_masterData(), ClientIntakeCard(client: client)]),
        ),
        RecordTab(
          id: 'kontakte',
          label: 'Kontakte',
          child: page(_contacts(context)),
        ),
        RecordTab(
          id: 'budgets',
          label: 'Budgets',
          child: page([
            _budget(context),
            if (appState.connected && appState.can('rechnungen.lesen'))
              ClientAddonPricesCard(client: client),
          ]),
        ),
        if (appState.can('kundendokumente.lesen'))
          RecordTab(
            id: 'dokumente',
            label: 'Dokumente',
            child: page([
              ClientDocumentsCard(clientId: client.id, state: appState),
            ]),
          ),
        if (appState.canViewChangeLog)
          historyTab(context, entity: 'client', entityId: client.id),
      ],
    );
  }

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
        InfoRow(
          label: 'Kostenträger',
          value: client.payer,
          icon: Icons.account_balance_outlined,
        ),
      ],
    ),
  );

  Widget _shortBudget(BuildContext context) => SectionCard(
    title: 'Budget kurz',
    action: AppButton.tertiary(
      onPressed: () => _show(context, 'budgets'),
      label: 'Details',
    ),
    child: Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        ClientBudgetHint(client),
        const SizedBox(height: AppSpacing.sm),
        InfoRow(
          label: 'Entlastungsbetrag',
          value: client.reliefLabel,
          icon: Icons.volunteer_activism_outlined,
        ),
        PlanActualLine(client),
      ],
    ),
  );

  Widget _masterData() => SectionCard(
    title: 'Stammdaten',
    child: Column(
      children: [
        InfoRow(
          label: 'Geburtsdatum',
          value: dateDe(client.birthDate),
          icon: Icons.cake_outlined,
        ),
        if (client.identifier.isNotEmpty)
          InfoRow(label: 'Kennung', value: client.identifier, icon: Icons.tag),
        if (client.insuranceNumber.isNotEmpty)
          InfoRow(
            label: 'Versichertennummer',
            value: client.insuranceNumber,
            icon: Icons.badge_outlined,
          ),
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
          label: 'Kostenträger',
          value: client.payer,
          icon: Icons.account_balance_outlined,
        ),
        InfoRow(
          label: 'Abrechnung',
          value: client.billingMode,
          icon: Icons.receipt_outlined,
        ),
        if (!appState.connected)
          const InfoRow(
            label: 'Vertragsbeginn',
            value: '01.03.2025',
            icon: Icons.event_outlined,
          ),
        const Divider(height: 24),
        Align(
          alignment: Alignment.centerLeft,
          child: Text(
            client.notes.isEmpty
                ? 'Keine besonderen Hinweise hinterlegt.'
                : client.notes,
            style: AppText.body,
          ),
        ),
      ],
    ),
  );

  List<Widget> _contacts(BuildContext context) {
    final intake = client.intake;
    return [
      SectionCard(
        title: 'Angehörige',
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            for (final contact in client.contacts)
              InfoRow(
                label: '${contact.name} · ${contact.relation}',
                value: [
                  contact.phone,
                  contact.email,
                  contact.address,
                ].where((text) => text.isNotEmpty).join(' · '),
                icon: Icons.contact_phone_outlined,
                trailing: contact.authorized
                    ? StatusChip('Bevollmächtigt', context.colors.teal)
                    : null,
              ),
            if (client.contacts.isEmpty)
              Text('Keine Kontakte hinterlegt.', style: context.smallText),
          ],
        ),
      ),
      if (intake.gpName.isNotEmpty || intake.gpPhone.isNotEmpty)
        SectionCard(
          title: 'Ärztliche Versorgung',
          child: InfoRow(
            label: 'Hausarzt',
            value: [
              intake.gpName,
              intake.gpPhone,
            ].where((text) => text.isNotEmpty).join(' · '),
            icon: Icons.medical_services_outlined,
          ),
        ),
    ];
  }

  Widget _budget(BuildContext context) {
    return SectionCard(
      title: 'Budget & Leistungen',
      subtitle: 'Jahreskonto ${client.account.year} · Entlastungsbetrag',
      action: StatusChip(
        '${client.budgetPercent.toStringAsFixed(0)} %',
        client.budgetPercent >= 80 ? context.colors.amber : context.colors.teal,
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          InfoRow(
            label: 'Entlastungsbetrag',
            value: client.reliefLabel,
            icon: Icons.volunteer_activism_outlined,
          ),
          BudgetAccountView(client),
          if (mayOpen(appState.access, '/budgets'))
            Align(
              alignment: Alignment.centerLeft,
              child: AppButton.tertiary(
                onPressed: () => context.go('/budgets?client=${client.id}'),
                icon: Icons.account_balance_wallet_outlined,
                label: 'Budgetsteuerung öffnen',
              ),
            ),
          if (appState.connected)
            BudgetAdjustmentsSection(
              state: appState,
              clientId: client.id,
              year: client.account.year,
            ),
          const SizedBox(height: 22),
          Text('Geplante Leistungen', style: context.labelText),
          const SizedBox(height: AppSpacing.sm),
          PlanActualLine(client),
          if (!appState.connected) ...[
            _ServiceLine(
              name: 'Einzelbetreuung',
              detail:
                  '${hours(client.plannedHours)} geplant · ${hours(client.actualHours)} erbracht',
              amount: 7800,
            ),
            _ServiceLine(
              name: 'Hauswirtschaft',
              detail: '4,0 h geplant · 4,0 h erbracht',
              amount: 2600,
            ),
          ],
        ],
      ),
    );
  }
}

/// Two cards side by side on a wide page, else one below the other.
class _Pair extends StatelessWidget {
  const _Pair(this.first, this.second);
  final Widget first;
  final Widget second;

  @override
  Widget build(BuildContext context) => LayoutBuilder(
    builder: (context, constraints) {
      if (constraints.maxWidth < wideWidth) {
        return Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            first,
            const SizedBox(height: AppSpacing.lg),
            second,
          ],
        );
      }
      return Row(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Expanded(child: first),
          const SizedBox(width: AppSpacing.lg),
          Expanded(child: second),
        ],
      );
    },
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
  Widget build(BuildContext context) => FutureBuilder<List<Visit>>(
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
      Widget card(
        String title,
        List<Visit> rows,
        String empty, {
        Widget? action,
      }) => SectionCard(
        title: title,
        action: action,
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            for (final visit in rows.take(4)) _VisitHistory(visit),
            if (rows.isEmpty) Text(empty, style: context.smallText),
          ],
        ),
      );
      return _Pair(
        card('Nächste Einsätze', next, 'Keine Einsätze geplant.'),
        card(
          'Letzte Einsätze',
          last,
          'Noch keine Einsätze erfasst.',
          action: AppButton.tertiary(
            onPressed: () => context.go(
              Uri(
                path: '/termine',
                queryParameters: {'client': widget.client.id},
              ).toString(),
            ),
            label: 'Alle anzeigen',
          ),
        ),
      );
    },
  );
}

class _ServiceLine extends StatelessWidget {
  const _ServiceLine({
    required this.name,
    required this.detail,
    required this.amount,
  });
  final String name;
  final String detail;
  final int amount;

  @override
  Widget build(BuildContext context) {
    return Padding(
      padding: const EdgeInsets.symmetric(vertical: 7),
      child: Row(
        children: [
          Container(
            width: 34,
            height: 34,
            decoration: BoxDecoration(
              color: context.colors.tealSoft,
              borderRadius: BorderRadius.circular(9),
            ),
            child: Icon(
              Icons.volunteer_activism_outlined,
              size: 17,
              color: context.colors.teal,
            ),
          ),
          const SizedBox(width: 10),
          Expanded(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Text(
                  name,
                  style: const TextStyle(
                    fontSize: 12.5,
                    fontWeight: FontWeight.w600,
                  ),
                ),
                Text(detail, style: context.smallText),
              ],
            ),
          ),
          Text(
            euro(amount),
            style: const TextStyle(fontSize: 12.5, fontWeight: FontWeight.w700),
          ),
        ],
      ),
    );
  }
}

class _VisitHistory extends StatelessWidget {
  const _VisitHistory(this.visit);
  final Visit visit;

  @override
  Widget build(BuildContext context) {
    return Padding(
      padding: const EdgeInsets.symmetric(vertical: AppSpacing.sm),
      child: Row(
        children: [
          SizedBox(
            width: 80,
            child: Text(
              dateDe(visit.start),
              style: const TextStyle(fontSize: 12, fontWeight: FontWeight.w600),
            ),
          ),
          Expanded(
            child: Text(
              '${visit.serviceName} · ${visit.employeeName}',
              style: const TextStyle(fontSize: 12.5),
            ),
          ),
          Flexible(
            child: Wrap(
              alignment: WrapAlignment.end,
              crossAxisAlignment: WrapCrossAlignment.center,
              spacing: 14,
              runSpacing: AppSpacing.xs,
              children: [
                Text(
                  '${timeDe(visit.start)}–${timeDe(visit.end)}',
                  style: context.smallText,
                ),
                switch (visit.status) {
                  'completed' => StatusChip(
                    'Abgeschlossen',
                    context.colors.green,
                  ),
                  'in_progress' => StatusChip('Läuft', context.colors.amber),
                  'cancelled' => StatusChip('Abgesagt', context.colors.muted),
                  'missed' => StatusChip('Ausgefallen', context.colors.rose),
                  _ => StatusChip('Geplant', context.colors.blue),
                },
              ],
            ),
          ),
        ],
      ),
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
