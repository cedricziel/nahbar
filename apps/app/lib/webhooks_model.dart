import 'api_mapping.dart';

DateTime? _timeOf(Object? value) =>
    value is String ? DateTime.parse(value).toLocal() : null;

/// A webhook subscription as the API lists it. The secret is never part of it.
class WebhookSubscription {
  WebhookSubscription.fromJson(Json data)
    : id = data['id'] as String,
      url = data['url'] as String,
      eventTypes = [
        for (final type in data['eventTypes'] as List? ?? const [])
          type as String,
      ],
      active = data['active'] as bool,
      consecutiveFailures = data['consecutiveFailures'] as int? ?? 0;

  final String id;
  final String url;
  final List<String> eventTypes;
  final bool active;

  /// Failures in a row; the API pauses the subscription after 50.
  final int consecutiveFailures;
}

/// The answer to create and rotate: the one time the secret is visible.
class WebhookWithSecret {
  WebhookWithSecret.fromJson(Json data)
    : subscription = WebhookSubscription.fromJson(data),
      secret = data['secret'] as String;

  final WebhookSubscription subscription;
  final String secret;
}

/// One subscribable event type with the API's description.
class WebhookEventType {
  WebhookEventType.fromJson(Json data)
    : type = data['type'] as String,
      description = data['description'] as String;

  final String type;
  final String description;

  /// The entity before the first dot, e.g. `invoice` for `invoice.paid`.
  String get entity => type.split('.').first;
}

/// German names of the entities the API's catalog uses.
const webhookEntityLabels = {
  'absence': 'Abwesenheit',
  'assignment': 'Zuordnung',
  'client': 'Kunde',
  'employee': 'Mitarbeiter:in',
  'invoice': 'Rechnung',
  'payer': 'Kostenträger',
  'schedule': 'Dienstplan',
  'service_type': 'Leistungsart',
  'visit': 'Einsatz',
};

String webhookEntityLabel(String entity) =>
    webhookEntityLabels[entity] ?? entity;

/// Event types per entity, entities sorted by their German name.
List<({String entity, List<WebhookEventType> types})> groupEventTypes(
  Iterable<WebhookEventType> types,
) {
  final byEntity = <String, List<WebhookEventType>>{};
  for (final type in types) {
    byEntity.putIfAbsent(type.entity, () => []).add(type);
  }
  final entities = byEntity.keys.toList()
    ..sort((a, b) => webhookEntityLabel(a).compareTo(webhookEntityLabel(b)));
  return [
    for (final entity in entities)
      (
        entity: entity,
        types: byEntity[entity]!..sort((a, b) => a.type.compareTo(b.type)),
      ),
  ];
}

/// One entry of a subscription's delivery log.
class WebhookDelivery {
  WebhookDelivery.fromJson(Json data)
    : id = data['id'] as String,
      eventType = data['eventType'] as String,
      status = data['status'] as String,
      attempts = data['attempts'] as int,
      lastAttemptAt = _timeOf(data['lastAttemptAt']),
      nextAttemptAt = _timeOf(data['nextAttemptAt']),
      lastStatusCode = data['lastStatusCode'] as int?,
      lastError = data['lastError'] as String? ?? '',
      createdAt = DateTime.parse(data['createdAt'] as String).toLocal();

  final String id;
  final String eventType;

  /// `pending`, `succeeded` or `failed`.
  final String status;
  final int attempts;
  final DateTime? lastAttemptAt;
  final DateTime? nextAttemptAt;
  final int? lastStatusCode;
  final String lastError;
  final DateTime createdAt;

  bool get failed => status == 'failed';
}
