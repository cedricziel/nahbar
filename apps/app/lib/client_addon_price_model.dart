import 'models.dart';

/// An agreed amount per visit of one client for a flat add-on such as the
/// Anfahrtspauschale. It replaces the catalogue price from [validFrom] to
/// [validTo] (open-ended when null), both days included.
class ClientAddonPrice {
  ClientAddonPrice({
    required this.id,
    required this.serviceTypeId,
    required this.serviceTypeName,
    required this.amountCents,
    required this.validFrom,
    this.validTo,
    this.note = '',
  });

  final String id;
  final String serviceTypeId;
  final String serviceTypeName;
  final int amountCents;
  final DateTime validFrom;
  final DateTime? validTo;

  /// Why the amount differs; an internal remark that never reaches a client.
  final String note;

  /// The period as the client page words it: "ab 01.03.2027" when open-ended,
  /// otherwise "01.03.2027 bis 31.03.2027".
  String get periodLabel => validTo == null
      ? 'ab ${dateDe(validFrom)}'
      : '${dateDe(validFrom)} bis ${dateDe(validTo!)}';

  /// "Anfahrtspauschale · 2,50 € je Einsatz · ab 01.03.2027 · Notiz".
  String get summary => [
    serviceTypeName,
    '${euro(amountCents, precise: true)} je Einsatz',
    periodLabel,
    if (note.isNotEmpty) note,
  ].join(' · ');
}
