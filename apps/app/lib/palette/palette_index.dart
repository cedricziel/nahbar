import 'package:material_ui/material_ui.dart';
import 'package:go_router/go_router.dart';

import '../access.dart';
import '../app_state.dart';
import '../invoice_payments.dart';
import '../models.dart';
import '../screens/client_dialog.dart';
import '../screens/invoice_create.dart';
import '../screens/password.dart';
import '../screens/shell.dart';
import '../screens/visit_correction.dart';
import '../screens/vacation.dart';
import '../sign_out.dart';
import 'palette_item.dart';
import 'palette_scope.dart';
import 'smart_queries.dart';
import 'search_index.dart';

const _hitsPerSection = 5;

PaletteAction _open(String path) =>
    PaletteAction('Öffnen', Icons.open_in_new, (context) => context.push(path));

String _path(String path, Map<String, String> query) =>
    Uri(path: path, queryParameters: query).toString();

/// What the palette can show for one role, built from the lists the app has
/// already loaded.
class PaletteIndex {
  PaletteIndex(AppState state) : _access = state.access {
    final access = _access;
    bool may(String root) => mayOpen(access, root);
    final entries = <SearchEntry<PaletteItem>>[];
    SearchEntry<PaletteItem> entry(
      PaletteItem item, [
      List<String> keywords = const [],
    ]) {
      _byKey[item.key] = item;
      return SearchEntry(
        value: item,
        title: item.title,
        detail: item.detail,
        keywords: keywords,
      );
    }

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
    void action(
      String title,
      IconData icon,
      void Function(BuildContext) run, {
      String detail = '',
      List<String> keywords = const [],
      bool remember = true,
    }) {
      final item = PaletteItem(
        key: 'action:$title',
        section: PaletteSection.actions,
        title: title,
        detail: detail,
        icon: icon,
        run: run,
        remember: remember,
      );
      actions.add(item);
      entries.add(entry(item, keywords));
    }

    if (may('/clients') && state.can('klienten.bearbeiten')) {
      action(
        'Neuer Kunde',
        Icons.person_add_alt_1_outlined,
        (context) => showClientDialog(context),
        detail: 'Stammdaten anlegen',
        keywords: ['anlegen', 'erstellen', 'hinzufügen'],
      );
    }
    if (may('/invoices') && state.can('rechnungen.erstellen')) {
      action(
        'Neue Rechnung',
        Icons.post_add_outlined,
        (context) => showInvoiceCreateDialog(context),
        detail: 'Rechnung für einen Monat erstellen',
        keywords: ['anlegen', 'erstellen', 'Abrechnung'],
      );
    }
    if (may('/billing-run') && state.canRunBilling) {
      action(
        'Monat abrechnen',
        Icons.fact_check_outlined,
        (context) => context.go('/billing-run'),
        detail: 'Rechnungen aller Kunden eines Monats ausstellen',
        keywords: [
          'Monatsabrechnung',
          'Abrechnungslauf',
          'Sammelabrechnung',
          'Pflegekasse',
        ],
      );
    }
    if (may('/schedule')) {
      action(
        'Einsatz planen',
        Icons.event_available_outlined,
        (context) => context.go('/schedule'),
        detail: 'Dienstplan öffnen',
        keywords: ['Termin', 'Einsatz anlegen'],
      );
    }
    if (state.canCorrectVisits) {
      action(
        'Einsatz nachtragen',
        Icons.history_edu_outlined,
        (context) => showManualVisitDialog(context),
        detail: 'Vergangenen Einsatz erfassen',
        keywords: ['Nachtrag', 'Einsatz erfassen', 'korrigieren'],
      );
    }
    if (may('/vacation')) {
      action(
        'Urlaub eintragen',
        Icons.beach_access_outlined,
        (context) => showAbsenceDialog(context),
        detail: 'Abwesenheit erfassen',
        keywords: ['Abwesenheit', 'krank', 'Krankmeldung'],
      );
    }
    action(
      'Passwort ändern',
      Icons.lock_reset_outlined,
      (context) => showChangePassword(context),
      detail: 'Eigenes Passwort ersetzen',
      keywords: ['Kennwort', 'Zugang'],
    );
    action(
      'Abmelden',
      Icons.logout,
      (context) => signOutAndLeave(context),
      detail: 'Von diesem Gerät abmelden',
      keywords: ['Logout', 'ausloggen'],
      remember: false,
    );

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
              actions: [
                _open('/clients/${c.id}'),
                if (may('/schedule') && state.can('dienstplan.bearbeiten'))
                  PaletteAction(
                    'Einsatz planen',
                    Icons.event_available_outlined,
                    (context) =>
                        context.go(_path('/schedule', {'client': c.id})),
                  ),
                if (may('/invoices'))
                  PaletteAction(
                    'Rechnungen',
                    Icons.receipt_long_outlined,
                    (context) =>
                        context.go(_path('/invoices', {'client': c.id})),
                  ),
              ],
            ),
            [c.clientNumber, c.street, c.zip, c.payer],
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
              actions: [
                _open('/employees/${e.id}'),
                if (may('/schedule') && state.can('dienstplan.bearbeiten'))
                  PaletteAction(
                    'Einsatz zuweisen',
                    Icons.event_available_outlined,
                    (context) =>
                        context.go(_path('/schedule', {'employee': e.id})),
                  ),
                if (may('/vacation'))
                  PaletteAction(
                    'Urlaub eintragen',
                    Icons.beach_access_outlined,
                    (context) => showAbsenceDialog(context, employee: e),
                  ),
              ],
            ),
            [e.location],
          ),
        );
      }
    }
    if (may('/invoices')) {
      final mayBook = state.can('zahlungen.erfassen');
      for (final i in state.invoices) {
        entries.add(
          entry(
            PaletteItem.record(
              section: PaletteSection.invoices,
              title: i.status == 'draft' ? 'Entwurf' : i.number,
              detail: i.clientName,
              path: '/invoices/${i.id}',
              icon: Icons.receipt_long_outlined,
              actions: [
                _open('/invoices/${i.id}'),
                if (mayBook && i.status == 'issued')
                  PaletteAction(
                    'Zahlung erfassen',
                    Icons.payments_outlined,
                    (context) => recordPayment(context, state, i),
                  ),
              ],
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
              actions: [_open('/visits/${v.id}')],
            ),
            [dateDe(v.start)],
          ),
        );
      }
    }
    _search = SearchIndex(entries);
  }

  final Access _access;
  final pages = <PaletteItem>[];
  final actions = <PaletteItem>[];
  final _byKey = <String, PaletteItem>{};
  late final SearchIndex<PaletteItem> _search;

  /// The groups to show for [text], best group first. A blank query lists the
  /// [recent] entries, the pages and the actions; a leading `>`, `@` or `#` narrows the search.
  List<PaletteGroup> query(
    String text, {
    List<String> recent = const [],
    DateTime? now,
  }) {
    final (scope, rest) = PaletteScope.parse(text);
    if (rest.isEmpty) {
      return switch (scope) {
        PaletteScope.all => [
          ?_recentGroup(recent),
          _group(PaletteSection.pages, pages),
          _group(PaletteSection.actions, actions),
        ],
        PaletteScope.commands => [
          _group(PaletteSection.actions, actions),
          _group(PaletteSection.pages, pages),
        ],
        _ => const [],
      };
    }
    final bySection = <PaletteSection, List<PaletteHit>>{};
    final smart = scope == PaletteScope.all ? _smartGroup(rest, now) : null;
    for (final result in _search.search(rest)) {
      final item = result.entry.value;
      if (scope.sections?.contains(item.section) == false) continue;
      final hits = bySection.putIfAbsent(item.section, () => []);
      if (hits.length < _hitsPerSection) {
        hits.add(
          PaletteHit(
            item,
            titleSpans: result.titleSpans,
            detailSpans: result.detailSpans,
          ),
        );
      }
    }
    final groups = [
      for (final e in bySection.entries) PaletteGroup(e.key, e.value),
    ];
    // People before records: a matching employee group stands ahead of the
    // client group even when a client ranks higher.
    final clients = groups.indexWhere(
      (g) => g.section == PaletteSection.clients,
    );
    final employees = groups.indexWhere(
      (g) => g.section == PaletteSection.employees,
    );
    if (clients >= 0 && employees > clients) {
      groups.insert(clients, groups.removeAt(employees));
    }
    return [?smart, ...groups];
  }

  /// Date words and invoice status words as ready-made commands, for the pages
  /// the role may open.
  PaletteGroup? _smartGroup(String text, DateTime? now) {
    final hits = [
      for (final q in smartQueries(text, now: now))
        if (mayOpen(_access, q.path))
          PaletteHit(
            PaletteItem(
              key: 'smart:${q.path}',
              section: PaletteSection.actions,
              title: q.title,
              detail: q.detail,
              icon: q.icon,
              run: (context) => context.go(q.path),
              remember: false,
            ),
          ),
    ];
    return hits.isEmpty
        ? null
        : PaletteGroup(PaletteSection.actions, hits, heading: 'Vorschläge');
  }

  /// The recent entries that still exist for this role, newest first.
  PaletteGroup? _recentGroup(List<String> keys) {
    final hits = [
      for (final key in keys)
        if (_byKey[key] case final item?) PaletteHit(item),
    ];
    return hits.isEmpty
        ? null
        : PaletteGroup(PaletteSection.pages, hits, heading: 'Zuletzt geöffnet');
  }

  PaletteGroup _group(PaletteSection section, List<PaletteItem> items) =>
      PaletteGroup(section, [for (final item in items) PaletteHit(item)]);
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
