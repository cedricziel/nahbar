/// Whether [value] contains [query], ignoring case.
bool containsText(String value, String query) =>
    value.toLowerCase().contains(query.toLowerCase());

/// Whether the phone number [value] contains [query], however either is
/// written: „+49 170 1234567“ finds „0170/123 45 67“. A query without digits
/// is compared as text.
bool containsPhone(String value, String query) {
  final digits = _phoneDigits(query);
  return digits.isEmpty
      ? containsText(value, query)
      : _phoneDigits(value).contains(digits);
}

final _nonDigits = RegExp(r'\D');
final _leadingPlus = RegExp(r'^\D*\+');

/// The digits of [number], a German one in its national form with a leading 0.
String _phoneDigits(String number) {
  final digits = number.replaceAll(_nonDigits, '');
  final international = number.startsWith(_leadingPlus)
      ? digits
      : digits.startsWith('00')
      ? digits.substring(2)
      : null;
  if (international == null) return digits;
  if (!international.startsWith('49')) return international;
  final national = international.substring(2);
  return national.startsWith('0') ? national : '0$national';
}
