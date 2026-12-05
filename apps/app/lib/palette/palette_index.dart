import 'package:flutter/material.dart';

import '../access.dart';
import '../app_state.dart';
import '../models.dart';
import '../screens/shell.dart';
import 'palette_item.dart';
import 'search_index.dart';

const _hitsPerSection = 5;

/// What the palette can show for one role, built from the lists the app has
/// already loaded.
class PaletteIndex {
  PaletteIndex(AppState state) {
    final access = state.access;
    bool may(String root) => mayOpen(access, root);
    final entries = <SearchEntry<PaletteItem>>[];
    SearchEntry<PaletteItem> entry(
      PaletteItem item, [
      List<String> keywords = const [],
    ]) => SearchEntry(
      value: item,
      title: item.title,
      detail: item.detail,
      keywords: keywords,
    );

    for (final page in navEntriesFor(access)) {
      final item = PaletteItem.page(
        title: page.label,
        detail: page.subtitle,
        path: page.path,
        icon: page.icon,
      );
      pages.add(item);
      entries.add(entry(item));
    }
    if (may('/clients')) {
      for (final c in state.clients) {
        entries.add(
          entry(
            PaletteItem.record(
              section: PaletteSection.clients,
              title: c.name,
              detail: c.city,
              path: '/clients/${c.id}',
              icon: Icons.person_outline,
            ),
            [c.street, c.zip, c.payer],
          ),
        );
      }
    }
    if (may('/employees')) {
      for (final e in state.employees) {
        entries.add(
          entry(
            PaletteItem.record(
              section: PaletteSection.employees,
              title: e.name,
              detail: e.team,
              path: '/employees/${e.id}',
              icon: Icons.badge_outlined,
            ),
            [e.location],
          ),
        );
      }
    }
    if (may('/invoices')) {
      for (final i in state.invoices) {
        entries.add(
          entry(
            PaletteItem.record(
              section: PaletteSection.invoices,
              title: i.number,
              detail: i.clientName,
              path: '/invoices/${i.id}',
              icon: Icons.receipt_long_outlined,
            ),
            [i.payerName, i.statusLabel],
          ),
        );
      }
    }
    if (may('/visits')) {
      for (final v in state.visits) {
        entries.add(
          entry(
            PaletteItem.record(
              section: PaletteSection.visits,
              title: '${v.clientName} · ${v.serviceName}',
              detail:
                  '${weekdayShort(v.start)} ${dateShort(v.start)} ${timeDe(v.start)} · ${v.employeeName}',
              path: '/visits/${v.id}',
              icon: Icons.event_note_outlined,
            ),
            [dateDe(v.start)],
          ),
        );
      }
    }
    _search = SearchIndex(entries);
  }

  final pages = <PaletteItem>[];
  late final SearchIndex<PaletteItem> _search;

  /// The groups to show for [text], best group first. A blank query lists the
  /// pages.
  List<PaletteGroup> query(String text) {
    if (text.trim().isEmpty) {
      return [
        PaletteGroup(PaletteSection.pages, [
          for (final page in pages) PaletteHit(page),
        ]),
      ];
    }
    final bySection = <PaletteSection, List<PaletteHit>>{};
    for (final result in _search.search(text)) {
      final hits = bySection.putIfAbsent(result.entry.value.section, () => []);
      if (hits.length < _hitsPerSection) {
        hits.add(
          PaletteHit(
            result.entry.value,
            titleSpans: result.titleSpans,
            detailSpans: result.detailSpans,
          ),
        );
      }
    }
    return [for (final e in bySection.entries) PaletteGroup(e.key, e.value)];
  }
}

/// Builds the [PaletteIndex] once and again only after the data changed, not
/// on every keystroke.
class PaletteIndexer {
  PaletteIndexer(this._state) {
    _state.addListener(_invalidate);
  }

  final AppState _state;
  PaletteIndex? _index;

  PaletteIndex get index => _index ??= PaletteIndex(_state);

  void _invalidate() => _index = null;
}

final paletteIndexer = PaletteIndexer(appState);
