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
import 'client_addon_prices.dart';
import 'client_care_levels.dart';
import 'client_documents.dart';
import 'client_intake_card.dart';
import 'client_overview.dart';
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
      selected: tab,
      onSelected: (id) => _show(context, id),
      tabs: [
        RecordTab(
          id: 'uebersicht',
          label: 'Übersicht',
          child: ClientOverview(
            client: client,
            onOpenBudgets: () => _show(context, 'budgets'),
          ),
        ),
        RecordTab(
          id: 'stammdaten',
          label: 'Stammdaten',
          child: page([
            _masterData(),
            if (appState.connected) ClientCareLevelsCard(client: client),
            SectionCard(
              title: 'Einsatzbedarf',
              child: CareSlotList(client: client, canEdit: canEditCareDemand),
            ),
            if (appState.connected && appState.can('rechnungen.lesen'))
              ClientAddonPricesCard(client: client),
            ClientIntakeCard(client: client),
          ]),
        ),
        RecordTab(
          id: 'kontakte',
          label: 'Kontakte',
          child: page(_contacts(context)),
        ),
        RecordTab(
          id: 'budgets',
          label: 'Budgets',
          child: page([_budget(context)]),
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

  Widget _masterData() => SectionCard(
    title: 'Stammdaten',
    child: Column(
      children: [
        InfoRow(
          label: 'Geburtsdatum',
          value: dateDe(client.birthDate),
          icon: Icons.cake_outlined,
        ),
        if (client.clientNumber.isNotEmpty)
          InfoRow(
            label: 'Kundennummer',
            value: client.clientNumber,
            icon: Icons.numbers,
          ),
        if (client.identifier.isNotEmpty)
          InfoRow(label: 'Kennung', value: client.identifier, icon: Icons.tag),
        InfoRow(
          label: 'Pflegegrad',
          value: client.careLevelLabel,
          icon: Icons.accessibility_new_outlined,
        ),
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
        ClientPayerRow(client),
        InfoRow(
          label: 'Abrechnung',
          value: client.billingMode,
          icon: Icons.receipt_outlined,
        ),
        if (client.careHints.isNotEmpty)
          InfoRow(
            label: 'Besonderheiten',
            value: client.careHints,
            icon: Icons.priority_high_outlined,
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
    final hasDoctor = intake.gpName.isNotEmpty || intake.gpPhone.isNotEmpty;
    final hasHomeCare = intake.homeCareService == 'yes';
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
      if (hasDoctor || hasHomeCare)
        SectionCard(
          title: 'Ärzte und andere Dienste',
          child: Column(
            children: [
              if (hasDoctor)
                InfoRow(
                  label: 'Hausarzt',
                  value: [
                    intake.gpName,
                    intake.gpPhone,
                  ].where((text) => text.isNotEmpty).join(' · '),
                  icon: Icons.medical_services_outlined,
                ),
              if (hasHomeCare)
                InfoRow(
                  label: 'Ambulanter Dienst',
                  value: intake.homeCareServiceName.isEmpty
                      ? 'vorhanden, Name nicht erfasst'
                      : intake.homeCareServiceName,
                  icon: Icons.home_work_outlined,
                ),
            ],
          ),
        ),
    ];
  }

  Widget _budget(BuildContext context) {
    return SectionCard(
      title: 'Budget & Leistungen',
      subtitle: 'Jahreskonto ${client.account.year} · Entlastungsbetrag',
      action: StatusChip(
        '${client.usedPercent.toStringAsFixed(0)} %',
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
