import 'package:flutter/material.dart';
import 'package:flutter_localizations/flutter_localizations.dart';
import 'package:intl/date_symbol_data_local.dart';

import 'app_state.dart';
import 'screens/clients.dart';
import 'screens/field.dart';
import 'screens/invoices.dart';
import 'screens/login.dart';
import 'screens/shell.dart';
import 'theme.dart';

Future<void> main() async {
  WidgetsFlutterBinding.ensureInitialized();
  await initializeDateFormatting('de_DE', null);
  runApp(const NahbarApp());
}

class NahbarApp extends StatelessWidget {
  const NahbarApp({super.key});

  @override
  Widget build(BuildContext context) {
    return MaterialApp(
      title: 'Nahbar',
      debugShowCheckedModeBanner: false,
      theme: buildNahbarTheme(),
      locale: const Locale('de', 'DE'),
      supportedLocales: const [Locale('de', 'DE')],
      localizationsDelegates: const [
        GlobalMaterialLocalizations.delegate,
        GlobalWidgetsLocalizations.delegate,
        GlobalCupertinoLocalizations.delegate,
      ],
      home: _home(),
    );
  }

  Widget _home() {
    final demo = Uri.base.queryParameters['demo'];
    if (demo == null || demo.isEmpty) return const LoginPage();
    if (demo == 'field') {
      appState.userName = 'Sabine Vogt';
      appState.role = 'Betreuungskraft';
      return const FieldShell();
    }
    if (demo == 'client') return const ClientDetailPage(clientId: 'c1');
    if (demo == 'invoice') return const InvoiceDetailPage(invoiceId: 'inv0');
    if (demo == 'visit') return const VisitDetailPage(visitId: 'v3');
    return AdminShell(initialIndex: int.tryParse(demo) ?? 0);
  }
}
