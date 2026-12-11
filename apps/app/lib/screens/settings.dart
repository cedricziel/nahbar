import 'package:flutter/material.dart';
import 'package:go_router/go_router.dart';

import '../access.dart' show Scope;
import '../app_state.dart';
import '../models.dart';
import '../theme.dart';
import '../widgets.dart';
import 'assistant.dart' show showMcpKeys;
import 'billing_details.dart';
import 'catalog_dialogs.dart';
import 'client_choices.dart';
import 'datev_settings.dart';
import 'dunning_fees.dart';
import 'mileage_rate.dart';
import 'modules.dart';
import 'personal_data.dart';
import 'roles.dart';
import 'document_intervals.dart';
import 'tenant_profile.dart';
import 'users.dart';
import 'webhooks.dart';

enum SettingsSection {
  users('users', 'Benutzer & Zugänge'),
  webhooks('webhooks', 'Webhooks'),
  services('services', 'Leistungen & Preise'),
  payers('payers', 'Kostenträger'),
  clientChoices('client-choices', 'Kundenlisten'),
  tenant('tenant', 'Mandant'),
  billing('billing', 'Rechnungsdaten'),
  mileage('mileage', 'Fahrtkosten'),
  dunning('dunning', 'Mahnwesen'),
  accounting('accounting', 'Buchhaltung'),
  privacy('privacy', 'Datenschutz'),
  modules('modules', 'Module'),
  roles('roles', 'Rollen');

  const SettingsSection(this.slug, this.label);
  final String slug;
  final String label;

  String get path => '/settings/$slug';

  bool get available => switch (this) {
    users => appState.connected && appState.can('zugaenge.verwalten'),
    webhooks => appState.canManageWebhooks,
    clientChoices => appState.can('klienten.lesen'),
    mileage => appState.access.moduleActive('fahrtkosten'),
    dunning => appState.access.moduleActive('mahnwesen'),
    accounting => appState.can('buchhaltung.exportieren'),
    modules => appState.can('module.verwalten'),
    roles => appState.connected && appState.can('rollen.verwalten'),
    _ => true,
  };

  Widget get _view => switch (this) {
    users => const SingleChildScrollView(child: UsersCard()),
    webhooks => const SingleChildScrollView(child: WebhooksCard()),
    services => _ServicesTab(),
    payers => _PayersTab(),
    clientChoices => const SingleChildScrollView(child: ClientChoicesCard()),
    tenant => SingleChildScrollView(
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          const TenantProfileCard(),
          const SizedBox(height: 16),
          const FullTimeHoursCard(),
          const SizedBox(height: 16),
          const VacationCutoffCard(),
          if (appState.can('mandant.verwalten')) ...[
            const SizedBox(height: 16),
            const DocumentIntervalsCard(),
          ],
        ],
      ),
    ),
    billing => const SingleChildScrollView(child: BillingDetailsCard()),
    mileage => const SingleChildScrollView(child: MileageRateCard()),
    dunning => const SingleChildScrollView(child: DunningFeesCard()),
    accounting => const SingleChildScrollView(child: DatevSettingsCard()),
    privacy => const SingleChildScrollView(child: RetentionCard()),
    modules => const SingleChildScrollView(child: ModulesCard()),
    roles => const SingleChildScrollView(child: RolesCard()),
  };
}

class SettingsPage extends StatelessWidget {
  const SettingsPage({super.key, this.section, this.onSectionChanged});

  final SettingsSection? section;
  final ValueChanged<SettingsSection>? onSectionChanged;

  @override
  Widget build(BuildContext context) {
    final tabs = SettingsSection.values.where((tab) => tab.available).toList();
    final selected = tabs
        .indexOf(section ?? tabs.first)
        .clamp(0, tabs.length - 1);

    return DefaultTabController(
      length: tabs.length,
      initialIndex: selected,
      key: ValueKey((section, tabs.length)),
      child: Padding(
        padding: context.pagePadding,
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            PageHeader(
              title: 'Einstellungen',
              subtitle:
                  '${appState.tenant} · Leistungen, Preise, Kostenträger und Rollen',
              actions: [
                if (appState.canViewChangeLog)
                  OutlinedButton.icon(
                    onPressed: () => context.go('/settings/changes'),
                    icon: const Icon(Icons.history, size: 16),
                    label: const Text('Änderungsprotokoll'),
                  ),
                if (appState.connected &&
                    appState.can('zugaenge.verwalten', scope: Scope.alle))
                  OutlinedButton.icon(
                    onPressed: () => showMcpKeys(context),
                    icon: const Icon(Icons.key_outlined, size: 16),
                    label: const Text('MCP-Zugang'),
                  ),
              ],
            ),
            const SizedBox(height: 18),
            Container(
              decoration: BoxDecoration(
                color: context.colors.surface,
                borderRadius: BorderRadius.circular(14),
                border: Border.all(color: context.colors.border),
              ),
              child: TabBar(
                isScrollable: true,
                tabAlignment: TabAlignment.start,
                labelColor: context.colors.teal,
                unselectedLabelColor: context.colors.muted,
                indicatorColor: context.colors.teal,
                dividerColor: context.colors.border,
                onTap: (i) {
                  if (i != selected) onSectionChanged?.call(tabs[i]);
                },
                tabs: [for (final tab in tabs) Tab(text: tab.label)],
              ),
            ),
            const SizedBox(height: 16),
            Flexible(
              child: SizedBox(
                height: 560,
                child: Builder(
                  builder: (context) =>
                      NotificationListener<ScrollEndNotification>(
                        onNotification: (notification) {
                          if (notification.depth == 0 &&
                              notification.metrics.axis == Axis.horizontal &&
                              onSectionChanged != null) {
                            final index = DefaultTabController.of(context)
                                .index;
                            if (index != selected) {
                              WidgetsBinding.instance.addPostFrameCallback((_) {
                                if (context.mounted)
                                  onSectionChanged!(tabs[index]);
                              });
                            }
                          }
                          return false;
                        },
                        child: TabBarView(
                          children: [for (final tab in tabs) tab._view],
                        ),
                      ),
                ),
              ),
            ),
          ],
        ),
      ),
    );
  }
}

class _ServicesTab extends StatelessWidget {
  @override
  Widget build(BuildContext context) {
    return SingleChildScrollView(
      child: SectionCard(
        title: 'Leistungskatalog',
        table: true,
        tableMinWidth: 860,
        mobileChild: _MobileServiceList(services: appState.serviceTypes),
        subtitle:
            'Musterpreise · pro Stunde, umsatzsteuerfrei nach § 4 Nr. 16g UStG',
        action: TextButton.icon(
          onPressed: appState.can('kataloge.bearbeiten')
              ? () => _editService(context)
              : null,
          icon: const Icon(Icons.add, size: 16),
          label: const Text('Leistung'),
        ),
        child: Column(
          children: [
            Container(
              padding: const EdgeInsets.symmetric(horizontal: 12, vertical: 9),
              decoration: BoxDecoration(
                color: context.colors.paper,
                borderRadius: BorderRadius.circular(10),
              ),
              child: Row(
                children: [
                  Cell(Text('LEISTUNG', style: context.labelText), flex: 3),
                  Cell(Text('KATEGORIE', style: context.labelText), flex: 2),
                  Cell(Text('EINHEIT', style: context.labelText)),
                  Cell(Text('PREIS', style: context.labelText)),
                  Cell(Text('AKTIV', style: context.labelText)),
                  SizedBox(width: 40),
                ],
              ),
            ),
            for (final s in appState.serviceTypes)
              InkWell(
                onTap: appState.can('kataloge.bearbeiten')
                    ? () => _editService(context, s)
                    : null,
                child: Container(
                  padding: const EdgeInsets.symmetric(
                    horizontal: 12,
                    vertical: 10,
                  ),
                  decoration: BoxDecoration(
                    border: Border(
                      bottom: BorderSide(color: context.colors.border),
                    ),
                  ),
                  child: Row(
                    children: [
                      Expanded(
                        flex: 3,
                        child: Row(
                          children: [
                            Container(
                              width: 30,
                              height: 30,
                              decoration: BoxDecoration(
                                color: context.colors.tealSoft,
                                borderRadius: BorderRadius.circular(8),
                              ),
                              child: Icon(
                                Icons.volunteer_activism_outlined,
                                size: 16,
                                color: context.colors.teal,
                              ),
                            ),
                            const SizedBox(width: 9),
                            Expanded(
                              child: Column(
                                crossAxisAlignment: CrossAxisAlignment.start,
                                children: [
                                  Text(
                                    s.name,
                                    style: const TextStyle(
                                      fontSize: 12.5,
                                      fontWeight: FontWeight.w600,
                                    ),
                                  ),
                                  if (_addonHint(s) case final hint?)
                                    Text(hint, style: context.smallText),
                                ],
                              ),
                            ),
                          ],
                        ),
                      ),
                      Expanded(
                        flex: 2,
                        child: Text(
                          s.categoryLabel,
                          style: const TextStyle(fontSize: 12),
                        ),
                      ),
                      Cell(
                        Text(
                          s.perVisit ? 'Einsatz' : 'Stunde',
                          style: const TextStyle(fontSize: 12),
                        ),
                      ),
                      Cell(_PriceText(s)),
                      Cell(
                        s.active
                            ? StatusChip('Aktiv', context.colors.green)
                            : StatusChip('Inaktiv', context.colors.muted),
                      ),
                      SizedBox(
                        width: 40,
                        child: _RowMenu(
                          onEdit: () => _editService(context, s),
                          onRemove: () => _removeService(context, s),
                        ),
                      ),
                    ],
                  ),
                ),
              ),
          ],
        ),
      ),
    );
  }
}

class _PayersTab extends StatelessWidget {
  @override
  Widget build(BuildContext context) {
    return SingleChildScrollView(
      child: SectionCard(
        title: 'Kostenträger',
        subtitle: 'Pflegekassen, Selbstzahler und öffentliche Stellen',
        action: TextButton.icon(
          onPressed: appState.can('kataloge.bearbeiten')
              ? () => _editPayer(context)
              : null,
          icon: const Icon(Icons.add, size: 16),
          label: const Text('Kostenträger'),
        ),
        child: Column(
          children: [
            for (final p in appState.payers)
              InkWell(
                onTap: appState.can('kataloge.bearbeiten')
                    ? () => _editPayer(context, p)
                    : null,
                child: Container(
                  padding: const EdgeInsets.symmetric(vertical: 11),
                  decoration: BoxDecoration(
                    border: Border(
                      bottom: BorderSide(color: context.colors.border),
                    ),
                  ),
                  child: Row(
                    children: [
                      Container(
                        width: 36,
                        height: 36,
                        decoration: BoxDecoration(
                          color: context.colors.blueSoft,
                          borderRadius: BorderRadius.circular(9),
                        ),
                        child: Icon(
                          Icons.account_balance_outlined,
                          size: 18,
                          color: context.colors.blue,
                        ),
                      ),
                      const SizedBox(width: 10),
                      Expanded(
                        child: Column(
                          crossAxisAlignment: CrossAxisAlignment.start,
                          children: [
                            Text(
                              p.name,
                              style: const TextStyle(
                                fontSize: 13,
                                fontWeight: FontWeight.w600,
                              ),
                            ),
                            Text(
                              '${p.typeLabel}${p.ik.isEmpty ? '' : ' · IK ${p.ik}'}',
                              style: context.smallText,
                            ),
                          ],
                        ),
                      ),
                      p.active
                          ? StatusChip('Aktiv', context.colors.green)
                          : StatusChip('Inaktiv', context.colors.muted),
                      const SizedBox(width: 8),
                      _RowMenu(
                        onEdit: () => _editPayer(context, p),
                        onRemove: () => _removePayer(context, p),
                      ),
                    ],
                  ),
                ),
              ),
          ],
        ),
      ),
    );
  }
}

class _MobileServiceList extends StatelessWidget {
  const _MobileServiceList({required this.services});
  final List<ServiceType> services;

  @override
  Widget build(BuildContext context) {
    return Column(
      children: [
        for (final s in services)
          MobileCard(
            onTap: appState.can('kataloge.bearbeiten')
                ? () => _editService(context, s)
                : null,
            child: Row(
              children: [
                Container(
                  width: 32,
                  height: 32,
                  decoration: BoxDecoration(
                    color: context.colors.tealSoft,
                    borderRadius: BorderRadius.circular(8),
                  ),
                  child: Icon(
                    Icons.volunteer_activism_outlined,
                    size: 16,
                    color: context.colors.teal,
                  ),
                ),
                const SizedBox(width: 9),
                Expanded(
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      Text(
                        s.name,
                        style: const TextStyle(
                          fontSize: 12.5,
                          fontWeight: FontWeight.w700,
                        ),
                      ),
                      Text(
                        [
                          s.categoryLabel,
                          if (s.perVisit) 'je Einsatz',
                          if (!s.active) 'inaktiv',
                        ].join(' · '),
                        style: context.smallText,
                      ),
                      if (_addonHint(s) case final hint?)
                        Text(hint, style: context.smallText),
                    ],
                  ),
                ),
                _PriceText(s),
                _RowMenu(
                  onEdit: () => _editService(context, s),
                  onRemove: () => _removeService(context, s),
                ),
              ],
            ),
          ),
      ],
    );
  }
}

/// Edit and remove menu shared by catalogue rows; hidden for roles that may
/// not change master data.
class _RowMenu extends StatelessWidget {
  const _RowMenu({required this.onEdit, required this.onRemove});
  final VoidCallback onEdit;
  final VoidCallback onRemove;

  @override
  Widget build(BuildContext context) {
    if (!appState.can('kataloge.bearbeiten')) return const SizedBox(width: 40);
    return PopupMenuButton<String>(
      tooltip: 'Aktionen',
      icon: Icon(Icons.more_horiz, size: 18, color: context.colors.muted),
      onSelected: (value) => value == 'edit' ? onEdit() : onRemove(),
      itemBuilder: (_) => const [
        PopupMenuItem(value: 'edit', child: Text('Bearbeiten')),
        PopupMenuItem(value: 'remove', child: Text('Entfernen')),
      ],
    );
  }
}

void _editService(BuildContext context, [ServiceType? service]) =>
    showServiceTypeDialog(context, existing: service);

void _removeService(BuildContext context, ServiceType service) =>
    confirmRemoval(
      context,
      label: service.name,
      remove: () => appState.deleteServiceType(service),
    );

void _editPayer(BuildContext context, [Payer? payer]) =>
    showPayerDialog(context, existing: payer);

void _removePayer(BuildContext context, Payer payer) => confirmRemoval(
  context,
  label: payer.name,
  remove: () => appState.deletePayer(payer),
);

/// „+ Anfahrtspauschale je Einsatz“ under a service that names an add-on.
String? _addonHint(ServiceType s) => s.addonServiceTypeName == null
    ? null
    : '+ ${s.addonServiceTypeName} je Einsatz';

class _PriceText extends StatelessWidget {
  const _PriceText(this.service);
  final ServiceType service;

  @override
  Widget build(BuildContext context) {
    final next = service.nextPriceCents;
    final from = service.nextValidFrom;
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      mainAxisSize: MainAxisSize.min,
      children: [
        Text(
          euro(service.priceCents, precise: true),
          style: const TextStyle(fontSize: 12.5, fontWeight: FontWeight.w700),
        ),
        if (next != null && from != null)
          Text(
            '${euro(next, precise: true)} ab ${dateDe(from)}',
            style: context.smallText,
          ),
      ],
    );
  }
}
