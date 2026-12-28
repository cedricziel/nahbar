import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/screens/billing_details.dart';
import 'package:nahbar/screens/invoices.dart';
import 'package:nahbar/theme.dart';

import 'support/fake_api.dart';
import 'support/me.dart';

Map<String, dynamic> _invoice(
  String id,
  String client,
  String status, {
  String? due,
  String? original,
  int open = 10000,
}) => {
  'id': id,
  'number': status == 'draft' ? '' : 'RE-$id',
  'clientId': 'c$id',
  'clientName': client,
  'payerName': 'AOK',
  'periodStart': '2026-12-01',
  'periodEnd': '2026-12-31',
  'status': status,
  'totalCents': 10000,
  'openCents': status == 'issued' ? open : 0,
  'issuedAt': status == 'draft' ? null : '2026-12-01T10:00:00Z',
  'dueDate': ?due,
  'originalDueDate': ?original,
  'lines': [],
};

final _late = _invoice('1', 'Karl Kunde', 'issued', due: '2027-01-20');
final _early = _invoice('2', 'Berta Beispiel', 'issued', due: '2027-01-05');
final _draft = _invoice('3', 'Dora Draft', 'draft');
final _moved = _invoice(
  '4',
  'Frau Meier',
  'issued',
  due: '2027-01-31',
  original: '2026-12-15',
);

void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));

  Future<AppState> connect(
    WidgetTester tester,
    Map<String, dynamic> Function(String path, String method, Object? body)
    respond, {
    List<String>? calls,
  }) async {
    final api = FakeApi(
      (r) => switch (r.uri.path.replaceFirst('/api/v1', '')) {
        '/auth/login' => {'token': 'token'},
        '/me' => {
          'id': 'user',
          'name': 'Sabine Weber',
          'email': 'demo@matthias.de',
          ...meAccess('office'),
          'tenantId': 'tenant',
          'tenantName': 'Testbetrieb',
          'team': '',
        },
        final path => respond(path, r.method, r.data),
      },
    );
    final state = api.state();
    await tester.runAsync(() => state.connect('demo@matthias.de', 'demo1234'));
    addTearDown(state.dispose);
    return state;
  }

  void size(WidgetTester tester, double width) {
    tester.view.physicalSize = Size(width, 2400);
    tester.view.devicePixelRatio = 1;
    addTearDown(tester.view.reset);
  }

  Future<void> show(WidgetTester tester, Widget page) async {
    await tester.pumpWidget(
      MaterialApp(
        theme: buildNahbarTheme(),
        home: Scaffold(body: page),
      ),
    );
    await tester.pumpAndSettle();
  }

  for (final width in [320.0, 1280.0]) {
    final w = width.toInt();

    // Story: zahlungsziel: Nach Fälligkeit sortieren
    testWidgets('sorting by Fällig am puts the earliest first at $w px', (
      tester,
    ) async {
      final state = await connect(
        tester,
        (path, _, _) => switch (path) {
          '/invoices' => {
            'items': [_late, _draft, _early],
          },
          _ => {'items': []},
        },
      );
      size(tester, width);
      await show(tester, InvoicesPage(state: state));

      expect(find.byKey(const ValueKey('sort-due')), findsOneWidget);
      await tester.tap(find.byKey(const ValueKey('sort-due')));
      await tester.pumpAndSettle();

      double top(String client) => tester.getTopLeft(find.text(client)).dy;
      expect(find.text('05.01.2027'), findsOneWidget);
      expect(top('Berta Beispiel'), lessThan(top('Karl Kunde')));
      expect(top('Karl Kunde'), lessThan(top('Dora Draft')));
      expect(tester.takeException(), isNull);
    });

    // Story: zahlungsziel: Frau Meier zahlt zum Monatsende
    testWidgets('the office moves a payment date at $w px', (tester) async {
      final calls = <String>[];
      Object? sent;
      var due = '2026-12-15';
      final state = await connect(tester, (path, method, body) {
        calls.add('$method $path');
        if (method == 'PUT' && path == '/invoices/4/due-date') {
          sent = body;
          due = (body as Map)['dueDate'] as String;
        }
        final invoice = _invoice(
          '4',
          'Frau Meier',
          'issued',
          due: due,
          original: due == '2026-12-15' ? null : '2026-12-15',
        );
        return switch (path) {
          '/invoices' => {
            'items': [invoice],
          },
          '/invoices/4' || '/invoices/4/due-date' => invoice,
          _ => {'items': []},
        };
      });
      size(tester, width);
      await show(tester, InvoiceDetailPage(invoiceId: '4', state: state));
      expect(find.text('Fällig am 15.12.2026'), findsOneWidget);

      await tester.tap(find.byType(PopupMenuButton<String>).last);
      await tester.pumpAndSettle();
      await tester.tap(find.text('Zahltermin verschieben').last);
      await tester.pumpAndSettle();
      await tester.tap(find.text('Zahlung bis 15.12.2026'));
      await tester.pumpAndSettle();
      await tester.tap(find.text('31'));
      await tester.tap(find.text('OK'));
      await tester.pumpAndSettle();
      await tester.tap(find.text('Verschieben'));
      await tester.pumpAndSettle();

      expect(calls, contains('PUT /invoices/4/due-date'));
      expect((sent as Map)['dueDate'], isNot('2026-12-15'));
      expect(find.textContaining('(ursprünglich 15.12.2026)'), findsOneWidget);
      expect(tester.takeException(), isNull);
    });

    testWidgets('a moved payment date names the original at $w px', (
      tester,
    ) async {
      final state = await connect(
        tester,
        (path, _, _) => switch (path) {
          '/invoices' => {
            'items': [_moved],
          },
          '/invoices/4' => _moved,
          _ => {'items': []},
        },
      );
      size(tester, width);
      await show(tester, InvoiceDetailPage(invoiceId: '4', state: state));

      expect(
        find.text('Fällig am 31.01.2027 (ursprünglich 15.12.2026)'),
        findsOneWidget,
      );
    });

    testWidgets('the payment term is set in the billing details at $w px', (
      tester,
    ) async {
      Object? saved;
      final state = await connect(tester, (path, method, body) {
        if (path == '/tenant' && method == 'PUT') saved = body;
        return switch (path) {
          '/tenant' => {'name': 'Testbetrieb', 'paymentTermDays': 30},
          _ => {'items': []},
        };
      });
      size(tester, width);
      await show(
        tester,
        SingleChildScrollView(child: BillingDetailsCard(state: state)),
      );

      expect(find.widgetWithText(TextField, '30'), findsOneWidget);
      await tester.enterText(find.widgetWithText(TextField, '30'), '45');
      await tester.tap(find.text('Speichern'));
      await tester.pumpAndSettle();

      expect((saved as Map)['paymentTermDays'], 45);
      expect((saved as Map)['payerPaymentTermDays'], 28);
    });
  }
}
