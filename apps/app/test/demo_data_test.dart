import 'package:flutter_test/flutter_test.dart';
import 'package:nahbar/demo_data.dart';

void main() {
  test('jeder Demo-Kunde verweist auf seinen Kostenträger', () {
    final payers = {for (final payer in demoPayers()) payer.id: payer.name};

    for (final client in demoClients()) {
      expect(
        client.payerId,
        isNotNull,
        reason:
            '${client.id}: payerId fehlt, der Bearbeiten-Dialog zeigt sonst '
            '"Kein Kostenträger" neben dem Namen auf der Karte',
      );
      expect(
        payers[client.payerId],
        client.payer,
        reason:
            '${client.id}: payer und payerId zeigen auf verschiedene Träger',
      );
    }
  });
}
