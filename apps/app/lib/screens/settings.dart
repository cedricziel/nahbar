import 'package:flutter/material.dart';
import 'package:go_router/go_router.dart';

import '../app_state.dart';
import '../models.dart';
import '../theme.dart';
import '../widgets.dart';
import 'assistant.dart' show showMcpKeys;
import 'billing_details.dart';
import 'catalog_dialogs.dart';
import 'dunning_fees.dart';
import 'mileage_rate.dart';
import 'personal_data.dart';
import 'users.dart';
import 'webhooks.dart';

class SettingsPage extends StatelessWidget {
  const SettingsPage({super.key});

  @override
  Widget build(BuildContext context) {
    final manageUsers =
        appState.connected && appState.can('zugaenge.verwalten');
    final adminTabs = [
      if (manageUsers)
        ('Benutzer & Zugänge', const SingleChildScrollView(child: UsersCard())),
      if (appState.canManageWebhooks)
        ('Webhooks', const SingleChildScrollView(child: WebhooksCard())),
    ];
    return DefaultTabController(
      length: 8 + adminTabs.length,
      child: Padding(
        padding: const EdgeInsets.all(24),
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
                if (appState.connected && appState.can('zugaenge.verwalten'))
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
                color: Colors.white,
                borderRadius: BorderRadius.circular(14),
                border: Border.all(color: NahbarColors.border),
              ),
              child: TabBar(
                isScrollable: true,
                tabAlignment: TabAlignment.start,
                labelColor: NahbarColors.teal,
                unselectedLabelColor: NahbarColors.muted,
                indicatorColor: NahbarColors.teal,
                dividerColor: NahbarColors.border,
                tabs: [
                  for (final (label, _) in adminTabs) Tab(text: label),
                  const Tab(text: 'Leistungen & Preise'),
                  const Tab(text: 'Kostenträger'),
                  const Tab(text: 'Mandant'),
                  const Tab(text: 'Rechnungsdaten'),
                  const Tab(text: 'Fahrtkosten'),
                  const Tab(text: 'Mahnwesen'),
                  const Tab(text: 'Datenschutz'),
                  const Tab(text: 'Rollen & Rechte'),
                ],
              ),
            ),
            const SizedBox(height: 16),
            SizedBox(
              height: 560,
              child: TabBarView(
                children: [
                  for (final (_, view) in adminTabs) view,
                  _ServicesTab(),
                  _PayersTab(),
                  _TenantTab(),
                  SingleChildScrollView(child: BillingDetailsCard()),
                  SingleChildScrollView(child: MileageRateCard()),
                  SingleChildScrollView(child: DunningFeesCard()),
                  SingleChildScrollView(child: RetentionCard()),
                  _RolesTab(),
                ],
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
                color: NahbarColors.paper,
                borderRadius: BorderRadius.circular(10),
              ),
              child: const Row(
                children: [
                  Cell(Text('LEISTUNG', style: AppText.label), flex: 3),
                  Cell(Text('KATEGORIE', style: AppText.label), flex: 2),
                  Cell(Text('EINHEIT', style: AppText.label)),
                  Cell(Text('PREIS', style: AppText.label)),
                  Cell(Text('AKTIV', style: AppText.label)),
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
                  decoration: const BoxDecoration(
                    border: Border(
                      bottom: BorderSide(color: NahbarColors.border),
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
                                color: NahbarColors.tealSoft,
                                borderRadius: BorderRadius.circular(8),
                              ),
                              child: const Icon(
                                Icons.volunteer_activism_outlined,
                                size: 16,
                                color: NahbarColors.teal,
                              ),
                            ),
                            const SizedBox(width: 9),
                            Text(
                              s.name,
                              style: const TextStyle(
                                fontSize: 12.5,
                                fontWeight: FontWeight.w600,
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
                      const Cell(
                        Text('Stunde', style: TextStyle(fontSize: 12)),
                      ),
                      Cell(_PriceText(s)),
                      Cell(
                        s.active
                            ? const StatusChip('Aktiv', NahbarColors.green)
                            : const StatusChip('Inaktiv', NahbarColors.muted),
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
                  decoration: const BoxDecoration(
                    border: Border(
                      bottom: BorderSide(color: NahbarColors.border),
                    ),
                  ),
                  child: Row(
                    children: [
                      Container(
                        width: 36,
                        height: 36,
                        decoration: BoxDecoration(
                          color: NahbarColors.blueSoft,
                          borderRadius: BorderRadius.circular(9),
                        ),
                        child: const Icon(
                          Icons.account_balance_outlined,
                          size: 18,
                          color: NahbarColors.blue,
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
                              style: AppText.small,
                            ),
                          ],
                        ),
                      ),
                      p.active
                          ? const StatusChip('Aktiv', NahbarColors.green)
                          : const StatusChip('Inaktiv', NahbarColors.muted),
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

class _TenantTab extends StatelessWidget {
  @override
  Widget build(BuildContext context) {
    return SingleChildScrollView(
      child: SectionCard(
        title: 'Mandantenstammdaten',
        table: true,
        tableMinWidth: 680,
        mobileChild: _MobileTenantForm(),
        subtitle: 'Erscheinen auf Rechnungen und Leistungsnachweisen',
        child: Column(
          children: [
            Row(
              children: [
                Expanded(
                  child: _Field(label: 'Name', value: appState.tenant),
                ),
                const SizedBox(width: 12),
                const Expanded(
                  child: _Field(label: 'Kürzel', value: 'lebensnah-dus'),
                ),
              ],
            ),
            const SizedBox(height: 12),
            Row(
              children: [
                const Expanded(
                  child: _Field(label: 'Straße', value: 'Aachener Straße 12'),
                ),
                const SizedBox(width: 12),
                const SizedBox(
                  width: 120,
                  child: _Field(label: 'PLZ', value: '40223'),
                ),
                const SizedBox(width: 12),
                const Expanded(
                  child: _Field(label: 'Ort', value: 'Düsseldorf'),
                ),
              ],
            ),
            const SizedBox(height: 12),
            Row(
              children: [
                const Expanded(
                  child: _Field(label: 'Steuernummer', value: '123/456/789'),
                ),
                const SizedBox(width: 12),
                const Expanded(
                  child: _Field(label: 'IK-Nummer', value: '123456789'),
                ),
              ],
            ),
            const SizedBox(height: 12),
            Row(
              children: [
                const Expanded(
                  child: _Field(label: 'Telefon', value: '0211 334 8800'),
                ),
                const SizedBox(width: 12),
                const Expanded(
                  child: _Field(
                    label: 'E-Mail',
                    value: 'kontakt@lebensnah-dus.de',
                  ),
                ),
              ],
            ),
            const SizedBox(height: 12),
            const _Field(
              label: 'Büroadresse für Fahrtkosten',
              value: 'Aachener Straße 12, 40223 Düsseldorf',
            ),
            const Divider(height: 30),
            Row(
              children: [
                Expanded(
                  child: Container(
                    padding: const EdgeInsets.all(14),
                    decoration: BoxDecoration(
                      color: NahbarColors.tealSoft,
                      borderRadius: BorderRadius.circular(12),
                    ),
                    child: const Column(
                      crossAxisAlignment: CrossAxisAlignment.start,
                      children: [
                        Text(
                          'Fahrtkosten',
                          style: TextStyle(
                            fontSize: 12,
                            fontWeight: FontWeight.w700,
                            color: NahbarColors.teal,
                          ),
                        ),
                        SizedBox(height: 4),
                        Text(
                          '0,30 € je Kilometer · erste und letzte Fahrt: kürzere Strecke zwischen Büro und Wohnort',
                          style: TextStyle(
                            fontSize: 11,
                            color: NahbarColors.muted,
                            height: 1.4,
                          ),
                        ),
                      ],
                    ),
                  ),
                ),
                const SizedBox(width: 12),
                Expanded(
                  child: Container(
                    padding: const EdgeInsets.all(14),
                    decoration: BoxDecoration(
                      color: NahbarColors.amberSoft,
                      borderRadius: BorderRadius.circular(12),
                    ),
                    child: const Column(
                      crossAxisAlignment: CrossAxisAlignment.start,
                      children: [
                        Text(
                          'Entlastungsbetrag',
                          style: TextStyle(
                            fontSize: 12,
                            fontWeight: FontWeight.w700,
                            color: NahbarColors.amber,
                          ),
                        ),
                        SizedBox(height: 4),
                        Text(
                          'Monatsbetrag nach § 45b SGB XI mit Übertrag bis 30.06. des Folgejahres · Verhinderungspflege als Jahresbetrag nach § 42a SGB XI · gesetzliche Beträge mit Gültigkeitsdatum, pro Kunde überschreibbar',
                          style: TextStyle(
                            fontSize: 11,
                            color: NahbarColors.muted,
                            height: 1.4,
                          ),
                        ),
                      ],
                    ),
                  ),
                ),
              ],
            ),
          ],
        ),
      ),
    );
  }
}

class _Field extends StatelessWidget {
  const _Field({required this.label, required this.value});
  final String label;
  final String value;

  @override
  Widget build(BuildContext context) {
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Text(label, style: AppText.label),
        const SizedBox(height: 5),
        Container(
          height: 38,
          alignment: Alignment.centerLeft,
          padding: const EdgeInsets.symmetric(horizontal: 12),
          decoration: BoxDecoration(
            color: Colors.white,
            borderRadius: BorderRadius.circular(9),
            border: Border.all(color: NahbarColors.border),
          ),
          child: Text(value, style: const TextStyle(fontSize: 12.5)),
        ),
      ],
    );
  }
}

class _RolesTab extends StatelessWidget {
  @override
  Widget build(BuildContext context) {
    const roles = [
      'Büro / Verwaltung',
      'Pflegedienstleitung',
      'Teamleitung',
      'Feldkraft',
      'Kunde / Angehörige',
    ];
    const rights = [
      ('Kundenstammdaten', [true, true, true, false, false]),
      ('Budgets & Freigaben', [true, true, false, false, false]),
      ('Dienstplanung', [true, true, true, false, false]),
      ('Auslastung', [true, true, true, false, false]),
      ('Urlaub genehmigen', [true, true, true, false, false]),
      ('Rechnungen', [true, true, false, false, false]),
      ('Fahrtkosten freigeben', [true, true, true, false, false]),
      ('Eigene Einsätze', [false, false, false, true, false]),
      ('Eigene Rechnungen', [false, false, false, false, true]),
    ];
    return SingleChildScrollView(
      child: SectionCard(
        title: 'Rollen und Rechte',
        table: true,
        tableMinWidth: 720,
        subtitle: 'Mandantenfähig · objektbezogene Prüfung in der API',
        child: Column(
          children: [
            Container(
              padding: const EdgeInsets.symmetric(horizontal: 10, vertical: 10),
              decoration: BoxDecoration(
                color: NahbarColors.paper,
                borderRadius: BorderRadius.circular(10),
              ),
              child: Row(
                children: [
                  const Expanded(
                    flex: 2,
                    child: Text('RECHT', style: AppText.label),
                  ),
                  for (final r in roles)
                    Expanded(
                      child: Text(
                        r,
                        textAlign: TextAlign.center,
                        style: const TextStyle(
                          fontSize: 9.5,
                          fontWeight: FontWeight.w700,
                          color: NahbarColors.muted,
                        ),
                      ),
                    ),
                ],
              ),
            ),
            for (final row in rights)
              Container(
                padding: const EdgeInsets.symmetric(
                  horizontal: 10,
                  vertical: 9,
                ),
                decoration: const BoxDecoration(
                  border: Border(
                    bottom: BorderSide(color: NahbarColors.border),
                  ),
                ),
                child: Row(
                  children: [
                    Expanded(
                      flex: 2,
                      child: Text(
                        row.$1,
                        style: const TextStyle(
                          fontSize: 12,
                          fontWeight: FontWeight.w500,
                        ),
                      ),
                    ),
                    for (final allowed in row.$2)
                      Expanded(
                        child: Icon(
                          allowed
                              ? Icons.check_circle
                              : Icons.remove_circle_outline,
                          size: 16,
                          color: allowed
                              ? NahbarColors.green
                              : NahbarColors.border,
                        ),
                      ),
                  ],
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
                    color: NahbarColors.tealSoft,
                    borderRadius: BorderRadius.circular(8),
                  ),
                  child: const Icon(
                    Icons.volunteer_activism_outlined,
                    size: 16,
                    color: NahbarColors.teal,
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
                        s.active
                            ? s.categoryLabel
                            : '${s.categoryLabel} · inaktiv',
                        style: AppText.small,
                      ),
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

class _MobileTenantForm extends StatelessWidget {
  const _MobileTenantForm();

  @override
  Widget build(BuildContext context) {
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: const [
        _Field(label: 'Name', value: 'Lebensnah Betreuung Düsseldorf'),
        SizedBox(height: 10),
        _Field(label: 'Kürzel', value: 'lebensnah-dus'),
        SizedBox(height: 10),
        _Field(label: 'Straße', value: 'Aachener Straße 12'),
        SizedBox(height: 10),
        Row(
          children: [
            SizedBox(
              width: 100,
              child: _Field(label: 'PLZ', value: '40223'),
            ),
            SizedBox(width: 10),
            Expanded(
              child: _Field(label: 'Ort', value: 'Düsseldorf'),
            ),
          ],
        ),
        SizedBox(height: 10),
        _Field(label: 'Steuernummer', value: '123/456/789'),
        SizedBox(height: 10),
        _Field(label: 'IK-Nummer', value: '123456789'),
        SizedBox(height: 10),
        _Field(label: 'Telefon', value: '0211 334 8800'),
        SizedBox(height: 10),
        _Field(label: 'E-Mail', value: 'kontakt@lebensnah-dus.de'),
        SizedBox(height: 10),
        _Field(
          label: 'Büroadresse für Fahrtkosten',
          value: 'Aachener Straße 12, 40223 Düsseldorf',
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
      icon: const Icon(Icons.more_horiz, size: 18, color: NahbarColors.muted),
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
            style: AppText.small,
          ),
      ],
    );
  }
}
