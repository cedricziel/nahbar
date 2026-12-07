import 'package:flutter/foundation.dart';
import 'package:go_router/go_router.dart';

import 'access.dart';
import 'app_state.dart';
import 'screens/assistant.dart';
import 'screens/billing_run.dart';
import 'screens/budgets.dart';
import 'screens/change_log.dart';
import 'screens/client_home.dart';
import 'screens/clients.dart';
import 'screens/dashboard.dart';
import 'screens/day_review.dart';
import 'screens/dunning.dart';
import 'screens/employees.dart';
import 'screens/field.dart';
import 'screens/invoices.dart';
import 'screens/login.dart';
import 'screens/month_release.dart';
import 'screens/password.dart';
import 'screens/proofs.dart';
import 'screens/schedule.dart';
import 'screens/settings.dart';
import 'screens/shell.dart';
import 'screens/termine.dart';
import 'screens/travel.dart';
import 'screens/utilization.dart';
import 'screens/vacation.dart';
import 'screens/webhooks.dart';
import 'telemetry.dart';

const adminPaths = [
  '/dashboard',
  '/termine',
  '/clients',
  '/budgets',
  '/employees',
  '/schedule',
  '/utilization',
  '/vacation',
  '/invoices',
  '/billing-run',
  '/dunning',
  '/travel',
  '/settings',
  '/assistant',
];

String initialRoute() {
  final base = Uri.base;
  final demo = base.queryParameters['demo'];
  if (demo == null || demo.isEmpty) {
    if (kIsWeb && base.path.isNotEmpty && base.path != '/') {
      // Keeps the query, e.g. the token of a set-password link.
      return base.query.isEmpty ? base.path : '${base.path}?${base.query}';
    }
    return '/login';
  }
  openDemoPersona(demo);
  return demoRoute(
    demo,
    path: kIsWeb ? base.path : '',
    query: kIsWeb ? base.query : '',
  );
}

/// Opens the demo session a `?demo=` link asks for: the field persona, the
/// client persona, or the office demo for the numbered admin shortcuts.
void openDemoPersona(String demo) {
  if (demo == 'field') {
    appState.openDemo(
      name: 'Sabine Vogt',
      demoRole: 'Betreuungskraft',
      access: Access.systemRole('betreuungskraft'),
    );
  } else if (demo == 'kunde') {
    appState.openDemo(
      name: 'Anna Berger',
      demoRole: 'Kunde',
      access: Access.systemRole('kunde'),
    );
  } else {
    appState.openDemo();
  }
}

/// The route a `?demo=` link opens. A URL path that names a screen wins, so
/// `/day-review?demo=3` opens the day review; otherwise the demo shortcut picks
/// the screen. Also used by screenshots and the handbook.
String demoRoute(String demo, {String path = '', String query = ''}) {
  if (demo == 'field') return '/field';
  if (demo == 'kunde') return '/betreuung';
  if (demo == 'client') return '/clients/c1';
  if (demo == 'invoice') return '/invoices/inv0';
  if (demo == 'visit') return '/visits/v3';
  if (path.isNotEmpty && path != '/') {
    return query.isEmpty ? path : '$path?$query';
  }
  final index = (int.tryParse(demo) ?? 0).clamp(0, adminPaths.length - 1);
  return adminPaths[index];
}

final appRouter = createRouter(initialRoute());

/// The app's routes. Every navigation passes [redirectFor], so a deep link to
/// a page the session may not open lands on its home instead.
GoRouter createRouter(String initialLocation) => GoRouter(
  initialLocation: initialLocation,
  observers: telemetryNavigatorObservers(),
  redirect: (_, state) => redirectFor(appState.access, state.uri.path),
  routes: [
    GoRoute(path: '/', redirect: (_, _) => '/login'),
    GoRoute(path: '/login', builder: (_, _) => const LoginPage()),
    GoRoute(
      path: '/passwort-festlegen',
      builder: (_, state) =>
          SetPasswordPage(token: state.uri.queryParameters['token'] ?? ''),
    ),
    GoRoute(path: '/field', builder: (_, _) => const FieldShell()),
    GoRoute(path: '/betreuung', builder: (_, _) => const ClientHomePage()),
    GoRoute(
      path: '/visits/:id',
      builder: (_, state) =>
          VisitDetailPage(visitId: state.pathParameters['id']!),
    ),
    GoRoute(
      path: '/clients/:id',
      builder: (_, state) =>
          ClientDetailPage(clientId: state.pathParameters['id']!),
    ),
    GoRoute(
      path: '/employees/:id',
      builder: (_, state) =>
          EmployeeDetailPage(employeeId: state.pathParameters['id']!),
    ),
    GoRoute(
      path: '/invoices/:id',
      builder: (_, state) =>
          InvoiceDetailPage(invoiceId: state.pathParameters['id']!),
    ),
    GoRoute(
      path: '/settings/webhooks/:id',
      builder: (_, state) =>
          WebhookDetailPage(webhookId: state.pathParameters['id']!),
    ),
    ShellRoute(
      builder: (context, state, child) =>
          AdminShell(location: state.uri.path, child: child),
      routes: [
        GoRoute(path: '/dashboard', builder: (_, _) => const DashboardPage()),
        GoRoute(
          path: '/termine',
          builder: (_, state) => TerminePage(
            key: ValueKey(state.uri.query),
            clientId: state.uri.queryParameters['client'],
          ),
        ),
        GoRoute(path: '/clients', builder: (_, _) => const ClientsPage()),
        GoRoute(path: '/budgets', builder: (_, _) => const BudgetsPage()),
        GoRoute(path: '/employees', builder: (_, _) => const EmployeesPage()),
        GoRoute(
          path: '/schedule',
          builder: (_, state) => SchedulePage(query: state.uri.queryParameters),
        ),
        GoRoute(
          path: '/utilization',
          builder: (_, state) => UtilizationPage(
            key: ValueKey(state.uri.query),
            initialMonth: DateTime.tryParse(
              '${state.uri.queryParameters['month']}-01',
            ),
            initialTeam: state.uri.queryParameters['team'] ?? '',
            initialLocation: state.uri.queryParameters['location'] ?? '',
          ),
        ),
        GoRoute(path: '/vacation', builder: (_, _) => const VacationPage()),
        GoRoute(
          path: '/day-review',
          builder: (_, state) => DayReviewPage(
            key: ValueKey(state.uri.query),
            initialDay: DateTime.tryParse(
              state.uri.queryParameters['date'] ?? '',
            ),
          ),
        ),
        GoRoute(path: '/proofs', builder: (_, _) => const ProofsPage()),
        GoRoute(
          path: '/month-release',
          builder: (_, state) => MonthReleasePage(
            key: ValueKey(state.uri.query),
            initialMonth: DateTime.tryParse(
              '${state.uri.queryParameters['month'] ?? ''}-01',
            ),
          ),
        ),
        GoRoute(
          path: '/invoices',
          builder: (_, state) => InvoicesPage(
            key: ValueKey(state.uri.query),
            initialFilter: state.uri.queryParameters['status'] ?? 'all',
            initialClient: state.uri.queryParameters['client'] ?? '',
            initialTeam: state.uri.queryParameters['team'] ?? '',
            initialLocation: state.uri.queryParameters['location'] ?? '',
          ),
        ),
        GoRoute(
          path: '/billing-run',
          builder: (_, _) => const BillingRunPage(),
        ),
        GoRoute(path: '/dunning', builder: (_, _) => const DunningPage()),
        GoRoute(path: '/travel', builder: (_, _) => const TravelPage()),
        GoRoute(path: '/settings', builder: (_, _) => const SettingsPage()),
        GoRoute(
          path: '/settings/modules',
          builder: (_, _) => const SettingsPage(initialTab: 'Module'),
        ),
        GoRoute(
          path: '/settings/roles',
          builder: (_, _) => const SettingsPage(initialTab: 'Rollen'),
        ),
        GoRoute(
          path: '/settings/changes',
          builder: (_, _) => const ChangeLogPage(),
        ),
        GoRoute(path: '/assistant', builder: (_, _) => const AssistantPage()),
      ],
    ),
  ],
);
