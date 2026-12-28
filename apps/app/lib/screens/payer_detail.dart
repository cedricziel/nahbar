import 'package:go_router/go_router.dart';
import 'package:material_ui/material_ui.dart';

import '../api_client.dart' show ApiError;
import '../app_state.dart';
import '../buttons.dart';
import '../form_dialog.dart';
import '../models.dart';
import '../payer_model.dart';
import '../theme.dart';
import '../widgets.dart';
import 'history.dart';

String payerPath(String id) => '/payers/$id';

/// One payer: who it is, which budgets it pays and whom to call there.
class PayerDetailPage extends StatefulWidget {
  const PayerDetailPage({super.key, this.payerId});

  static const newPath = '/payers/new';

  /// Null for a new payer.
  final String? payerId;

  @override
  State<PayerDetailPage> createState() => _PayerDetailPageState();
}

class _PayerDetailPageState extends State<PayerDetailPage>
    with SaveFlow<PayerDetailPage> {
  PayerDetail? _detail;
  ApiError? _loadError;

  final _name = TextEditingController();
  final _ik = TextEditingController();
  final _email = TextEditingController();
  final _phone = TextEditingController();
  final _street = TextEditingController();
  final _zip = TextEditingController();
  final _city = TextEditingController();
  final _notes = TextEditingController();
  final _term = TextEditingController();
  var _type = 'pflegekasse';
  var _active = true;
  var _main = _ContactDraft(const PayerContact(main: true));
  var _others = <_ContactDraft>[];
  var _budgets = <PayerBudgetKind, PayerBudget>{};

  bool get _isNew => widget.payerId == null;
  bool get _canEdit => appState.can('kataloge.bearbeiten');
  bool get _enabled => _canEdit && !saving;

  @override
  void initState() {
    super.initState();
    if (_isNew) {
      _show(PayerDetail.preset(Payer('', '', _type, '')));
    } else {
      _load();
    }
  }

  @override
  void dispose() {
    for (final controller in [
      _name,
      _ik,
      _email,
      _phone,
      _street,
      _zip,
      _city,
      _notes,
      _term,
    ]) {
      controller.dispose();
    }
    for (final contact in [_main, ..._others]) {
      contact.dispose();
    }
    super.dispose();
  }

  Future<void> _load() async {
    setState(() => _loadError = null);
    PayerDetail? detail;
    final error = await tryApi(
      () async => detail = await appState.getPayer(widget.payerId!),
    );
    if (!mounted) return;
    setState(() => detail == null ? _loadError = error : _show(detail!));
  }

  void _show(PayerDetail detail) {
    final payer = detail.payer;
    _detail = detail;
    _name.text = payer.name;
    _ik.text = payer.ik;
    _email.text = payer.email;
    _phone.text = payer.phone;
    _street.text = payer.street;
    _zip.text = payer.zip;
    _city.text = payer.city;
    _notes.text = detail.notes;
    _term.text = '${detail.paymentTermDays ?? ''}';
    _type = Payer.types.containsKey(payer.type) ? payer.type : 'other';
    _active = payer.active;
    for (final contact in [_main, ..._others]) {
      contact.dispose();
    }
    _main = _ContactDraft(
      detail.contacts.where((c) => c.main).firstOrNull ??
          const PayerContact(main: true),
    );
    _others = [
      for (final contact in detail.contacts)
        if (!contact.main) _ContactDraft(contact),
    ];
    _budgets = {...detail.budgets};
  }

  /// Presets follow the type; what the office chose for a payer stays.
  void _setType(String? type) => setState(() {
    if (type == null) return;
    final before = PayerDetail.presetBudgets(_type);
    final preset = PayerDetail.presetBudgets(type);
    _type = type;
    for (final kind in PayerBudgetKind.values) {
      final payment = _budgets[kind]!.payment;
      final untouched = _isNew && payment == before[kind]!.payment;
      if (untouched || payment == PayerBudget.undecided) {
        _budgets[kind] = preset[kind]!;
      }
    }
  });

  List<_ContactDraft> get _contacts => [
    for (final contact in [_main, ..._others])
      if (!contact.isEmpty) contact,
  ];

  PayerDetail _entered() => PayerDetail(
    Payer(
      widget.payerId ?? '',
      _name.text.trim(),
      _type,
      _ik.text.trim(),
      email: _email.text.trim(),
      phone: _phone.text.trim(),
      street: _street.text.trim(),
      zip: _zip.text.trim(),
      city: _city.text.trim(),
      active: _active,
    ),
    notes: _notes.text.trim(),
    paymentTermDays: int.tryParse(_term.text.trim()),
    contacts: [for (final contact in _contacts) contact.value],
    budgets: _budgets,
  );

  Map<String, String> _problems(PayerDetail detail) => {
    if (detail.payer.name.isEmpty) 'name': 'Pflichtfeld',
    if (_term.text.trim().isNotEmpty &&
        ((detail.paymentTermDays ?? -1) < 0 || detail.paymentTermDays! > 90))
      'paymentTermDays': 'Zahl zwischen 0 und 90 eingeben',
    for (final (i, contact) in detail.contacts.indexed)
      if (contact.name.isEmpty) 'contacts[$i].name': 'Pflichtfeld',
    for (final MapEntry(key: kind, value: budget) in detail.budgets.entries)
      ...switch (budget) {
        PayerBudget(payment: PayerBudget.undecided) => {
          'budgets.${kind.name}.payment': 'Bitte auswählen',
        },
        PayerBudget(payment: PayerBudget.other, recipientId: null) => {
          'budgets.${kind.name}.recipientId': 'Bitte auswählen',
        },
        PayerBudget(
          payment: PayerBudget.other,
          dispatch: PayerBudget.email,
          :final recipientId,
        )
            when _payer(recipientId)?.email.isEmpty ?? false =>
          {'budgets.${kind.name}.dispatch': payerEmailMissing},
        PayerBudget(payment: PayerBudget.self, dispatch: PayerBudget.email)
            when detail.payer.email.isEmpty =>
          {'email': payerEmailMissing},
        _ => const <String, String>{},
      },
  };

  Payer? _payer(String? id) =>
      appState.payers.where((p) => p.id == id).firstOrNull;

  Future<void> _save() {
    final detail = _entered();
    return submit(_problems(detail), () async {
      _detail = await appState.savePayer(detail);
    });
  }

  @override
  void saved() {
    setState(() {
      saving = false;
      _show(_detail!);
    });
    showNotice(
      context,
      '${_detail!.payer.name} wurde gespeichert.',
      kind: NoticeKind.success,
    );
    if (_isNew) context.pushReplacement(payerPath(_detail!.payer.id));
  }

  void _leave() => context.canPop() ? context.pop() : context.go('/payers');

  Future<void> _delete() async {
    final payer = _detail!.payer;
    if (!await confirmAction(
          context,
          title: '${payer.name} löschen?',
          message: 'Ansprechpartner und Budgets werden mit gelöscht.',
          confirmLabel: 'Löschen',
        ) ||
        !mounted) {
      return;
    }
    final error = await tryApi(() => appState.deletePayer(payer));
    if (!mounted) return;
    if (error == null) {
      showNotice(
        context,
        '${payer.name} wurde gelöscht.',
        kind: NoticeKind.success,
      );
      return _leave();
    }
    if (error.reason != payerInUse || !payer.active) {
      return showNotice(context, error.message, kind: NoticeKind.error);
    }
    if (!await confirmAction(
          context,
          title: '${payer.name} deaktivieren?',
          message:
              '${error.message}\n\nInaktive Kostenträger sind bei neuen '
              'Kunden nicht wählbar.',
          confirmLabel: 'Deaktivieren',
        ) ||
        !mounted) {
      return;
    }
    if (await runApiAction(context, () => appState.deactivatePayer(payer)) &&
        mounted) {
      await _load();
    }
  }

  /// Creates a payer that only receives invoices and picks it for [kind].
  Future<void> _addRecipient(PayerBudgetKind kind) async {
    final id = await showDialog<String>(
      context: context,
      builder: (_) => const RecipientDialog(),
    );
    if (id == null || !mounted) return;
    setState(() {
      _budgets[kind] = PayerBudget(
        payment: PayerBudget.other,
        recipientId: id,
        dispatch: _budgets[kind]!.dispatch,
      );
    });
  }

  @override
  Widget build(BuildContext context) => Scaffold(
    backgroundColor: context.colors.sand,
    body: ListenableBuilder(
      listenable: appState,
      builder: (context, _) => Column(
        children: [
          _header(context),
          Expanded(child: _body(context)),
        ],
      ),
    ),
  );

  Widget _header(BuildContext context) {
    final payer = _detail?.payer;
    return PageHeader.detail(
      back: _leave,
      title: _isNew ? 'Neuer Kostenträger' : payer?.name ?? 'Kostenträger',
      meta: [
        if (payer == null || _isNew)
          'Kassen & Kostenträger'
        else
          'Kassen & Kostenträger · ${payer.typeLabel}',
      ],
      chips: [
        if (payer != null && !payer.active)
          StatusChip('Inaktiv', context.colors.muted),
      ],
      actions: [
        if (_canEdit && _detail != null) ...[
          if (!_isNew)
            AppIconButton(
              tooltip: 'Löschen',
              icon: Icons.delete_outline,
              onPressed: saving ? null : _delete,
            ),
          AppButton.primary(label: 'Speichern', busy: saving, onPressed: _save),
        ],
      ],
    );
  }

  Widget _body(BuildContext context) {
    if (_loadError case final error?) {
      return LoadError(
        title: 'Der Kostenträger konnte nicht geladen werden.',
        error: error,
        onRetry: _load,
      );
    }
    if (_detail == null) return const LoadingState();
    final form = SingleChildScrollView(
      padding: context.pagePadding,
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        spacing: AppSpacing.lg,
        children: [
          if (error case final error?)
            WarningNotice(error, tone: NoticeTone.danger),
          _baseCard(),
          _budgetCard(),
          _contactsCard(context),
          _termCard(context),
          _notesCard(),
        ],
      ),
    );
    return _isNew
        ? form
        : HistoryTabs(
            entity: 'payer',
            entityId: widget.payerId!,
            overview: form,
          );
  }

  Widget _text(
    TextEditingController controller,
    String label, {
    String? field,
    TextInputType? keyboard,
    int maxLines = 1,
  }) => textField(
    controller,
    label,
    enabled: _enabled,
    keyboard: keyboard,
    maxLines: maxLines,
    errorText: field == null ? null : fieldError(field),
  );

  Widget _baseCard() => SectionCard(
    title: 'Kasse und Hauptansprechpartner',
    child: Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        _FieldGrid([
          _text(_name, 'Name', field: 'name'),
          SearchSelect<String>(
            label: 'Art',
            value: _type,
            options: Payer.types,
            errorText: fieldError('type'),
            onChanged: _enabled ? _setType : null,
          ),
          _text(
            _ik,
            'IK-Nummer (9 Ziffern)',
            field: 'ikNumber',
            keyboard: TextInputType.number,
          ),
          _text(_street, 'Straße und Hausnummer'),
          _text(
            _zip,
            'Postleitzahl',
            field: 'zip',
            keyboard: TextInputType.number,
          ),
          _text(_city, 'Ort'),
          _text(_phone, 'Telefon', keyboard: TextInputType.phone),
          _text(
            _email,
            'E-Mail für Rechnungen',
            field: 'email',
            keyboard: TextInputType.emailAddress,
          ),
        ]),
        const Divider(height: AppSpacing.xxl),
        const Text('Hauptansprechpartner', style: AppText.h3),
        const SizedBox(height: AppSpacing.md),
        _contactFields(_main),
        const SizedBox(height: AppSpacing.sm),
        Material(
          type: MaterialType.transparency,
          child: SwitchListTile(
            contentPadding: EdgeInsets.zero,
            title: const Text('Aktiv'),
            subtitle: const Text(
              'Inaktive Kostenträger sind bei neuen Kunden nicht wählbar.',
            ),
            value: _active,
            onChanged: _enabled
                ? (value) => setState(() => _active = value)
                : null,
          ),
        ),
      ],
    ),
  );

  Widget _budgetCard() => SectionCard(
    title: 'Wer zahlt welches Budget?',
    subtitle: 'Bestimmt, wohin die Rechnung geht und auf welchem Weg.',
    child: Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      spacing: AppSpacing.xl,
      children: [
        for (final kind in PayerBudgetKind.values)
          _BudgetFields(
            key: ValueKey('budget-${kind.name}'),
            kind: kind,
            budget: _budgets[kind]!,
            recipients: {
              for (final payer in appState.payers)
                if (payer.id != widget.payerId &&
                    (payer.active || payer.id == _budgets[kind]!.recipientId))
                  payer.id: payer.name,
            },
            errorOf: (field) => fieldError('budgets.${kind.name}.$field'),
            onChanged: _enabled
                ? (budget) => setState(() => _budgets[kind] = budget)
                : null,
            onAddRecipient: () => _addRecipient(kind),
          ),
      ],
    ),
  );

  Widget _contactsCard(BuildContext context) => SectionCard(
    title: 'Weitere Ansprechpartner',
    subtitle:
        'Zum Beispiel je Budget. Betreuungskräfte und Kunden sehen sie '
        'nicht.',
    action: AppButton.tertiary(
      label: 'Ansprechpartner hinzufügen',
      icon: Icons.add,
      onPressed: _enabled
          ? () =>
                setState(() => _others.add(_ContactDraft(const PayerContact())))
          : null,
    ),
    child: Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        if (_others.isEmpty)
          Text(
            'Keine weiteren Ansprechpartner hinterlegt.',
            style: context.smallText,
          ),
        for (final contact in _others) ...[
          if (contact != _others.first) const Divider(height: AppSpacing.xxl),
          _contactFields(contact),
          Align(
            alignment: Alignment.centerRight,
            child: AppButton.tertiary(
              label: 'Entfernen',
              icon: Icons.delete_outline,
              onPressed: _enabled
                  ? () => setState(() {
                      _others.remove(contact);
                      contact.dispose();
                    })
                  : null,
            ),
          ),
        ],
      ],
    ),
  );

  Widget _contactFields(_ContactDraft contact) {
    final index = _contacts.indexOf(contact);
    String? field(String name) => index < 0 ? null : 'contacts[$index].$name';
    return _FieldGrid(key: ObjectKey(contact), [
      _text(contact.name, 'Ansprechpartner', field: field('name')),
      _text(contact.responsibility, 'Zuständigkeit'),
      _text(contact.phone, 'Durchwahl', keyboard: TextInputType.phone),
      _text(
        contact.email,
        'E-Mail des Ansprechpartners',
        field: field('email'),
        keyboard: TextInputType.emailAddress,
      ),
      _text(contact.notes, 'Notiz zum Ansprechpartner', maxLines: 3),
    ]);
  }

  Widget _termCard(BuildContext context) {
    final billing = appState.billing;
    final days = _type == 'self_payer'
        ? billing.paymentTermDays
        : billing.payerPaymentTermDays;
    return SectionCard(
      title: 'Zahlungsziel',
      subtitle:
          'Leer gilt die Vorgabe des Betriebs: $days Tage. Eine Änderung '
          'gilt für Rechnungen, die danach ausgestellt werden.',
      child: _FieldGrid([
        _text(
          _term,
          'Eigenes Zahlungsziel (Tage)',
          field: 'paymentTermDays',
          keyboard: TextInputType.number,
        ),
      ]),
    );
  }

  Widget _notesCard() => SectionCard(
    title: 'Notizen',
    child: _text(_notes, 'Notizen zum Kostenträger', maxLines: 6),
  );
}

/// The fields of one contact while the office edits them.
class _ContactDraft {
  _ContactDraft(PayerContact contact)
    : main = contact.main,
      name = TextEditingController(text: contact.name),
      responsibility = TextEditingController(text: contact.responsibility),
      phone = TextEditingController(text: contact.phone),
      email = TextEditingController(text: contact.email),
      notes = TextEditingController(text: contact.notes);

  final bool main;
  final TextEditingController name;
  final TextEditingController responsibility;
  final TextEditingController phone;
  final TextEditingController email;
  final TextEditingController notes;

  List<TextEditingController> get _all => [
    name,
    responsibility,
    phone,
    email,
    notes,
  ];

  bool get isEmpty => _all.every((field) => field.text.trim().isEmpty);

  PayerContact get value => PayerContact(
    name: name.text.trim(),
    responsibility: responsibility.text.trim(),
    phone: phone.text.trim(),
    email: email.text.trim(),
    notes: notes.text.trim(),
    main: main,
  );

  void dispose() {
    for (final field in _all) {
      field.dispose();
    }
  }
}

/// Form fields in two columns, or one below [compactWidth].
class _FieldGrid extends StatelessWidget {
  const _FieldGrid(this.children, {super.key});

  final List<Widget> children;

  @override
  Widget build(BuildContext context) => LayoutBuilder(
    builder: (context, box) {
      final width = box.maxWidth < compactWidth
          ? box.maxWidth
          : (box.maxWidth - AppSpacing.lg) / 2;
      return Wrap(
        spacing: AppSpacing.lg,
        runSpacing: AppSpacing.md,
        children: [
          for (final child in children) SizedBox(width: width, child: child),
        ],
      );
    },
  );
}

/// Who pays one budget, by which way the invoice goes and to whom.
class _BudgetFields extends StatelessWidget {
  const _BudgetFields({
    super.key,
    required this.kind,
    required this.budget,
    required this.recipients,
    required this.errorOf,
    required this.onChanged,
    required this.onAddRecipient,
  });

  final PayerBudgetKind kind;
  final PayerBudget budget;
  final Map<String, String> recipients;
  final String? Function(String field) errorOf;
  final ValueChanged<PayerBudget>? onChanged;
  final VoidCallback onAddRecipient;

  void _change({String? payment, String? recipientId, String? dispatch}) {
    final chosen = payment ?? budget.payment;
    onChanged?.call(
      PayerBudget(
        payment: chosen,
        recipientId: chosen == PayerBudget.other
            ? recipientId ?? budget.recipientId
            : null,
        dispatch: dispatch ?? budget.dispatch,
      ),
    );
  }

  @override
  Widget build(BuildContext context) => Column(
    crossAxisAlignment: CrossAxisAlignment.stretch,
    spacing: AppSpacing.md,
    children: [
      Text('${kind.label} (${kind.paragraph})', style: AppText.body),
      _FieldGrid([
        dropdownField<String>(
          label: 'Zahlung',
          value: budget.payment,
          options: {
            if (budget.payment == PayerBudget.undecided)
              PayerBudget.undecided: 'Noch nicht festgelegt',
            ...PayerBudget.payments,
          },
          errorText: errorOf('payment'),
          onChanged: onChanged == null
              ? null
              : (payment) => _change(payment: payment),
        ),
        if (budget.payment != PayerBudget.none)
          dropdownField<String>(
            label: 'Versandweg',
            value: budget.dispatch,
            options: PayerBudget.dispatches,
            errorText: errorOf('dispatch'),
            onChanged: onChanged == null
                ? null
                : (dispatch) => _change(dispatch: dispatch),
          ),
        if (budget.payment == PayerBudget.other) ...[
          SearchSelect<String>(
            label: 'Stelle',
            value: budget.recipientId,
            options: recipients,
            errorText: errorOf('recipientId'),
            onChanged: onChanged == null
                ? null
                : (id) => _change(recipientId: id),
          ),
          Align(
            alignment: Alignment.centerLeft,
            child: AppButton.tertiary(
              label: 'Neue Stelle erfassen',
              icon: Icons.add,
              onPressed: onChanged == null ? null : onAddRecipient,
            ),
          ),
        ],
      ]),
    ],
  );
}

/// Creates an office that receives invoices for a payer; closes with its id.
class RecipientDialog extends StatefulWidget {
  const RecipientDialog({super.key});

  @override
  State<RecipientDialog> createState() => _RecipientDialogState();
}

class _RecipientDialogState extends State<RecipientDialog>
    with SaveFlow<RecipientDialog> {
  final _name = TextEditingController();
  final _contact = TextEditingController();
  final _street = TextEditingController();
  final _zip = TextEditingController();
  final _city = TextEditingController();
  final _phone = TextEditingController();
  final _email = TextEditingController();
  String? _id;

  @override
  void dispose() {
    for (final field in [
      _name,
      _contact,
      _street,
      _zip,
      _city,
      _phone,
      _email,
    ]) {
      field.dispose();
    }
    super.dispose();
  }

  @override
  void saved() => Navigator.pop(context, _id);

  Future<void> _save() =>
      submit({if (_name.text.trim().isEmpty) 'name': 'Pflichtfeld'}, () async {
        final contact = _contact.text.trim();
        final payer = Payer(
          '',
          _name.text.trim(),
          'other',
          '',
          email: _email.text.trim(),
          phone: _phone.text.trim(),
          street: _street.text.trim(),
          zip: _zip.text.trim(),
          city: _city.text.trim(),
        );
        final stored = await appState.savePayer(
          PayerDetail(
            payer,
            contacts: [
              if (contact.isNotEmpty) PayerContact(name: contact, main: true),
            ],
            budgets: PayerDetail.presetBudgets(payer.type),
          ),
        );
        _id = stored.payer.id;
      });

  @override
  Widget build(BuildContext context) => FormDialog(
    title: 'Neue Stelle',
    saveLabel: 'Anlegen',
    saving: saving,
    onSave: _save,
    error: error,
    children: [
      textField(_name, 'Name', errorText: fieldError('name')),
      textField(_contact, 'Ansprechpartner'),
      textField(_street, 'Straße und Hausnummer'),
      textField(
        _zip,
        'Postleitzahl',
        errorText: fieldError('zip'),
        keyboard: TextInputType.number,
      ),
      textField(_city, 'Ort'),
      textField(_phone, 'Telefon', keyboard: TextInputType.phone),
      textField(
        _email,
        'E-Mail',
        errorText: fieldError('email'),
        keyboard: TextInputType.emailAddress,
      ),
    ],
  );
}
