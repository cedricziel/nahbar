import 'package:flutter/material.dart';
import 'package:go_router/go_router.dart';

import '../app_state.dart';
import '../models.dart';
import '../theme.dart';
import '../widgets.dart';

class ClientsPage extends StatefulWidget {
  const ClientsPage({super.key});

  @override
  State<ClientsPage> createState() => _ClientsPageState();
}

class _ClientsPageState extends State<ClientsPage> {
  String _query = '';
  String _status = 'all';
  String _care = 'all';

  @override
  Widget build(BuildContext context) {
    final clients = appState.clients.where((c) {
      final matchesQuery =
          _query.isEmpty ||
          c.name.toLowerCase().contains(_query.toLowerCase()) ||
          c.city.toLowerCase().contains(_query.toLowerCase());
      final matchesStatus = _status == 'all' || c.status == _status;
      final matchesCare = _care == 'all' || '${c.careLevel}' == _care;
      return matchesQuery && matchesStatus && matchesCare;
    }).toList();

    return SingleChildScrollView(
      padding: const EdgeInsets.all(24),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          PageHeader(
            title: 'Kunden',
            subtitle:
                '${clients.length} von ${appState.clients.length} Kunden · Stammdaten und Budgets',
            actions: [
              OutlinedButton.icon(
                onPressed: () {},
                icon: const Icon(Icons.file_download_outlined, size: 16),
                label: const Text('Export'),
              ),
              FilledButton.icon(
                onPressed: appState.canManageOffice
                    ? () => _showNewClient(context)
                    : null,
                icon: const Icon(Icons.add, size: 18),
                label: const Text('Neuer Kunde'),
              ),
            ],
          ),
          const SizedBox(height: 18),
          Wrap(
            spacing: 12,
            runSpacing: 12,
            children: [
              _MiniStat(
                label: 'Aktiv',
                value:
                    '${appState.clients.where((c) => c.status == 'active').length}',
                color: NahbarColors.teal,
              ),
              _MiniStat(
                label: 'Pausiert',
                value:
                    '${appState.clients.where((c) => c.status == 'paused').length}',
                color: NahbarColors.amber,
              ),
              _MiniStat(
                label: 'Budget-Warnungen',
                value: '${appState.budgetWarnings.length}',
                color: NahbarColors.rose,
              ),
              _MiniStat(
                label: 'Ø Pflegegrad',
                value:
                    (appState.clients.fold<int>(0, (s, c) => s + c.careLevel) /
                            (appState.clients.isEmpty
                                ? 1
                                : appState.clients.length))
                        .toStringAsFixed(1),
                color: NahbarColors.violet,
              ),
            ],
          ),
          const SizedBox(height: 16),
          SectionCard(
            title: 'Kundenliste',
            table: true,
            tableMinWidth: 980,
            mobileChild: _MobileClientList(clients: clients),
            subtitle: 'Nach Name, Ort oder Pflegegrad filtern',
            action: Row(
              children: [
                SizedBox(
                  width: 240,
                  height: 38,
                  child: TextField(
                    onChanged: (v) => setState(() => _query = v),
                    decoration: const InputDecoration(
                      hintText: 'Suchen …',
                      prefixIcon: Icon(Icons.search, size: 17),
                      contentPadding: EdgeInsets.zero,
                    ),
                  ),
                ),
                const SizedBox(width: 8),
                PopupMenuButton<String>(
                  onSelected: (v) => setState(() => _status = v),
                  itemBuilder: (_) => const [
                    PopupMenuItem(value: 'all', child: Text('Alle Status')),
                    PopupMenuItem(value: 'active', child: Text('Aktiv')),
                    PopupMenuItem(value: 'paused', child: Text('Pausiert')),
                    PopupMenuItem(value: 'ended', child: Text('Beendet')),
                  ],
                  child: _FilterChip(
                    label: _status == 'all' ? 'Status' : _status,
                    active: _status != 'all',
                  ),
                ),
                const SizedBox(width: 8),
                PopupMenuButton<String>(
                  onSelected: (v) => setState(() => _care = v),
                  itemBuilder: (_) => [
                    const PopupMenuItem(
                      value: 'all',
                      child: Text('Alle Pflegegrade'),
                    ),
                    for (var i = 1; i <= 5; i++)
                      PopupMenuItem(value: '$i', child: Text('Pflegegrad $i')),
                  ],
                  child: _FilterChip(
                    label: _care == 'all' ? 'Pflegegrad' : 'PG $_care',
                    active: _care != 'all',
                  ),
                ),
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
                      Cell(Text('KUNDE', style: AppText.label), flex: 3),
                      Cell(Text('PFLEGEGRAD', style: AppText.label)),
                      Cell(Text('KOSTENTRÄGER', style: AppText.label), flex: 2),
                      Cell(Text('BUDGET', style: AppText.label), flex: 2),
                      Cell(Text('STATUS', style: AppText.label)),
                      SizedBox(width: 32),
                    ],
                  ),
                ),
                for (final c in clients) _ClientRow(client: c),
                if (clients.isEmpty)
                  const Padding(
                    padding: EdgeInsets.all(40),
                    child: Text('Keine Kunden gefunden.', style: AppText.small),
                  ),
              ],
            ),
          ),
        ],
      ),
    );
  }

  Future<void> _showNewClient(BuildContext context) async {
    final live = appState.connected;
    final first = TextEditingController();
    final last = TextEditingController();
    final city = TextEditingController(text: 'Düsseldorf');
    var level = 2;
    var payer = appState.payers.firstOrNull;
    DateTime? birthDate;
    var signed = false;
    var saving = false;
    var street = '';
    var zip = '';
    var phone = '';
    String? error;
    final budget = TextEditingController(text: '131');

    final route = DialogRoute<void>(
      context: context,
      builder: (dialogContext) => StatefulBuilder(
        builder: (context, setDialogState) => AlertDialog(
          title: const Text('Neuen Kunden anlegen'),
          scrollable: true,
          content: ConstrainedBox(
            constraints: const BoxConstraints(maxWidth: 460),
            child: Column(
              mainAxisSize: MainAxisSize.min,
              children: [
                TextField(
                  controller: first,
                  decoration: const InputDecoration(labelText: 'Vorname'),
                ),
                const SizedBox(height: 10),
                TextField(
                  controller: last,
                  decoration: const InputDecoration(labelText: 'Nachname'),
                ),
                const SizedBox(height: 12),
                if (live) ...[
                  OutlinedButton.icon(
                    onPressed: saving
                        ? null
                        : () async {
                            final selected = await showDatePicker(
                              context: context,
                              initialDate: birthDate ?? DateTime(1950, 1, 1),
                              firstDate: DateTime(1900),
                              lastDate: DateTime.now(),
                            );
                            if (context.mounted && selected != null) {
                              setDialogState(() => birthDate = selected);
                            }
                          },
                    icon: const Icon(Icons.calendar_today_outlined, size: 16),
                    label: Text(
                      birthDate == null
                          ? 'Geburtsdatum auswählen'
                          : dateDe(birthDate!),
                    ),
                  ),
                  const SizedBox(height: 12),
                  TextFormField(
                    onChanged: (value) => street = value,
                    decoration: const InputDecoration(
                      labelText: 'Straße und Hausnummer',
                    ),
                  ),
                  const SizedBox(height: 12),
                  TextFormField(
                    onChanged: (value) => zip = value,
                    decoration: const InputDecoration(
                      labelText: 'Postleitzahl',
                    ),
                  ),
                  const SizedBox(height: 12),
                  TextFormField(
                    onChanged: (value) => phone = value,
                    decoration: const InputDecoration(labelText: 'Telefon'),
                  ),
                  const SizedBox(height: 12),
                ],
                TextField(
                  controller: city,
                  decoration: const InputDecoration(labelText: 'Ort'),
                ),
                const SizedBox(height: 12),
                DropdownButtonFormField<int>(
                  initialValue: level,
                  decoration: const InputDecoration(labelText: 'Pflegegrad'),
                  items: [
                    for (var i = 1; i <= 5; i++)
                      DropdownMenuItem(value: i, child: Text('Pflegegrad $i')),
                  ],
                  onChanged: (v) => setDialogState(() => level = v ?? level),
                ),
                const SizedBox(height: 10),
                DropdownButtonFormField<Payer>(
                  initialValue: payer,
                  isExpanded: true,
                  decoration: const InputDecoration(labelText: 'Kostenträger'),
                  items: [
                    for (final p in appState.payers)
                      DropdownMenuItem(
                        value: p,
                        child: Text(p.name, overflow: TextOverflow.ellipsis),
                      ),
                  ],
                  onChanged: (v) => setDialogState(() => payer = v),
                ),
                const SizedBox(height: 12),
                TextField(
                  controller: budget,
                  decoration: const InputDecoration(
                    labelText: 'Monatsbudget in €',
                  ),
                ),
                if (live)
                  CheckboxListTile(
                    contentPadding: EdgeInsets.zero,
                    title: const Text(
                      'Abtretungserklärung liegt unterschrieben vor',
                    ),
                    subtitle: const Text(
                      'Ohne Abtretung wird privat abgerechnet.',
                    ),
                    value: signed,
                    onChanged: saving
                        ? null
                        : (value) =>
                              setDialogState(() => signed = value ?? false),
                  ),
                if (error case final message?)
                  Text(
                    message,
                    style: const TextStyle(color: NahbarColors.rose),
                  ),
              ],
            ),
          ),
          actions: [
            TextButton(
              onPressed: saving ? null : () => Navigator.pop(dialogContext),
              child: const Text('Abbrechen'),
            ),
            FilledButton(
              onPressed: saving
                  ? null
                  : () async {
                      final amount = double.tryParse(
                        budget.text.replaceAll(',', '.'),
                      );
                      if (first.text.trim().isEmpty ||
                          last.text.trim().isEmpty ||
                          (live && birthDate == null) ||
                          amount == null ||
                          !amount.isFinite ||
                          amount <= 0) {
                        setDialogState(
                          () => error = live
                              ? 'Gib Vorname, Nachname, Geburtsdatum und ein gültiges Budget an.'
                              : 'Gib Vorname, Nachname und ein gültiges Budget an.',
                        );
                        return;
                      }
                      final client = Client(
                        id: 'c${appState.clients.length + 1}',
                        firstName: first.text.trim(),
                        lastName: last.text.trim(),
                        birthDate: birthDate ?? DateTime(1945, 1, 1),
                        careLevel: level,
                        street: live ? street.trim() : 'Neue Straße 1',
                        zip: live ? zip.trim() : '40210',
                        city: city.text.trim(),
                        phone: live ? phone.trim() : '0211 000 000',
                        payer: payer?.name ?? '',
                        payerId: payer?.id,
                        assignmentSigned: signed,
                        billingMode:
                            (live ? signed : payer?.type != 'self_payer')
                            ? 'Abtretung'
                            : 'Privatrechnung',
                        budgetCents: (amount * 100).round(),
                        usedCents: 0,
                        status: 'active',
                      );
                      setDialogState(() => saving = true);
                      final saved = await runApiAction(
                        context,
                        () => appState.addClient(client),
                      );
                      if (!dialogContext.mounted) return;
                      if (saved) {
                        Navigator.pop(dialogContext);
                      } else {
                        setDialogState(() => saving = false);
                      }
                    },
              child: Text(saving ? 'Wird angelegt …' : 'Anlegen'),
            ),
          ],
        ),
      ),
    );
    await Navigator.of(context, rootNavigator: true).push(route);
    await route.completed;
    first.dispose();
    last.dispose();
    city.dispose();
    budget.dispose();
  }
}

class _FilterChip extends StatelessWidget {
  const _FilterChip({required this.label, required this.active});
  final String label;
  final bool active;

  @override
  Widget build(BuildContext context) {
    return Container(
      height: 38,
      padding: const EdgeInsets.symmetric(horizontal: 12),
      decoration: BoxDecoration(
        color: active ? NahbarColors.tealSoft : Colors.white,
        borderRadius: BorderRadius.circular(10),
        border: Border.all(
          color: active ? NahbarColors.teal : NahbarColors.border,
        ),
      ),
      child: Row(
        children: [
          Text(
            label,
            style: TextStyle(
              fontSize: 12,
              fontWeight: FontWeight.w600,
              color: active ? NahbarColors.teal : NahbarColors.ink,
            ),
          ),
          const SizedBox(width: 4),
          Icon(
            Icons.keyboard_arrow_down,
            size: 15,
            color: active ? NahbarColors.teal : NahbarColors.muted,
          ),
        ],
      ),
    );
  }
}

class _MiniStat extends StatelessWidget {
  const _MiniStat({
    required this.label,
    required this.value,
    required this.color,
  });
  final String label;
  final String value;
  final Color color;

  @override
  Widget build(BuildContext context) {
    return Container(
      width: 180,
      padding: const EdgeInsets.symmetric(horizontal: 16, vertical: 12),
      decoration: BoxDecoration(
        color: Colors.white,
        borderRadius: BorderRadius.circular(14),
        border: Border.all(color: NahbarColors.border),
      ),
      child: Row(
        children: [
          Container(
            width: 8,
            height: 8,
            decoration: BoxDecoration(color: color, shape: BoxShape.circle),
          ),
          const SizedBox(width: 9),
          Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Text(
                value,
                style: const TextStyle(
                  fontSize: 17,
                  fontWeight: FontWeight.w700,
                ),
              ),
              Text(
                label,
                style: const TextStyle(fontSize: 11, color: NahbarColors.muted),
              ),
            ],
          ),
        ],
      ),
    );
  }
}

class _ClientRow extends StatelessWidget {
  const _ClientRow({required this.client});
  final Client client;

  @override
  Widget build(BuildContext context) {
    final warning = client.budgetPercent >= 100
        ? NahbarColors.rose
        : client.budgetPercent >= 80
        ? NahbarColors.amber
        : NahbarColors.teal;
    return InkWell(
      onTap: () => context.push('/clients/${client.id}'),
      child: Container(
        padding: const EdgeInsets.symmetric(horizontal: 12, vertical: 11),
        decoration: const BoxDecoration(
          border: Border(bottom: BorderSide(color: NahbarColors.border)),
        ),
        child: Row(
          children: [
            Expanded(
              flex: 3,
              child: Row(
                children: [
                  Avatar(initials: initials(client.firstName, client.lastName)),
                  const SizedBox(width: 10),
                  Expanded(
                    child: Column(
                      crossAxisAlignment: CrossAxisAlignment.start,
                      children: [
                        Text(
                          client.name,
                          style: const TextStyle(
                            fontSize: 13,
                            fontWeight: FontWeight.w600,
                          ),
                        ),
                        Text(
                          '${client.city} · geb. ${dateDe(client.birthDate)} · ${client.age} Jahre',
                          style: AppText.small,
                        ),
                      ],
                    ),
                  ),
                ],
              ),
            ),
            Cell(CareLevelChip(client.careLevel)),
            Expanded(
              flex: 2,
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Text(
                    client.payer,
                    maxLines: 1,
                    overflow: TextOverflow.ellipsis,
                    style: const TextStyle(
                      fontSize: 12,
                      fontWeight: FontWeight.w600,
                    ),
                  ),
                  Text(
                    client.billingMode,
                    style: const TextStyle(
                      fontSize: 11,
                      color: NahbarColors.muted,
                    ),
                  ),
                ],
              ),
            ),
            Expanded(
              flex: 2,
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Row(
                    children: [
                      Text(
                        euro(client.usedCents),
                        style: const TextStyle(
                          fontSize: 12,
                          fontWeight: FontWeight.w600,
                        ),
                      ),
                      Text(
                        ' / ${euro(client.budgetCents)}',
                        style: const TextStyle(
                          fontSize: 11,
                          color: NahbarColors.muted,
                        ),
                      ),
                    ],
                  ),
                  const SizedBox(height: 5),
                  SizedBox(
                    width: 120,
                    child: SoftProgress(
                      value: client.budgetPercent,
                      color: warning,
                      height: 5,
                    ),
                  ),
                ],
              ),
            ),
            Cell(
              StatusChip(
                client.status == 'active'
                    ? 'Aktiv'
                    : client.status == 'paused'
                    ? 'Pausiert'
                    : 'Beendet',
                client.status == 'active'
                    ? NahbarColors.green
                    : client.status == 'paused'
                    ? NahbarColors.amber
                    : NahbarColors.muted,
              ),
            ),
            const SizedBox(
              width: 32,
              child: Icon(
                Icons.chevron_right,
                size: 18,
                color: NahbarColors.muted,
              ),
            ),
          ],
        ),
      ),
    );
  }
}

class ClientDetailPage extends StatelessWidget {
  const ClientDetailPage({super.key, required this.clientId});
  final String clientId;

  @override
  Widget build(BuildContext context) {
    final client = appState.clients.firstWhere((c) => c.id == clientId);
    return Scaffold(
      backgroundColor: NahbarColors.sand,
      body: Column(
        children: [
          Container(
            padding: const EdgeInsets.symmetric(horizontal: 12),
            color: Colors.white,
            child: LayoutBuilder(
              builder: (context, constraints) {
                final wide = constraints.maxWidth >= 760;
                final statusLabel = client.status == 'active'
                    ? 'Aktiv'
                    : client.status == 'paused'
                    ? 'Pausiert'
                    : 'Beendet';
                return SizedBox(
                  height: 70,
                  child: Row(
                    children: [
                      IconButton(
                        onPressed: () => context.canPop()
                            ? context.pop()
                            : context.go('/clients'),
                        icon: const Icon(Icons.arrow_back),
                      ),
                      Avatar(
                        initials: initials(client.firstName, client.lastName),
                      ),
                      const SizedBox(width: 10),
                      Expanded(
                        child: Column(
                          crossAxisAlignment: CrossAxisAlignment.start,
                          mainAxisAlignment: MainAxisAlignment.center,
                          children: [
                            Text(
                              client.name,
                              maxLines: 1,
                              overflow: TextOverflow.ellipsis,
                              style: const TextStyle(
                                fontSize: 17,
                                fontWeight: FontWeight.w700,
                              ),
                            ),
                            Text(
                              '${client.address} · ${client.phone}',
                              maxLines: 1,
                              overflow: TextOverflow.ellipsis,
                              style: AppText.small,
                            ),
                          ],
                        ),
                      ),
                      if (wide) ...[
                        CareLevelChip(client.careLevel),
                        const SizedBox(width: 8),
                        StatusChip(
                          statusLabel,
                          client.status == 'active'
                              ? NahbarColors.green
                              : NahbarColors.amber,
                        ),
                        const SizedBox(width: 12),
                        OutlinedButton.icon(
                          onPressed: () {},
                          icon: const Icon(Icons.edit_outlined, size: 16),
                          label: const Text('Bearbeiten'),
                        ),
                        const SizedBox(width: 8),
                        FilledButton.icon(
                          onPressed: () {},
                          icon: const Icon(Icons.add, size: 18),
                          label: const Text('Einsatz planen'),
                        ),
                      ] else
                        PopupMenuButton<String>(
                          icon: const Icon(Icons.more_vert),
                          itemBuilder: (_) => const [
                            PopupMenuItem(
                              value: 'edit',
                              child: Text('Bearbeiten'),
                            ),
                            PopupMenuItem(
                              value: 'plan',
                              child: Text('Einsatz planen'),
                            ),
                          ],
                        ),
                    ],
                  ),
                );
              },
            ),
          ),
          Expanded(
            child: SingleChildScrollView(
              padding: const EdgeInsets.all(24),
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.stretch,
                children: [
                  LayoutBuilder(
                    builder: (context, constraints) {
                      final wide = constraints.maxWidth > 1000;
                      final info = SectionCard(
                        title: 'Stammdaten',
                        child: Column(
                          children: [
                            InfoRow(
                              label: 'Geburtsdatum',
                              value: dateDe(client.birthDate),
                              icon: Icons.cake_outlined,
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
                            for (final contact in client.contacts)
                              InfoRow(
                                label: '${contact.name} · ${contact.relation}',
                                value: [
                                  contact.phone,
                                  contact.email,
                                ].where((text) => text.isNotEmpty).join(' · '),
                                icon: Icons.contact_phone_outlined,
                              ),
                            const Divider(height: 24),
                            Text(
                              client.notes.isEmpty
                                  ? 'Keine besonderen Hinweise hinterlegt.'
                                  : client.notes,
                              style: AppText.body,
                            ),
                          ],
                        ),
                      );
                      final budget = SectionCard(
                        title: 'Budget & Leistungen',
                        subtitle: 'Monatlicher Entlastungsbetrag',
                        action: StatusChip(
                          '${client.budgetPercent.toStringAsFixed(0)} %',
                          client.budgetPercent >= 80
                              ? NahbarColors.amber
                              : NahbarColors.teal,
                        ),
                        child: Column(
                          crossAxisAlignment: CrossAxisAlignment.start,
                          children: [
                            Row(
                              crossAxisAlignment: CrossAxisAlignment.end,
                              children: [
                                Text(
                                  euro(client.usedCents),
                                  style: const TextStyle(
                                    fontSize: 30,
                                    fontWeight: FontWeight.w700,
                                    letterSpacing: -0.8,
                                  ),
                                ),
                                Padding(
                                  padding: const EdgeInsets.only(
                                    bottom: 5,
                                    left: 6,
                                  ),
                                  child: Text(
                                    'von ${euro(client.budgetCents)}',
                                    style: AppText.small,
                                  ),
                                ),
                                const Spacer(),
                                Text(
                                  '${euro(client.remainingCents)} übrig',
                                  style: const TextStyle(
                                    fontSize: 12,
                                    fontWeight: FontWeight.w600,
                                    color: NahbarColors.teal,
                                  ),
                                ),
                              ],
                            ),
                            const SizedBox(height: 10),
                            SoftProgress(
                              value: client.budgetPercent,
                              height: 10,
                              color: client.budgetPercent >= 80
                                  ? NahbarColors.amber
                                  : NahbarColors.teal,
                            ),
                            const SizedBox(height: 22),
                            const Text(
                              'Geplante Leistungen',
                              style: AppText.label,
                            ),
                            const SizedBox(height: 8),
                            if (appState.connected)
                              Text(
                                '${hours(client.plannedHours)} geplant · ${hours(client.actualHours)} erbracht',
                              )
                            else ...[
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
                              const Divider(height: 24),
                              InfoRow(
                                label: 'Verhinderungspflege',
                                value: '1.612,00 € Jahresbudget · 420,00 € verbraucht',
                                icon: Icons.shield_outlined,
                              ),
                            ],
                          ],
                        ),
                      );
                      if (!wide)
                        return Column(
                          children: [info, const SizedBox(height: 16), budget],
                        );
                      return Row(
                        crossAxisAlignment: CrossAxisAlignment.start,
                        children: [
                          Expanded(child: info),
                          const SizedBox(width: 16),
                          Expanded(child: budget),
                        ],
                      );
                    },
                  ),
                  const SizedBox(height: 16),
                  SectionCard(
                    title: 'Letzte Einsätze',
                    subtitle: 'Aus dem aktuellen Monat',
                    action: TextButton(
                      onPressed: () {},
                      child: const Text('Alle anzeigen'),
                    ),
                    child: Column(
                      children: [
                        for (final v
                            in appState.visits
                                .where(
                                  (v) => v.clientId == null
                                      ? v.clientName == client.name
                                      : v.clientId == client.id,
                                )
                                .take(4))
                          _VisitHistory(v),
                        if (appState.visits
                            .where(
                              (v) => v.clientId == null
                                  ? v.clientName == client.name
                                  : v.clientId == client.id,
                            )
                            .isEmpty)
                          const Padding(
                            padding: EdgeInsets.all(18),
                            child: Text(
                              'Noch keine Einsätze erfasst.',
                              style: AppText.small,
                            ),
                          ),
                      ],
                    ),
                  ),
                ],
              ),
            ),
          ),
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
              color: NahbarColors.tealSoft,
              borderRadius: BorderRadius.circular(9),
            ),
            child: const Icon(
              Icons.volunteer_activism_outlined,
              size: 17,
              color: NahbarColors.teal,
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
                Text(detail, style: AppText.small),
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
      padding: const EdgeInsets.symmetric(vertical: 8),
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
          Text(
            '${visit.start.hour.toString().padLeft(2, '0')}:${visit.start.minute.toString().padLeft(2, '0')}–${visit.end.hour.toString().padLeft(2, '0')}:${visit.end.minute.toString().padLeft(2, '0')}',
            style: AppText.small,
          ),
          const SizedBox(width: 14),
          StatusChip(
            visit.status == 'completed'
                ? 'Abgeschlossen'
                : visit.status == 'in_progress'
                ? 'Läuft'
                : 'Geplant',
            visit.status == 'completed'
                ? NahbarColors.green
                : visit.status == 'in_progress'
                ? NahbarColors.amber
                : NahbarColors.blue,
          ),
        ],
      ),
    );
  }
}

class _MobileClientList extends StatelessWidget {
  const _MobileClientList({required this.clients});
  final List<Client> clients;

  @override
  Widget build(BuildContext context) {
    return Column(
      children: [
        for (final c in clients)
          MobileCard(
            onTap: () => context.push('/clients/${c.id}'),
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [
                Row(
                  children: [
                    Avatar(initials: initials(c.firstName, c.lastName)),
                    const SizedBox(width: 10),
                    Expanded(
                      child: Column(
                        crossAxisAlignment: CrossAxisAlignment.start,
                        children: [
                          Text(
                            c.name,
                            style: const TextStyle(
                              fontSize: 14,
                              fontWeight: FontWeight.w700,
                            ),
                          ),
                          Text(
                            '${c.city} · ${c.age} Jahre',
                            style: AppText.small,
                          ),
                        ],
                      ),
                    ),
                    CareLevelChip(c.careLevel),
                  ],
                ),
                const SizedBox(height: 10),
                Row(
                  children: [
                    Expanded(
                      child: Text(
                        c.payer,
                        maxLines: 1,
                        overflow: TextOverflow.ellipsis,
                        style: const TextStyle(
                          fontSize: 11.5,
                          color: NahbarColors.muted,
                        ),
                      ),
                    ),
                    StatusChip(
                      c.status == 'active'
                          ? 'Aktiv'
                          : c.status == 'paused'
                          ? 'Pausiert'
                          : 'Beendet',
                      c.status == 'active'
                          ? NahbarColors.green
                          : NahbarColors.amber,
                    ),
                  ],
                ),
                const SizedBox(height: 8),
                Row(
                  children: [
                    Text(
                      '${euro(c.usedCents)} / ${euro(c.budgetCents)}',
                      style: const TextStyle(
                        fontSize: 11.5,
                        fontWeight: FontWeight.w600,
                      ),
                    ),
                    const Spacer(),
                    Text(
                      '${c.budgetPercent.toStringAsFixed(0)} %',
                      style: TextStyle(
                        fontSize: 11.5,
                        fontWeight: FontWeight.w700,
                        color: c.budgetPercent >= 80
                            ? NahbarColors.amber
                            : NahbarColors.teal,
                      ),
                    ),
                  ],
                ),
                const SizedBox(height: 5),
                SoftProgress(
                  value: c.budgetPercent,
                  color: c.budgetPercent >= 80
                      ? NahbarColors.amber
                      : NahbarColors.teal,
                  height: 5,
                ),
              ],
            ),
          ),
      ],
    );
  }
}
