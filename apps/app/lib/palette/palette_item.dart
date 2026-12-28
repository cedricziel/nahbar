import 'package:material_ui/material_ui.dart';
import 'package:go_router/go_router.dart';

import 'folding.dart';

/// The groups of the palette, in the order they tie-break.
enum PaletteSection {
  pages('Seiten'),
  actions('Aktionen'),
  clients('Kunden'),
  employees('Mitarbeitende'),
  invoices('Rechnungen'),
  visits('Termine');

  const PaletteSection(this.label);

  final String label;
}

/// Something more to do with an entry than open it.
class PaletteAction {
  const PaletteAction(this.label, this.icon, this.run);

  final String label;
  final IconData icon;
  final void Function(BuildContext context) run;
}

/// One selectable row of the palette.
class PaletteItem {
  const PaletteItem({
    required this.key,
    required this.section,
    required this.title,
    required this.icon,
    required this.run,
    this.detail = '',
    this.actions = const [],
    this.remember = true,
  });

  /// A page of the office navigation: replaces the current page.
  PaletteItem.page({
    required String title,
    required String path,
    required IconData icon,
    String detail = '',
  }) : this(
         key: path,
         section: PaletteSection.pages,
         title: title,
         detail: detail,
         icon: icon,
         run: (context) => context.go(path),
       );

  /// A record: opened on top of the current page so Back returns.
  PaletteItem.record({
    required PaletteSection section,
    required String title,
    required String path,
    required IconData icon,
    String detail = '',
    List<PaletteAction> actions = const [],
  }) : this(
         key: path,
         section: section,
         title: title,
         detail: detail,
         icon: icon,
         run: (context) => context.push(path),
         actions: actions,
       );

  /// Identifies the entry across sessions, e.g. its route.
  final String key;
  final PaletteSection section;
  final String title;
  final String detail;
  final IconData icon;
  final void Function(BuildContext context) run;

  /// The context actions, reached with → or Tab; the first is opening it.
  final List<PaletteAction> actions;

  /// Whether opening it is added to the recents.
  final bool remember;
}

/// What the person picked: an entry, or one of its context actions.
class PaletteChoice {
  const PaletteChoice(this.item, [this.action]);

  final PaletteItem item;
  final PaletteAction? action;

  void run(BuildContext context) => (action?.run ?? item.run)(context);
}

/// An item with the characters of its title and detail the query matched.
class PaletteHit {
  const PaletteHit(
    this.item, {
    this.titleSpans = const [],
    this.detailSpans = const [],
  });

  final PaletteItem item;
  final List<Span> titleSpans;
  final List<Span> detailSpans;
}

class PaletteGroup {
  const PaletteGroup(this.section, this.hits, {this.heading});

  final PaletteSection section;
  final List<PaletteHit> hits;

  /// Replaces the section's name as the group's heading.
  final String? heading;

  String get title => heading ?? section.label;
}
