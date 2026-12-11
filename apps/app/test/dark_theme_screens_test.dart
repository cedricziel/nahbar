import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/access.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/kpi.dart';
import 'package:nahbar/nahbar_table.dart';
import 'package:nahbar/screens/client_home.dart';
import 'package:nahbar/screens/login.dart';
import 'package:nahbar/theme.dart';
import 'package:nahbar/widgets.dart';
import 'package:shared_preferences/shared_preferences.dart';

import 'support/text_contrast.dart';

/// A screen the dark theme must render without overflow and readable.
class _Screen {
  const _Screen(this.name, this.build, {this.page = false});
  final String name;
  final Widget Function() build;

  /// A whole page with its own Scaffold rather than a piece of one.
  final bool page;
}

/// The shared components with every colour variant they offer.
Widget _components() => Builder(
  builder: (context) {
    final colors = context.colors;
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        const PageHeader(title: 'Übersicht', subtitle: 'Dezember 2026'),
        SectionCard(
          title: 'Stammdaten',
          subtitle: 'Zuletzt geändert gestern',
          action: TextButton(onPressed: () {}, child: const Text('Bearbeiten')),
          child: const Column(
            children: [
              InfoRow(
                label: 'Wochenstunden',
                value: '30,0 h',
                icon: Icons.schedule_outlined,
              ),
              InfoRow(label: 'Pflegegrad', value: 'PG 3'),
            ],
          ),
        ),
        Wrap(
          spacing: AppSpacing.sm,
          runSpacing: AppSpacing.sm,
          children: [
            KpiCard(
              label: 'Aktive Klienten',
              value: '15',
              icon: Icons.groups_outlined,
              color: colors.teal,
            ),
            KpiCard(
              label: 'Prognose',
              value: '−312,00 €',
              icon: Icons.warning_amber_outlined,
              color: colors.rose,
              delta: const KpiDelta(text: '+4,5 h', direction: KpiDirection.up),
              footnote: 'Das Budget reicht nicht.',
              warning: true,
            ),
          ],
        ),
        Wrap(
          spacing: AppSpacing.sm,
          children: [
            StatusChip('Abgeschlossen', colors.green),
            StatusChip('Offen', colors.amber, soft: colors.amberSoft),
            StatusChip('Nicht stattgefunden', colors.rose),
            StatusChip.rhythm('wöchentlich Mo, Do'),
            StatusChip.partnerMissing(),
            StatusChip.unplanned(),
            StatusChip.filter(
              'Alle',
              colors.teal,
              selected: true,
              onSelected: (_) {},
            ),
            StatusChip.filter(
              'Offen',
              colors.teal,
              selected: false,
              onSelected: (_) {},
            ),
            CareLevelChip(3),
            InvoiceStatusChip('paid'),
            InvoiceStatusChip('issued'),
            InvoiceStatusChip('cancelled'),
          ],
        ),
        const WarningNotice('Zwei Einsätze überschneiden sich.'),
        const EmptyState(
          icon: Icons.inbox_outlined,
          title: 'Noch keine Rechnungen',
          message: 'Sobald ein Monat abgerechnet ist, erscheinen sie hier.',
        ),
        LoadError(
          title: 'Rechnungen',
          onRetry: () {},
          error: 'Keine Verbindung',
        ),
        const Row(
          children: [
            Avatar(initials: 'SV'),
            SizedBox(width: AppSpacing.sm),
            Expanded(child: SoftProgress(value: 0.6)),
          ],
        ),
        SizedBox(
          height: 280,
          child: NahbarTable<String>(
            title: 'Klienten',
            columns: [
              NahbarTableColumn(
                id: 'name',
                label: 'Name',
                compare: (a, b) => a.compareTo(b),
                cell: (_, name) => Text(name),
              ),
            ],
            rows: const ['Anna Berger', 'Helmut Krause'],
            summary: (rows) => ['${rows.length} Klienten'],
            empty: const EmptyState(
              icon: Icons.groups_outlined,
              title: 'Keine Klienten',
              message: 'Für diese Auswahl gibt es keine Klienten.',
            ),
            minTableWidth: 280,
          ),
        ),
      ],
    );
  },
);

final _screens = [
  _Screen('Gemeinsame Komponenten', _components),
  _Screen('Anmeldung', () => const LoginPage(demo: true), page: true),
  _Screen('Betreuungsansicht', () {
    appState.openDemo(
      name: 'Anna Berger',
      demoRole: 'Kunde',
      access: Access.systemRole('kunde'),
    );
    return const ClientHomePage();
  }, page: true),
];

/// The screens already read their colours from the palette. Each slice adds
/// its own; the last one removes this list.
const migrated = {'Gemeinsame Komponenten', 'Anmeldung', 'Betreuungsansicht'};

const _sizes = [Size(320, 640), Size(1280, 800)];

String _report(String screen, double width, List<LowContrastText> findings) =>
    '$screen bei ${width.toInt()} px: ${findings.join('; ')}';

Future<List<LowContrastText>> _pumpDark(
  WidgetTester tester,
  Widget screen,
  Size size, {
  bool page = false,
}) async {
  tester.view.physicalSize = size;
  tester.view.devicePixelRatio = 1;
  addTearDown(tester.view.reset);
  final dark = buildNahbarTheme(Brightness.dark);
  await tester.pumpWidget(
    MaterialApp(
      theme: buildNahbarTheme(),
      darkTheme: dark,
      themeMode: ThemeMode.dark,
      home: page
          ? screen
          : Scaffold(body: SingleChildScrollView(child: screen)),
    ),
  );
  await tester.pump();
  return lowContrastTexts(tester, page: dark.scaffoldBackgroundColor);
}

void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));
  setUp(() => SharedPreferences.setMockInitialValues({}));

  late AppState original;
  setUp(() {
    original = appState;
    appState = AppState();
  });
  tearDown(() => appState = original);

  for (final screen in _screens.where((s) => migrated.contains(s.name))) {
    for (final size in _sizes) {
      testWidgets(
        '${screen.name} im dunklen Thema bei ${size.width.toInt()} px',
        (tester) async {
          final findings = await _pumpDark(
            tester,
            screen.build(),
            size,
            page: screen.page,
          );

          expect(tester.takeException(), isNull);
          expect(
            findings,
            isEmpty,
            reason: _report(screen.name, size.width, findings),
          );
        },
      );
    }
  }

  testWidgets('a white card with light text fails the test and is named', (
    tester,
  ) async {
    final findings = await _pumpDark(
      tester,
      Container(
        color: Colors.white,
        padding: const EdgeInsets.all(AppSpacing.lg),
        child: Builder(
          builder: (context) => Text(
            'Weißer Text auf weißer Karte',
            style: TextStyle(color: context.colors.ink),
          ),
        ),
      ),
      _sizes.first,
    );

    expect(findings, hasLength(1));
    final report = _report('Beispiel', 320, findings);
    expect(report, contains('Beispiel bei 320 px'));
    expect(report, contains('Weißer Text auf weißer Karte'));
  });

  testWidgets('a half-transparent surface is blended before measuring', (
    tester,
  ) async {
    final findings = await _pumpDark(
      tester,
      Container(
        color: Colors.white.withValues(alpha: 0.05),
        child: Builder(
          builder: (context) =>
              Text('Gedämpft', style: TextStyle(color: context.colors.muted)),
        ),
      ),
      _sizes.first,
    );

    expect(findings, isEmpty);
  });

  testWidgets('every screen of the list is either migrated or still pending', (
    tester,
  ) async {
    expect(
      migrated.difference({for (final screen in _screens) screen.name}),
      isEmpty,
    );
  });
}
