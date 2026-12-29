/// What a session may open and do, from the permissions and active modules
/// `/me` reports. Pages, menus, the router and in-screen actions all ask
/// [Access.can] and [Access.moduleActive] instead of a role name.
library;

/// How far a data permission reaches; a wider scope includes the narrower.
enum Scope { eigene, team, alle }

/// The module each permission belongs to, as in the catalog of
/// apps/api/internal/api/permissions.go. A permission counts only while its
/// module is active.
const permissionModules = {
  'uebersicht.lesen': 'kern',
  'zugaenge.verwalten': 'kern',
  'rollen.verwalten': 'kern',
  'klienten.lesen': 'kern',
  'klienten.bearbeiten': 'kern',
  'mitarbeitende.lesen': 'kern',
  'mitarbeitende.bearbeiten': 'kern',
  'personalakte.lesen': 'kern',
  'personalakte.bearbeiten': 'kern',
  'personalbogen.exportieren': 'kern',
  'verguetung.lesen': 'kern',
  'verguetung.bearbeiten': 'kern',
  'kataloge.bearbeiten': 'kern',
  'mandant.verwalten': 'kern',
  'bankverbindung.lesen': 'kern',
  'datenschutz.verwalten': 'kern',
  'aenderungen.lesen': 'kern',
  'feiertage.lesen': 'kern',
  'dienstplan.lesen': 'einsatzplanung',
  'dienstplan.bearbeiten': 'einsatzplanung',
  'einsaetze.lesen': 'einsaetze',
  'einsaetze.durchfuehren': 'einsaetze',
  'einsaetze.hinweisen': 'einsaetze',
  'einsaetze.umplanen': 'einsaetze',
  'einsaetze.korrigieren': 'einsaetze',
  'anhaenge.lesen': 'einsaetze',
  'anhaenge.hochladen': 'einsaetze',
  'leistungsnachweise.lesen': 'einsaetze',
  'leistungen.freigeben': 'einsaetze',
  'arbeitszeit.korrigieren': 'einsaetze',
  'abwesenheiten.lesen': 'abwesenheiten',
  'abwesenheiten.beantragen': 'abwesenheiten',
  'abwesenheiten.freigeben': 'abwesenheiten',
  'fahrten.lesen': 'fahrtkosten',
  'fahrten.korrigieren': 'fahrtkosten',
  'kilometersaetze.festlegen': 'fahrtkosten',
  'fahrtkostenabrechnungen.lesen': 'fahrtkosten',
  'fahrtkostenabrechnungen.erstellen': 'fahrtkosten',
  'fahrtkostenabrechnungen.einreichen': 'fahrtkosten',
  'fahrtkostenabrechnungen.freigeben': 'fahrtkosten',
  'fahrtkostenabrechnungen.exportieren': 'fahrtkosten',
  'kundenpreise.festlegen': 'abrechnung',
  'rechnungen.lesen': 'abrechnung',
  'rechnungen.erstellen': 'abrechnung',
  'rechnungen.ausstellen': 'abrechnung',
  'rechnungen.stornieren': 'abrechnung',
  'zahlungen.erfassen': 'abrechnung',
  'mahnungen.lesen': 'mahnwesen',
  'mahnungen.erstellen': 'mahnwesen',
  'mahnwesen.einstellen': 'mahnwesen',
  'buchhaltung.exportieren': 'buchhaltungsexport',
  'buchhaltung.einstellen': 'buchhaltungsexport',
  'kundendokumente.lesen': 'kundendokumente',
  'kundendokumente.hochladen': 'kundendokumente',
  'webhooks.verwalten': 'webhooks',
  'module.verwalten': 'kern',
  'chat.nutzen': 'chat',
  'chatraeume.verwalten': 'chat',
  'chatnachrichten.loeschen': 'chat',
};

/// The modules of the catalog in apps/api/internal/api/permissions.go with
/// their prerequisites and what each covers. The API sends key, name and
/// prerequisites with `GET /modules`; the description lives only here.
const moduleCatalog = {
  'kern': (
    name: 'Kern',
    requires: <String>[],
    description: 'Anmeldung, Übersicht, Kunden, Mitarbeitende, Kataloge, Zugänge und Datenschutz',
  ),
  'einsatzplanung': (
    name: 'Einsatzplanung',
    requires: ['kern'],
    description: 'Dienstplan, Zuordnungen, Veröffentlichen und Auslastung',
  ),
  'einsaetze': (
    name: 'Einsätze',
    requires: ['kern'],
    description: 'Check-in und Check-out, Anhänge, Umplanen, Vertretung und Leistungsnachweise',
  ),
  'abwesenheiten': (
    name: 'Abwesenheiten',
    requires: ['kern'],
    description: 'Urlaub und Krankheit beantragen und freigeben',
  ),
  'fahrtkosten': (
    name: 'Fahrtkosten',
    requires: ['einsaetze'],
    description: 'Fahrten, Kilometersätze und Fahrtkostenabrechnungen',
  ),
  'abrechnung': (
    name: 'Abrechnung',
    requires: ['einsaetze'],
    description: 'Rechnungen, Budgets, Zahlungen und Storno',
  ),
  'mahnwesen': (
    name: 'Mahnwesen',
    requires: ['abrechnung'],
    description: 'Mahnstufen, Mahnschreiben und Mahngebühren',
  ),
  'buchhaltungsexport': (
    name: 'Buchhaltungsexport',
    requires: ['abrechnung'],
    description: 'DATEV-Export und seine Einstellungen',
  ),
  'kundendokumente': (
    name: 'Kundendokumente',
    requires: ['kern'],
    description: 'Dokumente für Kundinnen und Kunden ablegen',
  ),
  'assistent': (
    name: 'Assistent',
    requires: ['kern'],
    description: 'Chat-Assistent und MCP-Schnittstelle',
  ),
  'chat': (
    name: 'Chat',
    requires: ['kern'],
    description: 'Räume für Absprachen der Mitarbeitenden',
  ),
  'webhooks': (
    name: 'Webhooks',
    requires: ['kern'],
    description: 'Ereignisse an Systeme außerhalb senden',
  ),
};

final allModules = moduleCatalog.keys.toSet();

class Access {
  Access({
    required this._grants,
    required this._modules,
    required this.kind,
    this.roleNames = const [],
    this.ownTeam,
  });

  /// Reads `kind`, `roles`, `permissions` and `modules` of a `/me` user.
  factory Access.fromJson(Map<String, dynamic> data) {
    return Access(
      grants: parseGrants([
        for (final p in data['permissions'] as List? ?? const []) p as String,
      ]),
      modules: {
        for (final m in data['modules'] as List? ?? const []) m as String,
      },
      kind: data['kind'] as String? ?? 'personal',
      roleNames: [
        for (final r in data['roles'] as List? ?? const [])
          (r as Map)['name'] as String,
      ],
      ownTeam: data['team'] as String? ?? '',
    );
  }

  /// A session holding one system role with every module active; also what
  /// a demo persona plays.
  factory Access.systemRole(String key) => _systemRoles.putIfAbsent(
    key,
    () => Access(
      grants: parseGrants(systemRolePermissions(key)),
      modules: allModules,
      kind: systemRoleKind(key),
      roleNames: [?systemRoleNames[key]],
    ),
  );
  static final _systemRoles = <String, Access>{};

  final Map<String, Scope> _grants;
  final Set<String> _modules;

  /// `personal` for staff logins, `kunde` for client logins.
  final String kind;
  final List<String> roleNames;

  /// The team of the logged-in employee, empty without one. Null in the demo,
  /// which has no team and lets team scopes through.
  final String? ownTeam;

  bool get isClient => kind == 'kunde';

  /// Whether this session holds every one of [grants], each with at least
  /// the same scope.
  bool covers(Map<String, Scope> grants) => grants.entries.every(
    (g) => (_grants[g.key]?.index ?? -1) >= g.value.index,
  );

  /// The scope this session holds [permission] with, whatever its module.
  Scope? scopeOf(String permission) => _grants[permission];

  bool moduleActive(String key) => key == 'kern' || _modules.contains(key);

  /// The same session with only [modules] active, as after a module switch.
  Access withModules(Set<String> modules) => Access(
    grants: _grants,
    modules: modules,
    kind: kind,
    roleNames: roleNames,
    ownTeam: ownTeam,
  );

  /// Whether this session changes things of an employee in [employeeTeam]: a
  /// team scope reaches only the own team, even where the session reads every
  /// team.
  bool canChangeFor(String permission, String employeeTeam) {
    if (!can(permission)) return false;
    if (can(permission, scope: Scope.alle)) return true;
    final own = ownTeam;
    return own == null || (own.isNotEmpty && own == employeeTeam);
  }

  /// Whether the permission is held with at least [scope] and its module is
  /// active. Permissions without a scope count as `alle`.
  bool can(String permission, {Scope scope = Scope.eigene}) {
    final held = _grants[permission];
    return held != null &&
        held.index >= scope.index &&
        moduleActive(permissionModules[permission] ?? 'kern');
  }
}

/// Parses `key` and `key:scope` grants; the widest scope per key wins.
Map<String, Scope> parseGrants(Iterable<String> grants) {
  final out = <String, Scope>{};
  for (final grant in grants) {
    final [key, ...rest] = grant.split(':');
    final scope = rest.isEmpty ? Scope.alle : Scope.values.byName(rest.first);
    if (out[key] case final held? when held.index >= scope.index) continue;
    out[key] = scope;
  }
  return out;
}

/// What a page needs: [permission] with [scope], and [module] active when the
/// page belongs to another module than its permission.
class PageAccess {
  const PageAccess(this.permission, {this.scope = Scope.eigene, this.module});
  final String permission;
  final Scope scope;
  final String? module;
}

/// Desk pages without a permission of their own follow the team overview.
const _desk = PageAccess('uebersicht.lesen', scope: Scope.team);

/// Access per path prefix; a detail page such as `/clients/:id` shares the
/// access of its list, and the longest prefix wins, so `/settings/webhooks/:id`
/// is stricter than `/settings`. `/betreuung` is the client logins' own page.
/// Paths missing here, like `/login`, are open to all.
const pageAccess = <String, PageAccess>{
  '/dashboard': _desk,
  '/termine': PageAccess('einsaetze.lesen', scope: Scope.team),
  '/clients': PageAccess('klienten.lesen', scope: Scope.alle),
  '/budgets': PageAccess(
    'klienten.lesen',
    scope: Scope.alle,
    module: 'abrechnung',
  ),
  '/payers': PageAccess('klienten.lesen', scope: Scope.alle),
  '/employees': PageAccess('mitarbeitende.lesen', scope: Scope.alle),
  '/schedule': PageAccess('dienstplan.lesen'),
  '/utilization': PageAccess('dienstplan.lesen'),
  '/utilization/board': PageAccess('dienstplan.lesen'),
  '/day-review': PageAccess('leistungen.freigeben', scope: Scope.team),
  '/proofs': PageAccess('leistungen.freigeben', scope: Scope.team),
  '/month-release': PageAccess('leistungen.freigeben', scope: Scope.team),
  '/vacation': PageAccess('abwesenheiten.lesen', scope: Scope.team),
  '/invoices': PageAccess('rechnungen.lesen', scope: Scope.alle),
  '/billing-run': PageAccess('rechnungen.erstellen', module: 'abrechnung'),
  '/dunning': PageAccess('mahnungen.lesen'),
  '/travel': PageAccess('fahrten.lesen', scope: Scope.team),
  '/settings': _desk,
  '/settings/changes': PageAccess('aenderungen.lesen'),
  '/settings/modules': PageAccess('module.verwalten'),
  '/settings/roles': PageAccess('rollen.verwalten'),
  '/settings/webhooks': PageAccess('webhooks.verwalten'),
  '/assistant': PageAccess(
    'uebersicht.lesen',
    scope: Scope.team,
    module: 'assistent',
  ),
  // After the desk pages: [homeFor] takes the first one a custom role may open.
  '/chat': PageAccess('chat.nutzen'),
  '/field': PageAccess('einsaetze.durchfuehren'),
  '/field/chat': PageAccess('chat.nutzen', module: 'chat'),
  '/visits': PageAccess('einsaetze.durchfuehren'),
};

/// The overview, else the own visits, else the client's own page; a session
/// with none of these starts on the first page it may open.
String homeFor(Access access) {
  if (access.can('uebersicht.lesen', scope: Scope.team)) return '/dashboard';
  if (access.can('einsaetze.durchfuehren')) return '/field';
  if (access.isClient) return '/betreuung';
  return pageAccess.keys.firstWhere(
    (path) => mayOpen(access, path),
    orElse: () => '/login',
  );
}

bool mayOpen(Access access, String path) {
  final segments = Uri.parse(path).pathSegments;
  if (segments.firstOrNull == 'betreuung') return access.isClient;
  for (var length = segments.length; length > 0; length--) {
    final page = pageAccess['/${segments.take(length).join('/')}'];
    if (page != null) {
      return access.moduleActive(page.module ?? 'kern') &&
          access.can(page.permission, scope: page.scope);
    }
  }
  return true;
}

/// The session's home when [path] is closed to it; null lets it through.
String? redirectFor(Access access, String path) {
  final home = homeFor(access);
  // A shared chat link opens the chat of the app the person works in.
  if (home == '/field' && (path == '/chat' || path.startsWith('/chat/'))) {
    return '/field$path';
  }
  return mayOpen(access, path) ? null : home;
}

// System role defaults for demo sessions and APIs without /roles.

/// `kunde` for the client role, `personal` for the other system roles.
String systemRoleKind(String key) => key == 'kunde' ? 'kunde' : 'personal';

/// The permissions of a system role as the API stores them.
List<String> systemRolePermissions(String key) => switch (key) {
  'buero' => permissionModules.keys.toList(),
  'geschaeftsfuehrung' => [
    for (final p in permissionModules.keys)
      if (!_adminOnlyPermissions.contains(p)) p,
  ],
  'verwaltung' => [
    for (final p in permissionModules.keys)
      if (!_adminOnlyPermissions.contains(p) &&
          !_executivePermissions.contains(p) &&
          p != 'chatnachrichten.loeschen')
        p,
  ],
  _ => _systemRoleGrants[key] ?? const [],
};

const _adminOnlyPermissions = {
  'module.verwalten',
  'rollen.verwalten',
  'webhooks.verwalten',
};

const _executivePermissions = {
  'mandant.verwalten',
  'kilometersaetze.festlegen',
  'kundenpreise.festlegen',
  'buchhaltung.einstellen',
  'mahnwesen.einstellen',
  'datenschutz.verwalten',
};

/// The system role behind each role name of an API that still sends one
/// `role` per login; drop it once every API sends `roles`.
const legacyRoleKeys = {
  'office': 'buero',
  'pdl': 'pdl',
  'teamlead': 'teamleitung',
  'field': 'betreuungskraft',
  'client': 'kunde',
};

const systemRoleNames = {
  'buero': 'Admin',
  'geschaeftsfuehrung': 'Geschäftsführung',
  'verwaltung': 'Verwaltung',
  'pdl': 'Pflegedienstleitung',
  'teamleitung': 'Teamleitung',
  'betreuungskraft': 'Betreuungskraft',
  'kunde': 'Kunde',
};

const _systemRoleGrants = {
  'pdl': [
    'uebersicht.lesen:alle',
    'zugaenge.verwalten',
    'klienten.lesen:alle',
    'klienten.bearbeiten',
    'mitarbeitende.lesen:alle',
    'mitarbeitende.bearbeiten',
    'personalakte.lesen',
    'verguetung.lesen:alle',
    'kataloge.bearbeiten',
    'bankverbindung.lesen',
    'datenschutz.verwalten',
    'aenderungen.lesen',
    'feiertage.lesen',
    'dienstplan.lesen:alle',
    'dienstplan.bearbeiten:alle',
    'einsaetze.lesen:alle',
    'einsaetze.durchfuehren:alle',
    'einsaetze.umplanen:alle',
    'einsaetze.hinweisen:alle',
    'einsaetze.korrigieren:alle',
    'anhaenge.lesen:alle',
    'anhaenge.hochladen:alle',
    'leistungsnachweise.lesen:alle',
    'leistungen.freigeben:alle',
    'arbeitszeit.korrigieren:alle',
    'abwesenheiten.lesen:alle',
    'abwesenheiten.beantragen:alle',
    'abwesenheiten.freigeben:alle',
    'fahrten.lesen:alle',
    'fahrten.korrigieren:alle',
    'kilometersaetze.festlegen',
    'fahrtkostenabrechnungen.lesen:alle',
    'fahrtkostenabrechnungen.erstellen',
    'fahrtkostenabrechnungen.einreichen:alle',
    'fahrtkostenabrechnungen.freigeben:alle',
    'fahrtkostenabrechnungen.exportieren',
    'rechnungen.lesen:alle',
    'rechnungen.erstellen',
    'rechnungen.ausstellen',
    'rechnungen.stornieren',
    'zahlungen.erfassen',
    'mahnungen.lesen',
    'mahnungen.erstellen',
    'buchhaltung.exportieren',
    'kundendokumente.lesen',
    'kundendokumente.hochladen',
    'chat.nutzen',
    'chatraeume.verwalten',
    'chatnachrichten.loeschen',
  ],
  'teamleitung': [
    'uebersicht.lesen:alle',
    'zugaenge.verwalten:team',
    'klienten.lesen:alle',
    'mitarbeitende.lesen:alle',
    'verguetung.lesen:team',
    'feiertage.lesen',
    'dienstplan.lesen:alle',
    'dienstplan.bearbeiten:team',
    'einsaetze.lesen:alle',
    'einsaetze.durchfuehren:team',
    'einsaetze.umplanen:team',
    'einsaetze.hinweisen:team',
    'anhaenge.lesen:team',
    'anhaenge.hochladen:team',
    'leistungen.freigeben:team',
    'arbeitszeit.korrigieren:team',
    'abwesenheiten.lesen:alle',
    'abwesenheiten.beantragen:team',
    'abwesenheiten.freigeben:team',
    'fahrten.lesen:team',
    'fahrten.korrigieren:team',
    'fahrtkostenabrechnungen.lesen:team',
    'fahrtkostenabrechnungen.einreichen:team',
    'fahrtkostenabrechnungen.freigeben:team',
    'chat.nutzen',
    'chatraeume.verwalten',
  ],
  'betreuungskraft': [
    'uebersicht.lesen:eigene',
    'mitarbeitende.lesen:eigene',
    'feiertage.lesen',
    'einsaetze.lesen:eigene',
    'einsaetze.durchfuehren:eigene',
    'anhaenge.lesen:eigene',
    'anhaenge.hochladen:eigene',
    'abwesenheiten.lesen:eigene',
    'abwesenheiten.beantragen:eigene',
    'fahrten.lesen:eigene',
    'fahrtkostenabrechnungen.lesen:eigene',
    'fahrtkostenabrechnungen.einreichen:eigene',
    'chat.nutzen',
  ],
  'kunde': [
    'klienten.lesen:eigene',
    'bankverbindung.lesen',
    'einsaetze.lesen:eigene',
    'leistungsnachweise.lesen:eigene',
    'rechnungen.lesen:eigene',
  ],
};
