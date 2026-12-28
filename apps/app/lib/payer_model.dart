import 'api_mapping.dart';
import 'models.dart';

/// The reason of the refusal to delete a payer that is still referred to.
const payerInUse = 'payer_in_use';
const payerEmailMissing =
    'Für den Versand per E-Mail fehlt die E-Mail-Adresse.';

/// The budgets a payer can pay, in the order they are used up.
enum PayerBudgetKind {
  entlastung('Entlastungsbetrag', '§ 45b'),
  verhinderung('Verhinderungspflege', '§ 39'),
  umwandlung('Umwandlungsanspruch', '§ 45a');

  const PayerBudgetKind(this.label, this.paragraph);
  final String label;
  final String paragraph;
}

/// Who pays one budget of a payer and how its invoice travels.
class PayerBudget {
  const PayerBudget({
    this.payment = undecided,
    this.recipientId,
    this.dispatch = 'post',
  });

  PayerBudget.fromJson(Json data)
    : payment = data['payment'] as String? ?? '',
      recipientId = data['recipientId'] as String?,
      dispatch = data['dispatch'] as String? ?? '';

  static const undecided = '';
  static const self = 'self';
  static const other = 'other';
  static const none = 'none';
  static const email = 'email';

  static const payments = {
    self: 'Kasse zahlt selbst',
    other: 'Geht an andere Stelle',
    none: 'Wird nicht gezahlt',
  };
  static const dispatches = {email: 'E-Mail', 'post': 'Post'};

  final String payment;

  /// The payer that gets the invoice with [payment] `other`.
  final String? recipientId;
  final String dispatch;

  Json toJson() => {
    'payment': payment,
    'recipientId': recipientId,
    'dispatch': dispatch,
  };
}

/// A person at the payer.
class PayerContact {
  const PayerContact({
    this.name = '',
    this.responsibility = '',
    this.phone = '',
    this.email = '',
    this.notes = '',
    this.main = false,
  });

  PayerContact.fromJson(Json data)
    : name = data['name'] as String? ?? '',
      responsibility = data['responsibility'] as String? ?? '',
      phone = data['phone'] as String? ?? '',
      email = data['email'] as String? ?? '',
      notes = data['notes'] as String? ?? '',
      main = data['main'] == true;

  final String name;
  final String responsibility;
  final String phone;
  final String email;
  final String notes;
  final bool main;

  Json toJson() => {
    'name': name,
    'responsibility': responsibility,
    'phone': phone,
    'email': email,
    'notes': notes,
    'main': main,
  };
}

/// A payer with what only the office sees.
class PayerDetail {
  const PayerDetail(
    this.payer, {
    this.notes = '',
    this.paymentTermDays,
    this.contacts = const [],
    this.budgets = const {},
  });

  /// A payer the office has not said more about.
  PayerDetail.preset(this.payer)
    : notes = '',
      paymentTermDays = null,
      contacts = const [],
      budgets = presetBudgets(payer.type);

  PayerDetail.fromJson(Json data)
    : payer = payerFromJson(data),
      paymentTermDays = (data['paymentTermDays'] as num?)?.toInt(),
      notes = data['notes'] as String? ?? '',
      contacts = [
        for (final row in jsonRows(data['contacts']))
          PayerContact.fromJson(row),
      ],
      budgets = {
        for (final kind in PayerBudgetKind.values)
          kind: switch (data['budgets']) {
            final Map budgets when budgets[kind.name] is Map =>
              PayerBudget.fromJson((budgets[kind.name] as Map).cast()),
            _ => const PayerBudget(),
          },
      };

  final Payer payer;
  final String notes;

  /// The payer's own payment term; null means the company's.
  final int? paymentTermDays;
  final List<PayerContact> contacts;
  final Map<PayerBudgetKind, PayerBudget> budgets;

  /// A Pflegekasse pays every budget itself until the office says otherwise;
  /// for any other type nothing is assumed.
  static Map<PayerBudgetKind, PayerBudget> presetBudgets(String type) => {
    for (final kind in PayerBudgetKind.values)
      kind: PayerBudget(
        payment: type == 'pflegekasse'
            ? PayerBudget.self
            : PayerBudget.undecided,
      ),
  };

  bool sendsTo(String payerId) =>
      budgets.values.any((budget) => budget.recipientId == payerId);

  PayerDetail withPayer(Payer payer) => PayerDetail(
    payer,
    notes: notes,
    paymentTermDays: paymentTermDays,
    contacts: contacts,
    budgets: budgets,
  );

  /// Undecided budgets are left out, so the API keeps them undecided.
  Json toJson() => {
    ...payerToJson(payer),
    'notes': notes,
    'paymentTermDays': paymentTermDays,
    'contacts': [for (final contact in contacts) contact.toJson()],
    'budgets': {
      for (final MapEntry(:key, :value) in budgets.entries)
        if (value.payment.isNotEmpty) key.name: value.toJson(),
    },
  };
}
