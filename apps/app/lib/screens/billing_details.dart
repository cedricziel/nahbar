import 'package:material_ui/material_ui.dart';

import '../api_client.dart';
import '../app_state.dart';
import '../buttons.dart';
import '../models.dart';
import '../theme.dart';
import '../widgets.dart';

const _wideBreakpoint = 560.0;
const _maxFooterLength = 500;

/// Groups an IBAN in blocks of four for reading.
String _spacedIban(String iban) => [
  for (var i = 0; i < iban.length; i += 4)
    iban.substring(i, i + 4 > iban.length ? iban.length : i + 4),
].join(' ');

/// Bank account, tax numbers and footer text printed on invoices and dunning
/// letters. Office staff edit them; invoices can only be issued once account
/// holder and IBAN are set.
class BillingDetailsCard extends StatefulWidget {
  const BillingDetailsCard({super.key, this.state});

  /// Defaults to the global app state.
  final AppState? state;

  @override
  State<BillingDetailsCard> createState() => _BillingDetailsCardState();
}

class _BillingDetailsCardState extends State<BillingDetailsCard> {
  late final AppState _app = widget.state ?? appState;
  final _holder = TextEditingController();
  final _iban = TextEditingController();
  final _bic = TextEditingController();
  final _bank = TextEditingController();
  final _taxId = TextEditingController();
  final _ik = TextEditingController();
  final _term = TextEditingController();
  final _payerTerm = TextEditingController();
  final _footer = TextEditingController();
  BillingDetails? _shown;
  ApiError? _failure;
  bool _saved = false;
  bool _saving = false;

  bool get _canEdit => !_app.connected || _app.can('mandant.verwalten');

  List<TextEditingController> get _controllers => [
    _holder,
    _iban,
    _bic,
    _bank,
    _taxId,
    _ik,
    _term,
    _payerTerm,
    _footer,
  ];

  @override
  void initState() {
    super.initState();
    _app.addListener(_syncFromState);
    _syncFromState();
  }

  @override
  void dispose() {
    _app.removeListener(_syncFromState);
    for (final c in _controllers) {
      c.dispose();
    }
    super.dispose();
  }

  /// Shows the details the state holds, e.g. after they finished loading.
  void _syncFromState() {
    final details = _app.billing;
    if (identical(details, _shown)) return;
    _shown = details;
    _holder.text = details.accountHolder;
    _iban.text = _spacedIban(details.iban);
    _bic.text = details.bic;
    _bank.text = details.bankName;
    _taxId.text = details.taxId;
    _ik.text = details.ikNumber;
    _term.text = '${details.paymentTermDays}';
    _payerTerm.text = '${details.payerPaymentTermDays}';
    _footer.text = details.invoiceFooter;
  }

  BillingDetails _entered() => BillingDetails(
    accountHolder: _holder.text.trim(),
    iban: _iban.text.replaceAll(' ', '').toUpperCase(),
    bic: _bic.text.trim().toUpperCase(),
    bankName: _bank.text.trim(),
    taxId: _taxId.text.trim(),
    ikNumber: _ik.text.trim(),
    invoiceFooter: _footer.text.trim(),
    paymentTermDays:
        int.tryParse(_term.text.trim()) ?? _app.billing.paymentTermDays,
    payerPaymentTermDays:
        int.tryParse(_payerTerm.text.trim()) ??
        _app.billing.payerPaymentTermDays,
  );

  Future<void> _save() async {
    setState(() {
      _saved = false;
      _failure = null;
      _saving = true;
    });
    try {
      await _app.saveBillingDetails(_entered());
      if (mounted) setState(() => _saved = true);
    } on ApiError catch (error) {
      if (mounted) setState(() => _failure = error);
    } finally {
      if (mounted) setState(() => _saving = false);
    }
  }

  Widget _field(
    String label,
    TextEditingController controller,
    String key, {
    TextInputType? keyboard,
    int? maxLength,
    int maxLines = 1,
    TextCapitalization capitalization = TextCapitalization.none,
  }) => TextField(
    controller: controller,
    enabled: _canEdit && !_saving,
    keyboardType: keyboard,
    maxLength: maxLength,
    minLines: 1,
    maxLines: maxLines,
    textCapitalization: capitalization,
    decoration: InputDecoration(
      labelText: label,
      errorText: _failure?.fieldMessage(key),
    ),
  );

  @override
  Widget build(BuildContext context) {
    return ListenableBuilder(
      listenable: _app,
      builder: (context, _) => SectionCard(
        title: 'Rechnungsdaten',
        subtitle:
            'Erscheinen auf Rechnungen und Mahnschreiben. Ohne Kontoinhaber '
            'und IBAN lassen sich Rechnungen nur als Entwurf anlegen.',
        child: LayoutBuilder(
          builder: (context, box) {
            final half = box.maxWidth >= _wideBreakpoint
                ? (box.maxWidth - 12) / 2
                : box.maxWidth;
            Widget sized(Widget child, {bool full = false}) =>
                SizedBox(width: full ? box.maxWidth : half, child: child);
            return Column(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [
                if (!_app.billing.hasBankDetails) ...[
                  Container(
                    padding: const EdgeInsets.all(12),
                    decoration: BoxDecoration(
                      color: context.colors.amberSoft,
                      borderRadius: BorderRadius.circular(10),
                    ),
                    child: Text(
                      'Ohne Bankverbindung können keine Rechnungen '
                      'ausgestellt werden.',
                      style: TextStyle(
                        fontSize: 13,
                        color: context.colors.amber,
                      ),
                    ),
                  ),
                  const SizedBox(height: 14),
                ],
                Wrap(
                  spacing: 12,
                  runSpacing: 12,
                  children: [
                    sized(_field('Kontoinhaber', _holder, 'accountHolder')),
                    sized(
                      _field(
                        'IBAN',
                        _iban,
                        'iban',
                        capitalization: TextCapitalization.characters,
                      ),
                    ),
                    sized(
                      _field(
                        'BIC',
                        _bic,
                        'bic',
                        capitalization: TextCapitalization.characters,
                      ),
                    ),
                    sized(_field('Bank', _bank, 'bankName')),
                    sized(_field('Steuernummer', _taxId, 'taxId')),
                    sized(
                      _field(
                        'IK-Nummer',
                        _ik,
                        'ikNumber',
                        keyboard: TextInputType.number,
                      ),
                    ),
                    sized(
                      _field(
                        'Zahlungsziel Privat (Tage)',
                        _term,
                        'paymentTermDays',
                        keyboard: TextInputType.number,
                      ),
                    ),
                    sized(
                      _field(
                        'Zahlungsziel Kostenträger (Tage)',
                        _payerTerm,
                        'payerPaymentTermDays',
                        keyboard: TextInputType.number,
                      ),
                    ),
                    sized(
                      full: true,
                      _field(
                        'Fußtext',
                        _footer,
                        'invoiceFooter',
                        maxLength: _maxFooterLength,
                        maxLines: 4,
                        keyboard: TextInputType.multiline,
                      ),
                    ),
                  ],
                ),
                if (_failure != null && _failure!.fields.isEmpty) ...[
                  const SizedBox(height: 10),
                  Text(
                    _failure!.message,
                    style: TextStyle(
                      fontSize: 12.5,
                      color: context.colors.rose,
                    ),
                  ),
                ],
                if (_saved) ...[
                  const SizedBox(height: 10),
                  Text('Rechnungsdaten gespeichert.', style: context.smallText),
                ],
                if (_canEdit) ...[
                  const SizedBox(height: 14),
                  Align(
                    alignment: Alignment.centerLeft,
                    child: AppButton.primary(
                      onPressed: _save,
                      label: 'Speichern',
                      busy: _saving,
                    ),
                  ),
                ],
              ],
            );
          },
        ),
      ),
    );
  }
}
