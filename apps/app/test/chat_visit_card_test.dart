import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';
import 'package:nahbar/chat_models.dart';
import 'package:nahbar/chat_visit.dart';

import 'support/chat.dart';
import 'support/text_contrast.dart';

final _visit = ChatVisitView(
  id: 'v1',
  start: DateTime(2026, 12, 17, 14),
  end: DateTime(2026, 12, 17, 16),
  service: 'Hauswirtschaft',
  carer: 'Aylin Demir',
);

final _withClient = ChatVisitView(
  id: 'v2',
  start: DateTime(2026, 12, 17, 8, 30),
  end: DateTime(2026, 12, 17, 10),
  service: 'Einzelbetreuung mit Begleitung zum Arzt und zur Apotheke',
  client: 'Anna-Magdalena Berger-Schulte zu Hohenfelde',
  address: 'Aachener Straße 18, 40223 Düsseldorf',
);

void main() {
  setUpAll(initChatTests);

  for (final width in chatWidths) {
    for (final brightness in Brightness.values) {
      testWidgets('holds long text at ${width.toInt()} px in '
          '${brightness.name} with large text', (tester) async {
        await pumpChat(
          tester,
          SingleChildScrollView(
            child: Column(
              children: [
                ChatVisitCard(visit: _withClient, onRemove: () {}),
                ChatVisitCard(visit: _visit),
              ],
            ),
          ),
          width: width,
          brightness: brightness,
          textScale: 2,
        );
        expect(tester.takeException(), isNull);
        expect(
          lowContrastTexts(
            tester,
            page: Theme.of(tester.element(find.byType(ChatVisitCard).first))
                .scaffoldBackgroundColor,
          ),
          isEmpty,
        );
      });
    }
  }

  testWidgets('shows day, time and service and hides the client without one', (
    tester,
  ) async {
    await pumpChat(tester, ChatVisitCard(visit: _visit));
    expect(find.text('Do., 17.12. · 14:00 – 16:00'), findsOneWidget);
    expect(find.text('Hauswirtschaft · Aylin Demir'), findsOneWidget);
    expect(find.text('Kunde nur für Zuständige sichtbar'), findsOneWidget);
  });

  testWidgets('names client and address when the data holds them', (
    tester,
  ) async {
    await pumpChat(tester, ChatVisitCard(visit: _withClient));
    expect(find.text(_withClient.client!), findsOneWidget);
    expect(find.text(_withClient.address!), findsOneWidget);
    expect(find.text('Kunde nur für Zuständige sichtbar'), findsNothing);
  });

  testWidgets('opens only a visit whose client the person may see', (
    tester,
  ) async {
    var opened = 0;
    await pumpChat(
      tester,
      ChatVisitCard(visit: _visit, onOpen: () => opened++),
    );
    await tester.tap(find.byType(ChatVisitCard));
    expect(opened, 0);
    expect(find.byTooltip('Einsatz öffnen'), findsNothing);

    await pumpChat(
      tester,
      ChatVisitCard(visit: _withClient, onOpen: () => opened++),
    );
    await tester.tap(find.byTooltip('Einsatz öffnen'));
    expect(opened, 1);
  });

  testWidgets('can be removed again before sending', (tester) async {
    var removed = 0;
    await pumpChat(
      tester,
      ChatVisitCard(visit: _visit, onRemove: () => removed++),
    );
    await tester.tap(find.byTooltip('Einsatzverweis entfernen'));
    expect(removed, 1);
  });

  testWidgets('reads as one sentence to screen readers', (tester) async {
    final semantics = tester.ensureSemantics();
    await pumpChat(tester, ChatVisitCard(visit: _visit));
    expect(
      find.bySemanticsLabel(
        'Einsatz Do., 17.12., 14:00 bis 16:00 Uhr, Hauswirtschaft · '
        'Aylin Demir, Kunde nur für Zuständige sichtbar',
      ),
      findsOneWidget,
    );
    semantics.dispose();
  });
}
