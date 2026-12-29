import 'dart:convert';
import 'dart:typed_data';

import 'package:shared_preferences/shared_preferences.dart';

import 'api_mapping.dart';

enum VisitAction {
  checkIn,
  checkOut,
  attachment,
  statementSignature,
  notes,
  workDayStart,
  workDayEnd,
}

/// How long after the tap a work day change still counts at the server's
/// time. Sent later, it was captured without a network and carries its own.
const _sentOnTheTap = Duration(seconds: 10);

/// A check-in, check-out, attachment, travel statement signature or the start
/// or end of a work day captured on the device and not yet acknowledged by the
/// server. For a [VisitAction.statementSignature], [visitId] is the id of the
/// statement, [clientName] names it and [visitStart] is its month. For a work
/// day [visitId] is its id, a local one until the server gave it its own, and
/// [visitStart] is its start. [key] is the Idempotency-Key: it is minted once,
/// so every retry of the same capture is recognised by the server as a
/// duplicate.
class QueuedMutation {
  QueuedMutation({
    required this.key,
    required this.action,
    required this.visitId,
    required this.clientName,
    required this.visitStart,
    required this.payload,
    required this.queuedAt,
  });

  factory QueuedMutation.fromJson(Json data) => QueuedMutation(
    key: data['key'] as String,
    action: VisitAction.values.byName(data['action'] as String),
    visitId: data['visitId'] as String,
    clientName: data['clientName'] as String,
    visitStart: DateTime.parse(data['visitStart'] as String),
    payload: Json.from(data['payload'] as Map),
    queuedAt: DateTime.parse(data['queuedAt'] as String),
  );

  final String key;
  final VisitAction action;
  final String visitId;
  final String clientName;
  final DateTime visitStart;
  final Json payload;
  final DateTime queuedAt;

  bool get isWorkDay =>
      action == VisitAction.workDayStart || action == VisitAction.workDayEnd;

  /// The time of the capture in local time.
  DateTime get capturedAt =>
      DateTime.parse(payload['timestamp'] as String).toLocal();

  /// The start the carer entered for a day she forgot to start, if any.
  DateTime? get enteredStart =>
      DateTime.tryParse(payload['startedAt'] as String? ?? '')?.toLocal();

  /// The same change for the work day [id], once the server named it.
  QueuedMutation forWorkDay(String id) => QueuedMutation(
    key: key,
    action: action,
    visitId: id,
    clientName: clientName,
    visitStart: visitStart,
    payload: payload,
    queuedAt: queuedAt,
  );

  String get path => switch (action) {
    VisitAction.checkIn => '/visits/$visitId/checkin',
    VisitAction.checkOut => '/visits/$visitId/checkout',
    VisitAction.attachment => '/visits/$visitId/attachments',
    VisitAction.statementSignature => '/travel-statements/$visitId/sign',
    VisitAction.notes => '/visits/$visitId/notes',
    VisitAction.workDayStart => '/work-days/start',
    VisitAction.workDayEnd => '/work-days/$visitId/end',
  };

  /// The notes are a replacement of one field, so they go out as PUT.
  String get method => action == VisitAction.notes ? 'PUT' : 'POST';

  /// What goes over the wire. The notes endpoint takes the text alone; the
  /// timestamp stays on the device for the overlay and the conflict list.
  Json get body =>
      action == VisitAction.notes ? {'notes': payload['notes']} : payload;

  /// What goes over the wire for a work day at [now]. The server only takes a
  /// tap of the same day, so a start sent on a later day goes out as one
  /// entered afterwards.
  Json workDayBody(DateTime now) {
    final late = now.difference(capturedAt) > _sentOnTheTap;
    if (action == VisitAction.workDayEnd) {
      return {if (late) 'timestamp': payload['timestamp']};
    }
    final sameDay = apiDate(capturedAt) == apiDate(now);
    return {
      'startOrt': payload['startOrt'],
      if (enteredStart != null)
        'startedAt': payload['startedAt']
      else if (!sameDay)
        'startedAt': payload['timestamp']
      else if (late)
        'timestamp': payload['timestamp'],
    };
  }

  String get actionLabel => switch (action) {
    VisitAction.checkIn => 'Einsatz starten',
    VisitAction.checkOut => 'Einsatz abschließen',
    VisitAction.attachment =>
      payload['kind'] == 'voice' ? 'Sprachmemo senden' : 'Foto senden',
    VisitAction.statementSignature => 'Unterschrift senden',
    VisitAction.notes => 'Besonderheit senden',
    VisitAction.workDayStart => 'Arbeitstag starten',
    VisitAction.workDayEnd => 'Arbeitstag beenden',
  };

  Json toJson() => {
    'key': key,
    'action': action.name,
    'visitId': visitId,
    'clientName': clientName,
    'visitStart': visitStart.toUtc().toIso8601String(),
    'payload': payload,
    'queuedAt': queuedAt.toUtc().toIso8601String(),
  };
}

/// A queued change the server refused. It is no longer retried; the user
/// decides what to do with it.
class SyncConflict {
  SyncConflict({
    required this.mutation,
    required this.reason,
    required this.message,
    required this.detectedAt,
  });

  factory SyncConflict.fromJson(Json data) => SyncConflict(
    mutation: QueuedMutation.fromJson(Json.from(data['mutation'] as Map)),
    reason: data['reason'] as String,
    message: data['message'] as String,
    detectedAt: DateTime.parse(data['detectedAt'] as String),
  );

  final QueuedMutation mutation;

  /// Stable code from the API (`invoiced`, `cancelled`, `reassigned`, `locked`, …) or
  /// `rejected` for any other refusal.
  final String reason;
  final String message;
  final DateTime detectedAt;

  String get reasonLabel => switch (reason) {
    'invoiced' => 'Der Einsatz wurde inzwischen abgerechnet.',
    'cancelled' => 'Der Einsatz wurde inzwischen abgesagt.',
    'missed' => 'Der Einsatz wurde als nicht stattgefunden markiert.',
    'completed' => 'Der Einsatz ist bereits abgeschlossen.',
    'reassigned' =>
      'Der Einsatz wurde einer Kollegin oder einem Kollegen übergeben.',
    'not_started' => 'Der Einsatz wurde noch nicht gestartet.',
    'reviewed' => 'Der Einsatz ist bereits geprüft.',
    'locked' => 'Der Monat wurde inzwischen zur Abrechnung freigegeben.',
    'statement_signed' => 'Die Abrechnung ist schon unterschrieben.',
    'statement_not_approved' => 'Die Abrechnung ist nicht (mehr) genehmigt und kann nicht unterschrieben werden.',
    'limit' => 'Zu diesem Einsatz sind höchstens 20 Anhänge möglich.',
    _ => message,
  };

  Json toJson() => {
    'mutation': mutation.toJson(),
    'reason': reason,
    'message': message,
    'detectedAt': detectedAt.toUtc().toIso8601String(),
  };
}

/// The queue and the conflict list of one user, kept in the browser's or
/// device's local storage so they survive a restart. Storage that is missing or
/// damaged (private browsing, a corrupt entry) degrades to an in-memory queue
/// instead of blocking sign-in.
class OfflineStore {
  static String _key(String userId) => 'nahbar.offline.$userId';

  Future<({List<QueuedMutation> queue, List<SyncConflict> conflicts})> load(
    String userId,
  ) async {
    try {
      final raw = (await SharedPreferences.getInstance()).getString(
        _key(userId),
      );
      if (raw != null) {
        final data = jsonDecode(raw) as Map;
        return (
          queue: jsonRows(data['queue']).map(QueuedMutation.fromJson).toList(),
          conflicts: jsonRows(data['conflicts'])
              .map(SyncConflict.fromJson)
              .toList(),
        );
      }
    } on Object {
      // Fall through to an empty state.
    }
    return (queue: <QueuedMutation>[], conflicts: <SyncConflict>[]);
  }

  static String _fileKey(String userId, String key) =>
      '${_key(userId)}.file.$key';

  /// Keeps the content of a queued attachment next to the queue. Returns false
  /// when the device refuses it (storage full), so the caller can say so
  /// instead of losing the capture silently.
  Future<bool> saveFile(String userId, String key, Uint8List bytes) async {
    try {
      return await (await SharedPreferences.getInstance()).setString(
        _fileKey(userId, key),
        base64Encode(bytes),
      );
    } on Object {
      return false;
    }
  }

  Future<Uint8List?> loadFile(String userId, String key) async {
    try {
      final raw = (await SharedPreferences.getInstance()).getString(
        _fileKey(userId, key),
      );
      return raw == null ? null : base64Decode(raw);
    } on Object {
      return null;
    }
  }

  Future<void> deleteFile(String userId, String key) async {
    try {
      await (await SharedPreferences.getInstance()).remove(
        _fileKey(userId, key),
      );
    } on Object {
      // A leftover file is harmless; it is never sent again.
    }
  }

  static String _chatKey(String userId) => '${_key(userId)}.chat';

  /// The chat messages of [userId] that have not reached the server.
  Future<String?> loadChat(String userId) async {
    try {
      return (await SharedPreferences.getInstance()).getString(
        _chatKey(userId),
      );
    } on Object {
      return null;
    }
  }

  /// False when the device refuses it (storage full); the messages then stay
  /// in memory only, and the next change tries again.
  Future<bool> saveChat(String userId, String json) async {
    try {
      return await (await SharedPreferences.getInstance()).setString(
        _chatKey(userId),
        json,
      );
    } on Object {
      return false;
    }
  }

  /// How many chat messages of [userId] are kept.
  Future<int> countChat(String userId) async {
    try {
      return (jsonDecode(await loadChat(userId) ?? '[]') as List).length;
    } on Object {
      return 0;
    }
  }

  /// Drops the queue, the conflicts, the waiting chat messages and every kept
  /// file of [userId].
  Future<void> clear(String userId) async {
    try {
      final prefs = await SharedPreferences.getInstance();
      final queue = _key(userId);
      for (final key in prefs.getKeys()) {
        if (key == queue ||
            key == _chatKey(userId) ||
            key.startsWith(_fileKey(userId, ''))) {
          await prefs.remove(key);
        }
      }
    } on Object {
      // Storage that cannot be read holds nothing to remove.
    }
  }

  Future<void> save(
    String userId,
    List<QueuedMutation> queue,
    List<SyncConflict> conflicts,
  ) async {
    try {
      await (await SharedPreferences.getInstance()).setString(
        _key(userId),
        jsonEncode({
          'queue': queue.map((m) => m.toJson()).toList(),
          'conflicts': conflicts.map((c) => c.toJson()).toList(),
        }),
      );
    } on Object {
      // The change stays in memory; the next save tries again.
    }
  }
}
