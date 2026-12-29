import 'dart:convert';

import 'access.dart' show systemRoleNames;
import 'api_mapping.dart';
import 'models.dart';

/// German names of the entities the change history records, plus the ones
/// business events refer to.
const _entityLabels = {
  'absence': 'Abwesenheit',
  'api_key': 'API-Schlüssel',
  'assignment': 'Auftrag',
  'budget_adjustment': 'Budgetkorrektur',
  'budget_rate': 'Budgetsatz',
  'client': 'Kunde',
  'client_addon_price': 'Abweichende Vereinbarung',
  'client_care_level': 'Pflegegrad',
  'client_document': 'Kundendokument',
  'client_photo': 'Kundenfoto',
  'datev_settings': 'DATEV-Einstellungen',
  'dunning_entry': 'Mahnung',
  'dunning_fees': 'Mahngebühren',
  'employee': 'Mitarbeiter:in',
  'invoice': 'Rechnung',
  'invoice_line': 'Rechnungsposition',
  'import_presets': 'Import-Preset',
  'invoice_payment': 'Zahlung',
  'mileage_rate': 'Kilometersatz',
  'payer': 'Kostenträger',
  'pending_action': 'Assistentenaktion',
  'retention_settings': 'Aufbewahrungsfristen',
  'client_number_settings': 'Kundennummern',
  'schedule': 'Dienstplan',
  'service_price_version': 'Leistungspreis',
  'service_type': 'Leistungsart',
  'tenant': 'Mandant',
  'tool': 'Assistentenwerkzeug',
  'travel_statement': 'Fahrtkostenabrechnung',
  'trip': 'Fahrt',
  'user': 'Zugang',
  'visit': 'Einsatz',
  'visit_attachment': 'Anhang',
  'webhook_subscription': 'Webhook',
};

/// The entities offered in the page's filter, in the order of their German names.
final changeEntityOptions = Map.fromEntries(
  _entityLabels.entries.toList()..sort((a, b) => a.value.compareTo(b.value)),
);

String entityLabel(String entity) => _entityLabels[entity] ?? entity;

const changeOpLabels = {
  'create': 'Anlage',
  'update': 'Änderung',
  'delete': 'Löschung',
};

const _verbs = {
  'create': 'angelegt',
  'update': 'geändert',
  'delete': 'gelöscht',
  'set': 'festgelegt',
  'export': 'exportiert',
};

const changeChannelLabels = {
  'app': 'App',
  'api': 'API',
  'mcp': 'MCP',
  'assistant': 'Assistent',
  'system': 'System',
  'public': 'Öffentlich',
};

String channelLabel(String channel) => changeChannelLabels[channel] ?? channel;

/// Business events whose name is a sentence of its own. A key `action/entity`
/// wins over a key `action`.
const _eventTitles = {
  'issue': 'Rechnung gestellt',
  'pay': 'Zahlung erfasst',
  'cut/invoice': 'Kürzung erfasst',
  'delete_payment': 'Buchung gelöscht',
  'cancel/invoice': 'Rechnung storniert',
  'generate/invoice': 'Rechnung erstellt',
  'generate/travel_statement': 'Fahrtkostenabrechnung erstellt',
  'dunning': 'Mahnung erstellt',
  'checkin': 'Einsatz eingecheckt',
  'checkout': 'Einsatz ausgecheckt',
  'assignment_defaults': 'Abtretung voreingestellt',
  'update_visit_hint': 'Besonderheit vom Büro bearbeitet',
  'update_visit_notes': 'Besonderheit der Betreuungskraft bearbeitet',
  'approve/absence': 'Abwesenheit genehmigt',
  'approve/travel_statement': 'Fahrtkostenabrechnung genehmigt',
  'reject/absence': 'Abwesenheit abgelehnt',
  'reject/travel_statement': 'Fahrtkostenabrechnung abgelehnt',
  'publish': 'Dienstplan veröffentlicht',
  'split': 'Auftrag geteilt',
  'correct': 'Fahrt korrigiert',
  'discard': 'Fahrt verworfen',
  'attachment_add': 'Anhang hinzugefügt',
  'document_add': 'Kundendokument hinzugefügt',
  'photo_set': 'Kundenfoto gespeichert',
  'photo_remove': 'Kundenfoto entfernt',
  'change_password': 'Passwort geändert',
  'issue_link': 'Zugangslink erstellt',
  'rotate_secret': 'Webhook-Geheimnis erneuert',
  'end_planning_at_contract_end': 'Planung zum Vertragsende beendet',
  'end_planning_at_exit': 'Planung zum Austritt beendet',
  'import/client': 'Import Kunden',
  'import/employee': 'Import Mitarbeitende',
  'import/assignment': 'Import Serien',
  'assistant.propose': 'Assistent schlägt eine Aktion vor',
  'assistant.confirm': 'Assistentenaktion bestätigt',
  'assistant.tool': 'Assistent ruft ein Werkzeug auf',
  'assistant.tool.error': 'Werkzeug des Assistenten fehlgeschlagen',
};

String _eventTitle(String action, String entity) {
  final known = _eventTitles['$action/$entity'] ?? _eventTitles[action];
  if (known != null) return known;
  return '${entityLabel(entity)} ${_verbs[action] ?? action}';
}

/// German names of table columns, shared by every entity that has them.
/// Columns missing here show their technical name.
const _fieldLabels = {
  'account_holder': 'Kontoinhaber',
  'active': 'Aktiv',
  'actual_end': 'Tatsächliches Ende',
  'actual_start': 'Tatsächlicher Beginn',
  'amount_cents': 'Betrag',
  'anonymized_at': 'Anonymisiert am',
  'archived_at': 'Archiviert am',
  'assignment_default_entlastung': 'Voreinstellung Abtretung § 45b',
  'assignment_default_verhinderung':
      'Voreinstellung Abtretung Verhinderungspflege',
  'assignment_entlastung': 'Abtretung § 45b bei Unterschrift',
  'assignment_id': 'Auftrag',
  'assignment_signed': 'Abtretung unterschrieben',
  'assignment_valid_from': 'Abtretung gültig ab',
  'assignment_valid_until': 'Abtretung gültig bis',
  'assignment_verhinderung': 'Abtretung Verhinderungspflege bei Unterschrift',
  'bank_name': 'Bank',
  'bic': 'BIC',
  'billing_mode': 'Abrechnungsart',
  'billing_record_retention_years': 'Aufbewahrung Abrechnung (Jahre)',
  'birth_date': 'Geburtsdatum',
  'budget_cents': 'Budget',
  'cancels_invoice_id': 'Storniert Rechnung',
  'care_hints': 'Besonderheiten des Kunden',
  'care_level': 'Pflegegrad',
  'care_level_since': 'Pflegegrad seit',
  'care_record_retention_years': 'Aufbewahrung Pflegedokumentation (Jahre)',
  'category': 'Kategorie',
  'changed': 'Geändert seit Veröffentlichung',
  'city': 'Ort',
  'client_id': 'Kunde',
  'client_number': 'Kundennummer',
  'client_number_digits': 'Kundennummer: Stellen',
  'client_number_prefix': 'Kundennummer: Vorsatz',
  'client_number_start': 'Kundennummer: nächste Zahl',
  'code': 'Kürzel',
  'contacts': 'Kontaktpersonen',
  'created_at': 'Angelegt am',
  'datev_client_number': 'DATEV-Mandantennummer',
  'datev_consultant_number': 'DATEV-Beraternummer',
  'datev_debtor_account': 'DATEV-Debitorenkonto',
  'datev_revenue_account': 'DATEV-Erlöskonto',
  'description': 'Beschreibung',
  'distance_km': 'Entfernung (km)',
  'due_date': 'Fällig am',
  'dunning_fee1_cents': 'Mahngebühr Stufe 1',
  'dunning_fee2_cents': 'Mahngebühr Stufe 2',
  'dunning_fee3_cents': 'Mahngebühr Stufe 3',
  'email': 'E-Mail',
  'employee_id': 'Mitarbeiter:in',
  'employment_type': 'Beschäftigungsart',
  'end_date': 'Ende',
  'exit_date': 'Austrittsdatum',
  'first_name': 'Vorname',
  'home_address': 'Wohnanschrift',
  'iban': 'IBAN',
  'identifier': 'Kennung',
  'ik_number': 'IK-Nummer',
  'insurance_number': 'Versichertennummer',
  'invoice_footer': 'Rechnungsfuß',
  'invoice_id': 'Rechnung',
  'issued_at': 'Rechnung gestellt am',
  'last_name': 'Nachname',
  'leg': 'Teilstrecke',
  'level': 'Stufe',
  'line_no': 'Position',
  'location': 'Standort',
  'logo_url': 'Logo',
  'name': 'Name',
  'notes': 'Notizen',
  'number': 'Nummer',
  'original_employee_id': 'Ursprüngliche Mitarbeiter:in',
  'paid_at': 'Bezahlt am',
  'password_changed_at': 'Passwort geändert am',
  'payer_id': 'Kostenträger',
  'period_end': 'Zeitraum bis',
  'period_start': 'Zeitraum ab',
  'phone': 'Telefon',
  'planned_end': 'Geplantes Ende',
  'planned_start': 'Geplanter Beginn',
  'price_cents': 'Preis',
  'published_at': 'Veröffentlicht am',
  'qualifications': 'Qualifikationen',
  'quantity_minutes': 'Dauer (Minuten)',
  'rate_cents': 'Satz',
  'rescheduled_from': 'Verschoben von',
  'role': 'Rolle',
  'service_type_id': 'Leistungsart',
  'slug': 'Kürzel',
  'start_date': 'Beginn',
  'start_time': 'Beginn (Uhrzeit)',
  'status': 'Status',
  'street': 'Straße',
  'subtotal_cents': 'Zwischensumme',
  'tax_id': 'Steuernummer',
  'team': 'Team',
  'team_hint': 'Besonderheit vom Büro',
  'team_hint_at': 'Besonderheit vom Büro, Zeitpunkt',
  'team_hint_by': 'Besonderheit vom Büro, Autor',
  'total_cents': 'Gesamtbetrag',
  'type': 'Art',
  'unit': 'Einheit',
  'unit_price_cents': 'Einzelpreis',
  'valid_from': 'Gültig ab',
  'valid_to': 'Gültig bis',
  'vacation_carryover': 'Resturlaub Vorjahr',
  'vacation_days': 'Urlaubstage',
  'verhinderung_budget_cents': 'Budget Verhinderungspflege',
  'voice_note_url': 'Sprachmemo',
  'weekday': 'Wochentag',
  'weekly_hours': 'Wochenstunden',
  'end_time': 'Ende (Uhrzeit)',
  'zip': 'Postleitzahl',
};

/// Fields that read differently on one kind of record: the generic `notes` of
/// clients and series are plain notes, on a visit they are the Besonderheit of
/// the carer.
const _entityFieldLabels = {
  'tenant': {
    'payment_term_days': 'Zahlungsziel Privat (Tage)',
    'payment_term_payer_days': 'Zahlungsziel Kostenträger (Tage)',
  },
  'payer': {
    'contacts': 'Ansprechpartner',
    'payment_term_days': 'Zahlungsziel (Tage)',
    'entlastung_payment': 'Entlastungsbetrag, Zahlung',
    'entlastung_recipient_id': 'Entlastungsbetrag, Stelle',
    'entlastung_dispatch': 'Entlastungsbetrag, Versandweg',
    'verhinderung_payment': 'Verhinderungspflege, Zahlung',
    'verhinderung_recipient_id': 'Verhinderungspflege, Stelle',
    'verhinderung_dispatch': 'Verhinderungspflege, Versandweg',
    'umwandlung_payment': 'Umwandlungsanspruch, Zahlung',
    'umwandlung_recipient_id': 'Umwandlungsanspruch, Stelle',
    'umwandlung_dispatch': 'Umwandlungsanspruch, Versandweg',
  },
  'visit': {
    'notes': 'Besonderheit der Betreuungskraft',
    'notes_at': 'Besonderheit der Betreuungskraft, Zeitpunkt',
    'notes_by': 'Besonderheit der Betreuungskraft, Autor',
  },
};

String fieldLabel(String field, {String entity = ''}) =>
    _entityFieldLabels[entity]?[field] ?? _fieldLabels[field] ?? field;

DateTime _time(Object? value) => DateTime.parse(value as String).toLocal();

String? _text(Object? value) =>
    value is String && value.isNotEmpty ? value : null;

/// "Anna Muster · App · 02.12.2026, 09:15".
String bylineOf(String actor, String channel, DateTime at) =>
    '$actor · ${channelLabel(channel)} · ${dateTimeDe(at)}';

/// Shown when the API has no name for a person, e.g. after a deletion.
const unknownPerson = 'Unbekannte Person';

/// One recorded change of a data row: who changed which fields of which
/// record, and as which version of it.
class ChangeEntry {
  ChangeEntry.fromJson(Json data)
    : at = _time(data['at']),
      op = data['op'] as String,
      entity = data['entity'] as String,
      entityId = data['entityId'] as String,
      version = (data['version'] as num).toInt(),
      changedFields = [
        for (final field in data['changedFields'] as List? ?? const [])
          field as String,
      ],
      actor = _actor(data),
      channel = data['channel'] as String? ?? 'system';

  final DateTime at;

  /// `create`, `update` or `delete`.
  final String op;
  final String entity;
  final String entityId;
  final int version;
  final List<String> changedFields;

  /// The person, else the API key, else the system itself.
  final String actor;
  final String channel;

  String get byline => bylineOf(actor, channel, at);

  /// "Kunde geändert".
  String get title => _eventTitle(op, entity);

  /// The fields an update changed, by their German names. A creation or
  /// deletion touches every column, so it names none.
  String? get fieldsLabel => op == 'update' && changedFields.isNotEmpty
      ? changedFields
            .map((field) => fieldLabel(field, entity: entity))
            .join(', ')
      : null;
}

String _actor(Json data) =>
    _text(data['actorName']) ??
    (data['apiKeyId'] != null ? 'API-Schlüssel' : 'System');

/// An entry of the change log: a business event or a data change of its own.
sealed class ChangeLogItem {
  const ChangeLogItem();
}

/// A data change that no business event explains, e.g. one made by a job.
class ChangeLogStandalone extends ChangeLogItem {
  const ChangeLogStandalone(this.change);
  final ChangeEntry change;
}

/// A business event with the row changes its transaction made.
class ChangeEvent extends ChangeLogItem {
  ChangeEvent.fromJson(Json data)
    : at = _time(data['at']),
      action = data['action'] as String,
      entity = data['entity'] as String,
      actor = _actor(data),
      channel = data['channel'] as String? ?? 'system',
      reason = switch (data['after']) {
        {'reason': final String reason} when reason.isNotEmpty => reason,
        _ => null,
      },
      changes = [
        for (final row in jsonRows(data['changes'])) ChangeEntry.fromJson(row),
      ],
      changesTotal = (data['changesTotal'] as num?)?.toInt() ?? 0;

  final DateTime at;
  final String action;
  final String entity;

  /// The person, else the API key, else the system itself.
  final String actor;

  /// Absent for events written before the log recorded channels.
  final String channel;

  /// Why the action happened, when it was rejected or discarded.
  final String? reason;

  /// The row changes shown under the event; the API caps them.
  final List<ChangeEntry> changes;
  final int changesTotal;

  String get title => _eventTitle(action, entity);
  String get byline => bylineOf(actor, channel, at);
  int get hiddenChanges => changesTotal - changes.length;
}

/// One page of the log and where the next one starts.
class ChangeFeed {
  ChangeFeed.fromJson(Json data)
    : items = [
        for (final row in jsonRows(data['items']))
          switch (row['kind']) {
            'event' => ChangeEvent.fromJson(row),
            _ => ChangeLogStandalone(ChangeEntry.fromJson(row)),
          },
      ],
      nextCursor = data['nextCursor'] as String?;

  final List<ChangeLogItem> items;
  final String? nextCursor;
}

/// The filters of the change log; empty text and null mean "all".
class ChangeFilter {
  const ChangeFilter({
    this.from,
    this.to,
    this.entity = '',
    this.actorUserId = '',
    this.op = '',
    this.channel = '',
  });

  final DateTime? from;
  final DateTime? to;
  final String entity;
  final String actorUserId;
  final String op;
  final String channel;

  ChangeFilter copyWith({
    DateTime? Function()? from,
    DateTime? Function()? to,
    String? entity,
    String? actorUserId,
    String? op,
    String? channel,
  }) => ChangeFilter(
    from: from != null ? from() : this.from,
    to: to != null ? to() : this.to,
    entity: entity ?? this.entity,
    actorUserId: actorUserId ?? this.actorUserId,
    op: op ?? this.op,
    channel: channel ?? this.channel,
  );

  bool get isEmpty =>
      from == null &&
      to == null &&
      entity.isEmpty &&
      actorUserId.isEmpty &&
      op.isEmpty &&
      channel.isEmpty;

  Json toQuery() => {
    if (from != null) 'from': apiDate(from!),
    if (to != null) 'to': apiDate(to!),
    if (entity.isNotEmpty) 'entity': entity,
    if (actorUserId.isNotEmpty) 'actorUserId': actorUserId,
    if (op.isNotEmpty) 'op': op,
    if (channel.isNotEmpty) 'channel': channel,
  };
}

/// A person who opened a record, with how often and when last.
class Viewer {
  Viewer.fromJson(Json data)
    : name = _text(data['name']) ?? unknownPerson,
      count = (data['count'] as num).toInt(),
      lastAt = _time(data['lastAt']);

  final String name;
  final int count;
  final DateTime lastAt;

  /// "3 Zugriffe · zuletzt 04.12.2026, 10:00".
  String get summary =>
      '${count == 1 ? '1 Zugriff' : '$count Zugriffe'} · zuletzt ${dateTimeDe(lastAt)}';
}

/// The versions of one record, newest first, and who looked at the record.
class EntityHistory {
  EntityHistory.fromJson(Json data)
    : complete = data['complete'] == true,
      since = data['since'] is String ? _time(data['since']) : null,
      versions = [
        for (final row in jsonRows(data['versions'])) ChangeEntry.fromJson(row),
      ],
      viewedBy = [
        for (final row in jsonRows(data['viewedBy'])) Viewer.fromJson(row),
      ];

  /// False when the record is older than the capture, so the first version is
  /// not its creation.
  final bool complete;

  /// When the history begins.
  final DateTime? since;
  final List<ChangeEntry> versions;

  /// Most recent viewer first; empty from a server that does not list them.
  final List<Viewer> viewedBy;
}

/// One field that a version changed.
class FieldDifference {
  const FieldDifference(
    this.field,
    this.before,
    this.after, {
    this.entity = '',
  });
  final String field;
  final String entity;
  final Object? before;
  final Object? after;

  String get label => fieldLabel(field, entity: entity);
}

/// Columns that identify the row and never say anything about a change.
const _technicalFields = {'id', 'tenant_id'};

/// A version with the record's state before and after it.
class VersionDetail {
  VersionDetail.fromJson(Json data)
    : entry = ChangeEntry.fromJson(data),
      _state = data['state'] as Json?,
      _previousState = data['previousState'] as Json?;

  final ChangeEntry entry;
  final Json? _state;
  final Json? _previousState;

  /// The fields this version changed, against the version before it. An update
  /// lists the fields it changed; a creation and a deletion list the values
  /// that were set or removed.
  List<FieldDifference> get differences {
    final fields = entry.op == 'update'
        ? entry.changedFields
        : entry.changedFields.where(
            (field) => (_state ?? _previousState)?[field] != null,
          );
    return [
      for (final field in fields)
        if (!_technicalFields.contains(field))
          FieldDifference(
            field,
            _previousState?[field],
            _state?[field],
            entity: entry.entity,
          ),
    ];
  }
}

final _timestamp = RegExp(r'^\d{4}-\d{2}-\d{2}T');
final _day = RegExp(r'^\d{4}-\d{2}-\d{2}$');

/// A recorded value as a reader expects it: German dates, euros for amounts in
/// cents, "Ja" and "Nein", and a dash for nothing.
String formatChangeValue(String field, Object? value) => switch (value) {
  null => '–',
  true => 'Ja',
  false => 'Nein',
  num() when field.endsWith('_cents') => euro(value.round(), precise: true),
  String() when value.isEmpty => '–',
  String() when _timestamp.hasMatch(value) => dateTimeDe(
    DateTime.parse(value).toLocal(),
  ),
  String() when _day.hasMatch(value) => dateDe(DateTime.parse(value)),
  String() => value,
  List() || Map() => jsonEncode(value),
  _ => '$value',
};

/// The statuses the access log can be filtered by.
const accessStatusLabels = {
  '200': '200 Erfolgreich',
  '201': '201 Angelegt',
  '204': '204 Ohne Inhalt',
  '400': '400 Ungültig',
  '401': '401 Nicht angemeldet',
  '403': '403 Verboten',
  '404': '404 Nicht gefunden',
  '409': '409 Konflikt',
  '422': '422 Nicht verarbeitbar',
  '429': '429 Zu viele Anfragen',
  '500': '500 Serverfehler',
  '504': '504 Zeitüberschreitung',
};

/// One request or tool call in the access log.
class AccessEntry {
  AccessEntry.fromJson(Json data)
    : at = _time(data['at']),
      who = _accessor(data),
      role = _text(data['role']),
      channel = data['channel'] as String? ?? 'system',
      method = data['method'] as String,
      route = data['route'] as String,
      tool = _text(data['tool']),
      status = (data['status'] as num).toInt(),
      entityIds = [
        for (final id in data['entityIds'] as List? ?? const []) id as String,
      ],
      clientIp = _text(data['clientIp']);

  final DateTime at;

  /// The person, else the API key, else "Nicht angemeldet".
  final String who;

  /// Key of the role the caller acted in.
  final String? role;
  final String channel;
  final String method;

  /// The route pattern, never the raw path.
  final String route;
  final String? tool;
  final int status;
  final List<String> entityIds;
  final String? clientIp;

  /// A person with several roles has them comma-separated, own roles show
  /// their key.
  String get roleLabel => [
    for (final key in (role ?? '').split(',').where((key) => key.isNotEmpty))
      systemRoleNames[key] ?? key,
  ].join(', ');

  /// "GET /api/v1/clients/{id}".
  String get request => '$method $route';

  bool get failed => status >= 400;

  /// "Datensatz 11111111…": the first id, and how many more were named.
  String? get recordsLabel => entityIds.isEmpty
      ? null
      : 'Datensatz ${entityIds.first.substring(0, 8)}…'
            '${entityIds.length > 1 ? ' (+${entityIds.length - 1})' : ''}';
}

/// A key acts as its owner, so a key's entry names both; a login without a
/// key names the person.
String _accessor(Json data) {
  final person = switch (data) {
    {'userId': != null} => _text(data['userName']) ?? unknownPerson,
    _ => null,
  };
  if (data['apiKeyId'] == null) return person ?? 'Nicht angemeldet';
  final key = _text(data['apiKeyName']) ?? 'API-Schlüssel';
  return person == null ? key : '$key ($person)';
}

/// One page of the access log and where the next one starts.
class AccessFeed {
  AccessFeed.fromJson(Json data)
    : items = [
        for (final row in jsonRows(data['items'])) AccessEntry.fromJson(row),
      ],
      nextCursor = data['nextCursor'] as String?;

  final List<AccessEntry> items;
  final String? nextCursor;
}

final _uuid = RegExp(
  r'^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$',
  caseSensitive: false,
);

bool isUuid(String text) => _uuid.hasMatch(text);

/// The filters of the access log; empty text and null mean "all".
class AccessFilter {
  const AccessFilter({
    this.from,
    this.to,
    this.userId = '',
    this.status = '',
    this.route = '',
    this.entityId = '',
    this.entity = '',
  });

  final DateTime? from;
  final DateTime? to;
  final String userId;
  final String status;
  final String route;
  final String entityId;

  /// What the entries are filed under, such as `personnel_sheet` for the
  /// exports of personnel sheets; set by links, not by the filter bar.
  final String entity;

  AccessFilter copyWith({
    DateTime? Function()? from,
    DateTime? Function()? to,
    String? userId,
    String? status,
    String? route,
    String? entityId,
    String? entity,
  }) => AccessFilter(
    from: from != null ? from() : this.from,
    to: to != null ? to() : this.to,
    userId: userId ?? this.userId,
    status: status ?? this.status,
    route: route ?? this.route,
    entityId: entityId ?? this.entityId,
    entity: entity ?? this.entity,
  );

  bool get isEmpty =>
      from == null &&
      to == null &&
      userId.isEmpty &&
      status.isEmpty &&
      route.isEmpty &&
      entityId.isEmpty &&
      entity.isEmpty;

  Json toQuery() => {
    if (from != null) 'from': apiDate(from!),
    if (to != null) 'to': apiDate(to!),
    if (userId.isNotEmpty) 'userId': userId,
    if (status.isNotEmpty) 'status': status,
    if (route.isNotEmpty) 'route': route,
    if (entityId.isNotEmpty) 'entityId': entityId,
    if (entity.isNotEmpty) 'entity': entity,
  };
}
