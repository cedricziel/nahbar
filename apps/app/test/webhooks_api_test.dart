import 'package:dio/dio.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/webhooks_model.dart';

import 'support/fake_api.dart';

const _hook = {
  'id': 'w1',
  'url': 'https://example.org/hook',
  'eventTypes': ['invoice.paid'],
  'active': true,
  'consecutiveFailures': 3,
  'createdAt': '2026-12-01T09:00:00Z',
  'updatedAt': '2026-12-01T09:00:00Z',
};

void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));

  test('the API client talks to the webhook routes of the API', () async {
    final api = FakeApi((RequestOptions request) {
      return switch ('${request.method} ${request.uri.path}') {
        'GET /api/v1/webhooks' => {
          'items': [_hook],
          'total': 1,
        },
        'GET /api/v1/webhooks/w1' => _hook,
        'GET /api/v1/webhooks/event-types' => {
          'items': [
            {'type': 'invoice.paid', 'description': 'Bezahlt.'},
          ],
        },
        'POST /api/v1/webhooks' => {..._hook, 'secret': 'whsec_abc'},
        'PATCH /api/v1/webhooks/w1' => {..._hook, 'active': false},
        'POST /api/v1/webhooks/w1/rotate-secret' => {
          ..._hook,
          'secret': 'whsec_neu',
        },
        'GET /api/v1/webhooks/w1/deliveries' => {
          'items': [
            {
              'id': 'd1',
              'subscriptionId': 'w1',
              'eventType': 'invoice.paid',
              'status': 'failed',
              'attempts': 8,
              'nextAttemptAt': null,
              'lastAttemptAt': '2026-12-02T10:00:00Z',
              'lastStatusCode': 503,
              'lastResponse': '',
              'lastError': '',
              'createdAt': '2026-12-02T09:00:00Z',
            },
          ],
          'total': 1,
        },
        'POST /api/v1/webhooks/w1/deliveries/d1/retry' => {
          'id': 'd1',
          'eventType': 'invoice.paid',
          'status': 'pending',
          'attempts': 0,
          'lastStatusCode': 503,
          'createdAt': '2026-12-02T09:00:00Z',
        },
        _ => throw StateError('unexpected ${request.method} ${request.path}'),
      };
    });
    final state = api.state();

    final hooks = await state.getWebhooks();
    expect(hooks.single.eventTypes, ['invoice.paid']);
    expect(hooks.single.consecutiveFailures, 3);
    expect((await state.getWebhook('w1')).url, 'https://example.org/hook');
    expect((await state.getWebhookEventTypes()).single.entity, 'invoice');

    final created = await state.createWebhook('https://example.org/hook', [
      'invoice.paid',
    ]);
    expect(created.secret, 'whsec_abc');
    expect(created.subscription.id, 'w1');
    expect((await state.updateWebhook('w1', active: false)).active, isFalse);
    expect((await state.rotateWebhookSecret('w1')).secret, 'whsec_neu');

    final delivery = (await state.getWebhookDeliveries('w1')).single;
    expect(delivery.failed, isTrue);
    expect(delivery.lastStatusCode, 503);
    expect((await state.retryWebhookDelivery('w1', 'd1')).status, 'pending');
  });

  test('event types group by entity under their German names', () {
    final groups = groupEventTypes([
      for (final type in ['visit.checked_in', 'invoice.paid', 'invoice.issued'])
        WebhookEventType.fromJson({'type': type, 'description': type}),
    ]);

    expect(groups.map((g) => g.entity), ['visit', 'invoice']);
    expect(groups.last.types.map((t) => t.type), [
      'invoice.issued',
      'invoice.paid',
    ]);
    expect(webhookEntityLabel('invoice'), 'Rechnung');
    expect(webhookEntityLabel('unbekannt'), 'unbekannt');
  });
}
