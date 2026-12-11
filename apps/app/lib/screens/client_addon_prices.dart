import 'package:flutter/material.dart';

import '../app_state.dart';
import '../client_addon_price_model.dart';
import '../models.dart';
import '../theme.dart';
import '../widgets.dart';
import '../form_dialog.dart';

/// The longest note the API keeps.
const maxAddonPriceNote = 500;

enum _PriceAction { change, remove }

/// The amounts agreed with a client for a flat add-on such as the
/// Anfahrtspauschale, in the Abrechnung area of the client page. Anyone who
/// reads invoices sees them; only who may agree prices gets the buttons.
class ClientAddonPricesCard extends StatefulWidget {
  const ClientAddonPricesCard({super.key, required this.client});
  final Client client;

  @override
  State<ClientAddonPricesCard> createState() => _ClientAddonPricesCardState();
}

class _ClientAddonPricesCardState extends State<ClientAddonPricesCard> {
  var _failed = false;

  bool get _mayAgree => appState.can('kundenpreise.festlegen');

  @override
  void initState() {
    super.initState();
    // The load notifies listeners before it awaits, so calling it here would
    // rebuild the page while it is still building.
    WidgetsBinding.instance.addPostFrameCallback((_) {
      if (mounted) _load();
    });
  }

  Future<void> _load() async {
    final ok = await runApiAction(
      context,
      () => appState.loadClientAddonPrices(widget.client.id),
    );
    if (mounted && !ok) setState(() => _failed = true);
  }

  Future<void> _edit([ClientAddonPrice? price]) => showDialog<bool>(
    context: context,
    builder: (_) => _AddonPriceDialog(widget.client, price: price),
  );

  Future<void> _remove(ClientAddonPrice price) async {
    final confirmed = await confirmAction(
      context,
      title: 'Vereinbarung löschen?',
      message:
          '${price.summary}. Rechnungen, die schon ausgestellt sind, bleiben '
          'unverändert; neue berechnen den Katalogpreis.',
      confirmLabel: 'Löschen',
    );
    if (!confirmed || !mounted) return;
    await runApiAction(
      context,
      () => appState.removeClientAddonPrice(widget.client, price),
    );
  }

  @override
  Widget build(BuildContext context) {
    return ListenableBuilder(
      listenable: appState,
      builder: (context, _) {
        final prices = appState.clientAddonPricesOf(widget.client.id);
        return SectionCard(
          title: 'Abrechnung',
          subtitle: 'Abweichende Vereinbarungen für Zusatzleistungen',
          action: _mayAgree
              ? TextButton.icon(
                  onPressed: _edit,
                  icon: const Icon(Icons.add, size: AppIconSize.sm),
                  label: const Text('Vereinbarung'),
                )
              : null,
          child: prices.isEmpty
              ? Text(
                  _failed ? 'Die Vereinbarungen konnten nicht geladen werden.' : 'Keine abweichende Vereinbarung. Es gilt der Preis aus dem Katalog.',
                  style: AppText.small,
                )
              : Column(
                  children: [
                    for (final price in prices)
                      _PriceRow(
                        price,
                        onChange: _mayAgree ? () => _edit(price) : null,
                        onRemove: _mayAgree ? () => _remove(price) : null,
                      ),
                  ],
                ),
        );
      },
    );
  }
}

class _PriceRow extends StatelessWidget {
  const _PriceRow(this.price, {this.onChange, this.onRemove});
  final ClientAddonPrice price;
  final VoidCallback? onChange;
  final VoidCallback? onRemove;

  @override
  Widget build(BuildContext context) => Padding(
    padding: const EdgeInsets.symmetric(vertical: 4),
    child: Row(
      children: [
        const Icon(
          Icons.handshake_outlined,
          size: AppIconSize.sm,
          color: NahbarColors.muted,
        ),
        const SizedBox(width: 8),
        Expanded(child: Text(price.summary, style: AppText.body)),
        if (onChange != null && onRemove != null)
          PopupMenuButton<_PriceAction>(
            tooltip: 'Vereinbarung bearbeiten',
            onSelected: (action) => switch (action) {
              _PriceAction.change => onChange!(),
              _PriceAction.remove => onRemove!(),
            },
            itemBuilder: (_) => const [
              PopupMenuItem(value: _PriceAction.change, child: Text('Ändern')),
              PopupMenuItem(value: _PriceAction.remove, child: Text('Löschen')),
            ],
          ),
      ],
    ),
  );
}

class _AddonPriceDialog extends StatefulWidget {
  const _AddonPriceDialog(this.client, {this.price});
  final Client client;

  /// The agreement to change, or null to agree a new one.
  final ClientAddonPrice? price;

  @override
  State<_AddonPriceDialog> createState() => _AddonPriceDialogState();
}

class _AddonPriceDialogState extends State<_AddonPriceDialog>
    with SaveFlow<_AddonPriceDialog> {
  late final _amount = TextEditingController(
    text: widget.price == null
        ? ''
        : decimalText(widget.price!.amountCents / 100),
  );
  late final _note = TextEditingController(text: widget.price?.note ?? '');
  late String? _service = widget.price?.serviceTypeId ?? _only(_options);
  late DateTime _from =
      widget.price?.validFrom ?? DateUtils.dateOnly(DateTime.now());
  late DateTime? _to = widget.price?.validTo;

  /// The active flat services; only those can be an add-on.
  Map<String, String> get _options => {
    for (final s in appState.serviceTypes)
      if (s.perVisit && (s.active || s.id == widget.price?.serviceTypeId))
        s.id: s.name,
  };

  static String? _only(Map<String, String> options) =>
      options.length == 1 ? options.keys.single : null;

  @override
  void dispose() {
    _amount.dispose();
    _note.dispose();
    super.dispose();
  }

  Widget _serviceField(Map<String, String> options) {
    const label = 'Zusatzleistung';
    final error = fieldError('serviceTypeId');
    void choose(String? v) => setState(() => _service = v);
    // Up to five choices stay a dropdown; more need the search.
    if (options.length <= 5) {
      return dropdownField<String>(
        label: label,
        value: _service,
        options: options,
        errorText: error,
        onChanged: (v) {
          if (!saving) choose(v);
        },
      );
    }
    return SearchSelect<String>(
      label: label,
      value: _service,
      options: options,
      errorText: error,
      onChanged: saving ? null : choose,
    );
  }

  Future<void> _save() {
    final cents = parseCents(_amount.text);
    final to = _to;
    return submit(
      {
        if (_service == null) 'serviceTypeId': 'Wähle eine Zusatzleistung.',
        if (cents == null) 'amountCents': 'Gib einen Betrag in Euro an.',
        if (to != null && to.isBefore(_from))
          'validTo': 'Das Ende darf nicht vor dem Beginn liegen.',
        if (_note.text.length > maxAddonPriceNote)
          'note': 'Höchstens $maxAddonPriceNote Zeichen.',
      },
      () {
        final existing = widget.price;
        return existing == null
            ? appState.addClientAddonPrice(
                widget.client,
                serviceTypeId: _service!,
                amountCents: cents!,
                validFrom: _from,
                validTo: to,
                note: _note.text.trim(),
              )
            : appState.updateClientAddonPrice(
                widget.client,
                existing,
                serviceTypeId: _service!,
                amountCents: cents!,
                validFrom: _from,
                validTo: to,
                note: _note.text.trim(),
              );
      },
    );
  }

  @override
  Widget build(BuildContext context) {
    final existing = widget.price;
    final options = _options;
    return FormDialog(
      title: existing == null ? 'Vereinbarung anlegen' : 'Vereinbarung ändern',
      saveLabel: existing == null ? 'Anlegen' : 'Speichern',
      saving: saving,
      onSave: _save,
      error: error,
      history: existing == null
          ? null
          : (entity: 'client_addon_price', id: existing.id),
      children: [
        Text(widget.client.name, style: AppText.small),
        if (options.isEmpty)
          const Text(
            'Lege zuerst im Katalog eine Leistung mit der Abrechnungsart „pauschal je Einsatz“ an.',
            style: AppText.small,
          )
        else
          _serviceField(options),
        textField(
          _amount,
          'Betrag je Einsatz in €',
          keyboard: const TextInputType.numberWithOptions(decimal: true),
          errorText: fieldError('amountCents'),
          enabled: !saving,
        ),
        DateField(
          label: 'Gültig ab',
          value: _from,
          valuePrefix: 'Gültig ab ',
          errorText: fieldError('validFrom'),
          onChanged: saving
              ? null
              : (picked) {
                  if (picked != null) setState(() => _from = picked);
                },
        ),
        DateField(
          label: 'Gültig bis',
          value: _to,
          valuePrefix: 'Gültig bis ',
          emptyText: 'Unbefristet',
          clearable: true,
          firstDate: _from,
          errorText: fieldError('validTo'),
          onChanged: saving ? null : (picked) => setState(() => _to = picked),
        ),
        textField(
          _note,
          'Notiz (optional)',
          errorText: fieldError('note'),
          enabled: !saving,
        ),
        const Text(
          'Nenne nur den Grund, z. B. „gleicher Haushalt“. Die Notiz sehen nur '
          'Mitarbeitende, nie der Kunde.',
          style: AppText.small,
        ),
      ],
    );
  }
}
