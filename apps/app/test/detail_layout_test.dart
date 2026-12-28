import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:nahbar/theme.dart';
import 'package:nahbar/widgets.dart';

void main() {
  Future<void> pumpAt(WidgetTester tester, double width, Widget child) async {
    tester.view.physicalSize = Size(width, 900);
    tester.view.devicePixelRatio = 1;
    addTearDown(tester.view.reset);
    await tester.pumpWidget(
      MaterialApp(
        theme: buildNahbarTheme(),
        home: Scaffold(body: SingleChildScrollView(child: child)),
      ),
    );
  }

  group('InfoRow', () {
    Offset topLeft(WidgetTester tester, String text) =>
        tester.getTopLeft(find.text(text));

    testWidgets('stacks the value under the label on a narrow row', (
      tester,
    ) async {
      await pumpAt(
        tester,
        390,
        const InfoRow(label: 'Betreuungsbedarf', value: 'Kein Bedarf'),
      );
      expect(
        topLeft(tester, 'Kein Bedarf').dx,
        topLeft(tester, 'Betreuungsbedarf').dx,
      );
      expect(
        topLeft(tester, 'Kein Bedarf').dy,
        greaterThan(topLeft(tester, 'Betreuungsbedarf').dy),
      );
    });

    testWidgets('puts label and value side by side on a wide row', (
      tester,
    ) async {
      await pumpAt(
        tester,
        900,
        const InfoRow(label: 'Betreuungsbedarf', value: 'Kein Bedarf'),
      );
      expect(
        topLeft(tester, 'Kein Bedarf').dy,
        topLeft(tester, 'Betreuungsbedarf').dy,
      );
      expect(
        topLeft(tester, 'Kein Bedarf').dx -
            topLeft(tester, 'Betreuungsbedarf').dx,
        infoLabelWidth,
      );
    });

    testWidgets('stacked overrides the width', (tester) async {
      await pumpAt(
        tester,
        900,
        const InfoRow(label: 'Telefon', value: '0211 555 01', stacked: true),
      );
      expect(
        topLeft(tester, '0211 555 01').dy,
        greaterThan(topLeft(tester, 'Telefon').dy),
      );
    });

    testWidgets('keeps the trailing action centred on a single line', (
      tester,
    ) async {
      await pumpAt(
        tester,
        900,
        InfoRow(
          label: 'Telefon',
          value: 'Kein Bedarf',
          trailing: IconButton(
            onPressed: () {},
            icon: const Icon(Icons.edit_outlined),
          ),
        ),
      );
      final text = tester.getCenter(find.text('Kein Bedarf')).dy;
      final pencil = tester.getCenter(find.byIcon(Icons.edit_outlined)).dy;
      expect((pencil - text).abs(), lessThan(1));
    });

    for (final value in [
      'Kein Betreuungsbedarf erfasst',
      'Musterstraße 12, 40210 Düsseldorf',
      'AOK Rheinland/Hamburg – Die Gesundheitskasse',
      '11:00 – 13:00 Uhr (Zeitfenster)',
    ]) {
      testWidgets('wraps "$value" only between words at 390 px', (
        tester,
      ) async {
        await pumpAt(tester, 390, InfoRow(label: 'Wert', value: value));
        final width = tester.getSize(find.text(value)).width;
        final paragraph = TextPainter(
          text: TextSpan(text: value, style: AppText.infoValue),
          textDirection: TextDirection.ltr,
        )..layout(maxWidth: width);
        var offset = 0;
        while (offset < value.length) {
          final line = paragraph.getLineBoundary(TextPosition(offset: offset));
          expect(line.end, greaterThan(offset));
          final lastChar = value.substring(line.end - 1, line.end);
          final atEnd = line.end == value.length;
          expect(
            atEnd || lastChar == ' ' || lastChar == '–',
            isTrue,
            reason: 'line broke inside a word at ${line.end}',
          );
          offset = line.end;
        }
      });
    }
  });

  group('PageHeader.detail', () {
    Widget header({int actions = 3}) => PageHeader.detail(
      title: 'Anna Berger',
      back: () {},
      avatar: const Avatar(initials: 'AB'),
      meta: const ['Musterstraße 12, 40210 Düsseldorf · 0211 555 0101 0202'],
      chips: const [StatusChip('Aktiv', Colors.green)],
      actions: [
        for (var i = 0; i < actions; i++)
          OutlinedButton(onPressed: () {}, child: Text('Aktion Nummer $i')),
      ],
      compactActions: [
        IconButton(onPressed: () {}, icon: const Icon(Icons.more_vert)),
      ],
    );

    for (final width in [320.0, 390.0, 800.0, 1280.0]) {
      testWidgets('does not overflow at $width px', (tester) async {
        await pumpAt(tester, width, header(actions: 4));
        expect(tester.takeException(), isNull);
      });
    }

    testWidgets('wraps the actions below the title at 800 px', (tester) async {
      await pumpAt(tester, 800, header(actions: 4));
      final title = tester.getTopLeft(find.text('Anna Berger')).dy;
      final action = tester.getTopLeft(find.text('Aktion Nummer 0')).dy;
      expect(action, greaterThan(title + 20));
    });

    testWidgets('keeps the actions beside the title when they fit', (
      tester,
    ) async {
      await pumpAt(tester, 1280, header(actions: 1));
      final title = tester.getCenter(find.text('Anna Berger')).dy;
      final action = tester.getCenter(find.text('Aktion Nummer 0')).dy;
      expect((action - title).abs(), lessThan(30));
    });

    testWidgets('shows the compact menu instead of the actions when narrow', (
      tester,
    ) async {
      await pumpAt(tester, 390, header());
      expect(find.text('Aktion Nummer 0'), findsNothing);
      expect(find.byIcon(Icons.more_vert), findsOneWidget);
    });

    testWidgets('ellipsizes a meta line and names it in a tooltip', (
      tester,
    ) async {
      await pumpAt(tester, 390, header());
      expect(find.byTooltip(RegExp('Musterstraße')), findsOneWidget);
    });
  });
}
