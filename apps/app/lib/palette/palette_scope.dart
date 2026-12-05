import 'palette_item.dart';

/// What a leading character in the query narrows the search to.
enum PaletteScope {
  all(null, 'Alles', null, ''),
  commands('>', 'Befehle', {
    PaletteSection.pages,
    PaletteSection.actions,
  }, 'Befehl oder Seite'),
  people('@', 'Personen', {
    PaletteSection.clients,
    PaletteSection.employees,
  }, 'Name einer Person eingeben'),
  invoices('#', 'Rechnungen', {
    PaletteSection.invoices,
  }, 'Rechnungsnummer eingeben');

  const PaletteScope(this.prefix, this.label, this.sections, this.emptyHint);

  final String? prefix;
  final String label;

  /// The sections searched; null means all of them.
  final Set<PaletteSection>? sections;

  /// What to ask for while only the prefix is typed.
  final String emptyHint;

  /// The scope the prefix of [text] selects, and the rest of the query.
  static (PaletteScope, String) parse(String text) {
    final trimmed = text.trimLeft();
    for (final scope in values) {
      final prefix = scope.prefix;
      if (prefix != null && trimmed.startsWith(prefix)) {
        return (scope, trimmed.substring(prefix.length).trim());
      }
    }
    return (all, text.trim());
  }
}
