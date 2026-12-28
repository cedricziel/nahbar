import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/screens/assistant.dart';

import 'support/fake_api.dart';

void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));

  late AppState original;
  setUp(() => original = appState);
  tearDown(() => appState = original);

  testWidgets('the key list says when each key was last used', (tester) async {
    final usedAt = DateTime(2026, 12, 3, 14, 5);
    appState = FakeApi(
      (_) => {
        'items': [
          {
            'id': 'k1',
            'name': 'Claude Desktop',
            'createdAt': '2026-11-01T09:00:00Z',
            'lastUsedAt': usedAt.toUtc().toIso8601String(),
            'allowedCidrs': <String>[],
          },
          {
            'id': 'k2',
            'name': 'Unbenutzt',
            'createdAt': '2026-11-02T09:00:00Z',
            'lastUsedAt': null,
            'allowedCidrs': <String>[],
          },
        ],
      },
    ).state();
    await tester.pumpWidget(
      MaterialApp(
        home: Builder(
          builder: (context) => TextButton(
            onPressed: () => showMcpKeys(context),
            child: const Text('öffnen'),
          ),
        ),
      ),
    );
    await tester.tap(find.text('öffnen'));
    await tester.pumpAndSettle();

    expect(
      find.textContaining('Zuletzt genutzt: 03.12.2026, 14:05'),
      findsOneWidget,
    );
    expect(find.textContaining('Noch nie genutzt'), findsOneWidget);
  });
}
