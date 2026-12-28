import 'dart:typed_data';

import 'api_mapping.dart' show Json, jsonRows;

/// The kinds the import wizard offers, in the order of the pages.
enum ImportKind { clients, employees, assignments, payers }

extension ImportKindInfo on ImportKind {
  String get key => name;

  String get title => switch (this) {
    ImportKind.clients => 'Kunden',
    ImportKind.employees => 'Mitarbeitende',
    ImportKind.assignments => 'Einsatzserien',
    ImportKind.payers => 'Kostenträger',
  };

  /// The permission the page already needs, plus access management or the
  /// tenant-wide planning scope for the other two kinds (see the API).
  String get permission => switch (this) {
    ImportKind.clients => 'klienten.bearbeiten',
    ImportKind.employees => 'mitarbeitende.bearbeiten',
    ImportKind.assignments => 'dienstplan.bearbeiten',
    ImportKind.payers => 'kataloge.bearbeiten',
  };
}

/// One rejected row with the column header and the German reason.
class ImportIssue {
  const ImportIssue({
    required this.row,
    required this.column,
    required this.reason,
  });

  final int row;
  final String column;
  final String reason;

  factory ImportIssue.fromJson(Json json) => ImportIssue(
    row: (json['row'] as num?)?.toInt() ?? 0,
    column: json['column'] as String? ?? '',
    reason: json['reason'] as String? ?? '',
  );

  @override
  String toString() => 'Zeile $row · $column: $reason';
}

/// One target field the mapping offers.
class ImportFieldInfo {
  const ImportFieldInfo({
    required this.key,
    required this.label,
    required this.required,
  });

  final String key;
  final String label;
  final bool required;

  factory ImportFieldInfo.fromJson(Json json) => ImportFieldInfo(
    key: json['key'] as String? ?? '',
    label: json['label'] as String? ?? '',
    required: json['required'] == true,
  );
}

/// What the preview shows before anything is written.
class ImportPreview {
  const ImportPreview({
    required this.kind,
    required this.fields,
    required this.columns,
    required this.mapping,
    required this.missingFields,
    required this.missingColumns,
    required this.message,
    required this.rows,
    required this.totalRows,
    required this.errorRows,
    required this.errors,
    this.sheets = const [],
    this.sheet = '',
  });

  final String kind;
  final List<ImportFieldInfo> fields;
  final List<String> columns;
  final Map<String, String> mapping;
  final List<String> missingFields;
  final List<String> missingColumns;
  final String message;
  final List<Map<String, String>> rows;
  final int totalRows;
  final int errorRows;
  final List<ImportIssue> errors;

  /// The visible sheets of an Excel workbook and the one that was read; both
  /// are empty for a CSV file.
  final List<String> sheets;
  final String sheet;

  bool get blocked => missingFields.isNotEmpty;

  factory ImportPreview.fromJson(Json json) => ImportPreview(
    kind: json['kind'] as String? ?? '',
    fields: jsonRows(json['fields']).map(ImportFieldInfo.fromJson).toList(),
    columns: jsonStrings(json['columns']),
    mapping: jsonStringMap(json['mapping']),
    missingFields: jsonStrings(json['missingFields']),
    missingColumns: jsonStrings(json['missingColumns']),
    message: json['message'] as String? ?? '',
    rows: jsonRows(json['rows']).map(jsonStringMap).toList(),
    totalRows: (json['totalRows'] as num?)?.toInt() ?? 0,
    errorRows: (json['errorRows'] as num?)?.toInt() ?? 0,
    errors: jsonRows(json['errors']).map(ImportIssue.fromJson).toList(),
    sheets: jsonStrings(json['sheets']),
    sheet: json['sheet'] as String? ?? '',
  );
}

/// The delivery result for one imported login, with a token for manual delivery.
class InvitationLink {
  const InvitationLink({
    required this.name,
    required this.email,
    required this.token,
    this.delivery = const {},
  });

  final String name;
  final String email;
  final String token;
  final Map<String, String> delivery;

  factory InvitationLink.fromJson(Json json) {
    final delivery = json['delivery'] as Json? ?? const {};
    return InvitationLink(
      name: json['name'] as String? ?? '',
      email: json['email'] as String? ?? '',
      token: json['token'] as String? ?? '',
      delivery: {
        for (final MapEntry(:key, :value) in delivery.entries)
          if (value is String) key: value,
      },
    );
  }
}

/// The outcome of one import.
class ImportResult {
  const ImportResult({
    required this.imported,
    required this.accounts,
    required this.errors,
    required this.invitationLinks,
    this.updated = 0,
  });

  final int imported;

  /// How many of the [imported] rows changed an existing entry.
  final int updated;
  final int accounts;
  final List<ImportIssue> errors;
  final List<InvitationLink> invitationLinks;

  factory ImportResult.fromJson(Json json) => ImportResult(
    imported: (json['imported'] as num?)?.toInt() ?? 0,
    updated: (json['updated'] as num?)?.toInt() ?? 0,
    accounts: (json['accounts'] as num?)?.toInt() ?? 0,
    errors: jsonRows(json['errors']).map(ImportIssue.fromJson).toList(),
    invitationLinks: jsonRows(json['invitationLinks'])
        .map(InvitationLink.fromJson)
        .toList(),
  );

  Iterable<InvitationLink> get fallbackLinks =>
      invitationLinks.where((link) => link.token.isNotEmpty);
}

/// A saved column mapping. It holds column headers and target fields only.
class ImportPreset {
  const ImportPreset({
    required this.id,
    required this.kind,
    required this.name,
    required this.mapping,
  });

  final String id;
  final String kind;
  final String name;
  final Map<String, String> mapping;

  factory ImportPreset.fromJson(Json json) => ImportPreset(
    id: json['id'] as String? ?? '',
    kind: json['kind'] as String? ?? '',
    name: json['name'] as String? ?? '',
    mapping: jsonStringMap(json['mapping']),
  );
}

List<String> jsonStrings(Object? raw) =>
    raw is List ? raw.map((value) => '$value').toList() : const <String>[];

Map<String, String> jsonStringMap(Object? raw) => raw is Map
    ? raw.map((key, value) => MapEntry('$key', '$value'))
    : const <String, String>{};

/// What the import wizard needs from the API. [AppState] implements it; tests
/// pass a fake so the wizard runs without a server.
abstract class ImportService {
  Future<ImportPreview> importPreview(
    ImportKind kind, {
    required String fileName,
    required Uint8List bytes,
    Map<String, String> mapping = const {},
    String? presetId,
    String? sheet,
  });

  Future<ImportResult> importRun(
    ImportKind kind, {
    required String fileName,
    required Uint8List bytes,
    required Map<String, String> mapping,
    String? presetId,
    String? sheet,
  });

  Future<List<ImportPreset>> importPresets(ImportKind kind);

  Future<ImportPreset> importSavePreset({
    required ImportKind kind,
    required String name,
    required Map<String, String> mapping,
    bool overwrite = false,
  });

  Future<void> importDeletePreset(String id);
}
