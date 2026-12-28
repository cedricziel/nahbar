import 'dart:io';

import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:nahbar/widgets.dart';
import 'package:widgetbook/widgetbook.dart';
import 'package:nahbar_widgetbook/catalog.dart';

import 'harness.dart';

List<String> _useCaseNames(String component) =>
    componentsOf(catalog)
        .firstWhere((c) => c.name == component)
        .useCases
        .map((u) => u.name)
        .toList();

void main() {
  setUpAll(initCatalogTests);

  testWidgets('Varianten von KpiCard', (tester) async {
    expect(
      _useCaseNames('KpiCard'),
      containsAll([
        'Standard',
        'ohne Icon',
        'kompakt',
        'mit Info',
        'Delta gut',
        'Delta schlecht',
        'Delta gleich',
        'Warnung',
        'mit Link',
      ]),
    );
  });

  testWidgets('Varianten von KpiGrid', (tester) async {
    expect(
      _useCaseNames('KpiGrid'),
      containsAll(['vier Karten', 'sieben Karten', 'schmal']),
    );
  });

  testWidgets('Zustände der Tabelle', (tester) async {
    expect(
      _useCaseNames('NahbarTable'),
      containsAll(['Daten mit Summenzeile', 'leer', 'Fehler', 'lädt']),
    );
    await pumpUseCase(
      tester,
      findUseCase('NahbarTable', 'Daten mit Summenzeile'),
    );
    expect(find.textContaining('Klienten'), findsWidgets);
    expect(find.textContaining(RegExp(r'^\d+ Klienten$')), findsOneWidget);
    expect(find.textContaining('Soll '), findsOneWidget);
  });

  testWidgets('Demo-Daten', (tester) async {
    await pumpUseCase(tester, findUseCase('MobileCard', 'Standard'));
    expect(find.text('Anna Berger, Düsseldorf'), findsOneWidget);
  });

  testWidgets('Schmale Breite', (tester) async {
    await pumpUseCase(
      tester,
      findUseCase('NahbarTable', 'Daten mit Summenzeile'),
      size: const Size(320, 640),
    );
    expect(find.byType(MobileCard), findsWidgets);
    expect(find.byType(ExportButton), findsOneWidget);
    expect(find.textContaining(RegExp(r'^\d+ Klienten$')), findsOneWidget);
    expect(find.textContaining('Soll '), findsOneWidget);
  });

  testWidgets('Große Schrift', (tester) async {
    await pumpUseCase(
      tester,
      findUseCase('PageHeader', 'mit Aktionen'),
      size: const Size(320, 640),
      textScale: 2,
    );
    expect(tester.takeException(), isNull);
    expect(find.text('Klienten'), findsOneWidget);
    expect(find.text('Neuer Klient'), findsOneWidget);
  });

  testWidgets('Deutsches Datum', (tester) async {
    await pumpUseCase(tester, findUseCase('DateField', 'Standard'));
    expect(find.text('07.12.2026'), findsOneWidget);
  });

  testWidgets('Ohne API', (tester) async {
    const connectionWords = [
      'Verbindung',
      'nicht erreichbar',
      'Netzwerk',
      'Zeitüberschreitung',
    ];
    for (final component in componentsOf(catalog)) {
      for (final useCase in component.useCases) {
        await pumpUseCase(tester, useCase);
        final texts = tester
            .widgetList<Text>(find.byType(Text))
            .map((t) => t.data ?? t.textSpan?.toPlainText() ?? '');
        final connectionError = texts.any(
          (text) => connectionWords.any(text.contains),
        );
        final isLoadErrorCase =
            component.name == 'LoadError' && useCase.name == 'Fehler';
        expect(
          connectionError,
          isLoadErrorCase,
          reason: '${component.name} › ${useCase.name}',
        );
      }
    }
  });

  testWidgets('Netzwerkzugriff im Anwendungsfall', (tester) async {
    final probe = WidgetbookUseCase(
      name: 'Probe',
      builder: (_) {
        try {
          HttpClient();
        } on StateError {
          // A use case that swallows the refusal is still caught.
        }
        return const Text('Probe');
      },
    );

    Object? failure;
    try {
      await pumpUseCase(tester, probe);
    } on TestFailure catch (error) {
      failure = error;
    }

    expect(failure.toString(), contains('"Probe" öffnet eine HTTP-Verbindung'));
    NetworkGuard.take();
  });
}
