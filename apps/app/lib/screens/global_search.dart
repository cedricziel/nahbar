import 'package:flutter/material.dart';
import 'package:go_router/go_router.dart';

import '../access.dart';
import '../app_state.dart';
import '../theme.dart';

/// A match of the header search and the page it opens.
class SearchHit {
  const SearchHit(this.label, this.detail, this.icon, this.path);

  final String label;
  final String detail;
  final IconData icon;
  final String path;
}

const _maxHitsPerKind = 5;

/// Clients and staff by name, invoices by number or client, from the lists the
/// app has already loaded for the tenant. Kinds the role may not open are left
/// out.
List<SearchHit> searchHits(AppState state, String query) {
  final term = query.trim().toLowerCase();
  if (term.isEmpty) return const [];
  bool matches(String text) => text.toLowerCase().contains(term);
  final role = state.accessRole;
  Iterable<SearchHit> take(String root, Iterable<SearchHit> hits) =>
      mayOpen(role, root) ? hits.take(_maxHitsPerKind) : const [];
  return [
    ...take('/clients', [
      for (final c in state.clients)
        if (matches(c.name))
          SearchHit(
            c.name,
            'Kunde · ${c.city}',
            Icons.person_outline,
            '/clients/${c.id}',
          ),
    ]),
    ...take('/employees', [
      for (final e in state.employees)
        if (matches(e.name))
          SearchHit(
            e.name,
            'Mitarbeiter:in · ${e.team}',
            Icons.badge_outlined,
            '/employees/${e.id}',
          ),
    ]),
    ...take('/invoices', [
      for (final i in state.invoices)
        if (matches(i.number) || matches(i.clientName))
          SearchHit(
            i.number,
            'Rechnung · ${i.clientName}',
            Icons.receipt_long_outlined,
            '/invoices/${i.id}',
          ),
    ]),
  ];
}

/// The search field in the top bar. [onOpen] defaults to navigating there.
class GlobalSearch extends StatelessWidget {
  const GlobalSearch({super.key, this.onOpen});

  final void Function(String path)? onOpen;

  @override
  Widget build(BuildContext context) {
    return SearchAnchor(
      viewHintText: 'Kunde, Mitarbeiter:in oder Rechnungsnummer',
      builder: (context, controller) => Semantics(
        button: true,
        label: 'Suche',
        excludeSemantics: true,
        child: InkWell(
          onTap: controller.openView,
          borderRadius: BorderRadius.circular(10),
          child: Container(
            width: 240,
            height: 36,
            padding: const EdgeInsets.symmetric(horizontal: 12),
            decoration: BoxDecoration(
              color: NahbarColors.sand,
              borderRadius: BorderRadius.circular(10),
            ),
            child: const Row(
              children: [
                Icon(Icons.search, size: 17, color: NahbarColors.muted),
                SizedBox(width: 8),
                Expanded(
                  child: Text(
                    'Kunde, Mitarbeiter:in, Rechnung …',
                    maxLines: 1,
                    overflow: TextOverflow.ellipsis,
                    style: TextStyle(fontSize: 12, color: NahbarColors.muted),
                  ),
                ),
              ],
            ),
          ),
        ),
      ),
      suggestionsBuilder: (context, controller) {
        if (controller.text.trim().isEmpty) {
          return const [
            ListTile(
              title: Text('Namen oder Rechnungsnummer eingeben'),
              dense: true,
            ),
          ];
        }
        final hits = searchHits(appState, controller.text);
        if (hits.isEmpty) {
          return [
            ListTile(
              title: Text('Keine Treffer für „${controller.text.trim()}“'),
              dense: true,
            ),
          ];
        }
        return [
          for (final hit in hits)
            ListTile(
              leading: Icon(hit.icon),
              title: Text(hit.label),
              subtitle: Text(hit.detail),
              onTap: () {
                controller.closeView(null);
                (onOpen ?? context.push)(hit.path);
              },
            ),
        ];
      },
    );
  }
}
