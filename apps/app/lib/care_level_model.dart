import 'models.dart';

/// A Pflegegrad and its first day, null while not known. It holds until the
/// day before the next entry.
class CareLevelEntry {
  const CareLevelEntry({
    required this.id,
    required this.careLevel,
    this.validFrom,
  });

  final String id;
  final int careLevel;
  final DateTime? validFrom;

  String get levelLabel =>
      careLevel == 0 ? 'Kein Pflegegrad' : 'Pflegegrad $careLevel';

  /// „ab 01.05.2024“
  String get startLabel => switch (validFrom) {
    final day? => 'ab ${dateDe(day)}',
    null => 'Beginn unbekannt',
  };
}
