import 'package:flutter/foundation.dart';
import 'package:material_ui/material_ui.dart';
import 'package:go_router/go_router.dart';

import 'access.dart';
import 'app_state.dart';
import 'changes_model.dart';
import 'chat_polling.dart';
import 'screens/assistant.dart';
import 'screens/billing_run.dart';
import 'screens/care_demand_plan.dart';
import 'screens/budgets.dart';
import 'screens/change_log.dart';
import 'screens/chat.dart';
import 'screens/client_home.dart';
import 'screens/clients.dart';
import 'screens/dashboard.dart';
import 'screens/day_review.dart';
import 'screens/dunning.dart';
import 'screens/employees.dart';
import 'screens/field.dart';
import 'screens/field_chat.dart';
import 'screens/invoices.dart';
import 'screens/login.dart';
import 'screens/month_release.dart';
import 'screens/open_demand.dart';
import 'screens/password.dart';
import 'screens/proofs.dart';
import 'screens/schedule.dart';
import 'screens/payer_detail.dart';
import 'screens/payers.dart';
import 'screens/settings.dart';
import 'screens/shell.dart';
import 'screens/sync_conflicts.dart';
import 'screens/termine.dart';
import 'screens/travel.dart';
import 'screens/two_weeks.dart';
import 'screens/planning_board_page.dart';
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
  if (demo == 'field' &&
      path != SyncConflictsPage.path &&
      !FieldPage.values.any((page) => page.path == path)) {
    return '/field';
  }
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

/// [path] if it names a chat page of this app, else null: where the login may
/// send a person on to, and nothing else.
String? chatTarget(String? path) {
  if (path == null || Uri.tryParse(path)?.path != path) return null;
  final chat = [
    ChatPage.path,
    '/field/chat',
  ].any((root) => path == root || path.startsWith('$root/'));
  return chat ? path : null;
}

/// Chat links are passed on to people who are not signed in yet.
String? _loginFirst(String path) =>
    appState.connected || chatTarget(path) == null
    ? null
    : Uri(path: '/login', queryParameters: {'weiter': path}).toString();

final appRouter = createRouter(initialRoute());

/// The app's routes. Every navigation passes [redirectFor], so a deep link to
/// a page the session may not open lands on its home instead.
GoRouter createRouter(
  String initialLocation, {
  List<NavigatorObserver>? observers,
}) => GoRouter(
  initialLocation: initialLocation,
  observers: observers ?? telemetryNavigatorObservers(),
  redirect: (_, state) =>
      _loginFirst(state.uri.path) ??
      redirectFor(appState.access, state.uri.path),
  routes: [
    GoRoute(path: '/', redirect: (_, _) => '/login'),
    GoRoute(path: '/login', builder: (_, _) => const LoginPage()),
    GoRoute(
      path: '/passwort-festlegen',
      builder: (_, state) =>
          SetPasswordPage(token: state.uri.queryParameters['token'] ?? ''),
    ),
    // One polling of the chat counters over all pages of the field app.
    ShellRoute(
      builder: (_, _, child) => ListenableBuilder(
        listenable: appState,
        builder: (_, _) => ChatPolling(store: appState.chatStore, child: child),
      ),
      routes: [
        for (final page in FieldPage.values)
          GoRoute(
            path: page.path,
            // The demo has no chat server.
            redirect: page == FieldPage.chat
                ? (_, _) =>
                      appState.chatStore == null ? FieldPage.today.path : null
                : null,
            builder: (_, state) => FieldShell(
              page: page,
              week: _weekOf(state.uri.queryParameters['date']),
            ),
            // Below the room list, so that back leads there from a link too.
            routes: [if (page == FieldPage.chat) _fieldRoomRoute],
          ),
      ],
    ),
    GoRoute(
      path: SyncConflictsPage.path,
      builder: (_, _) => const SyncConflictsPage(),
    ),
    GoRoute(path: '/betreuung', builder: (_, _) => const ClientHomePage()),
    GoRoute(
      path: '/visits/:id',
      builder: (_, state) =>
          VisitDetailPage(visitId: state.pathParameters['id']!),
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
        // One page key for the three, so that moving between them keeps the
        // list and the open room and does not animate.
        for (final path in [
          ChatPage.path,
          '${ChatPage.path}/:room',
          '${ChatPage.path}/:room/:message',
        ])
          GoRoute(
            path: path,
            pageBuilder: (_, state) => NoTransitionPage(
              key: const ValueKey(ChatPage.path),
              child: ChatPage(
                roomId: state.pathParameters['room'],
                messageId: state.pathParameters['message'],
              ),
            ),
          ),
        GoRoute(
          path: '/termine',
          builder: (_, state) => TerminePage(
            key: ValueKey(state.uri.query),
            clientId: state.uri.queryParameters['client'],
          ),
        ),
        GoRoute(path: '/clients', builder: (_, _) => const ClientsPage()),
        GoRoute(
          path: '/budgets',
          builder: (_, state) => BudgetsPage(
            key: ValueKey(state.uri.query),
            clientId: state.uri.queryParameters['client'],
          ),
        ),
        GoRoute(
          path: '/clients/:id',
          builder: (_, state) => ClientDetailPage(
            clientId: state.pathParameters['id']!,
            tab: state.uri.queryParameters['tab'],
          ),
        ),
        GoRoute(path: PayersPage.path, builder: (_, _) => const PayersPage()),
        GoRoute(
          path: PayerDetailPage.newPath,
          redirect: (_, _) =>
              appState.can('kataloge.bearbeiten') ? null : PayersPage.path,
          builder: (_, _) => const PayerDetailPage(),
        ),
        GoRoute(
          path: payerPath(':id'),
          builder: (_, state) {
            final id = state.pathParameters['id']!;
            return PayerDetailPage(key: ValueKey(id), payerId: id);
          },
        ),
        // The settings tab moved to its own page; old links still work.
        GoRoute(
          path: '/settings/payers',
          redirect: (_, _) => mayOpen(appState.access, PayersPage.path)
              ? PayersPage.path
              : '/settings',
        ),
        GoRoute(path: '/employees', builder: (_, _) => const EmployeesPage()),
        GoRoute(
          path: '/schedule',
          builder: (_, state) => SchedulePage(query: state.uri.queryParameters),
        ),
        GoRoute(
          path: OpenDemandPage.path,
          builder: (_, state) => OpenDemandPage(
            key: ValueKey(state.uri.query),
            initialWeek: _weekOf(state.uri.queryParameters['week']),
          ),
        ),
        GoRoute(
          path: CareDemandPlanPage.path,
          builder: (_, state) => CareDemandPlanPage(
            key: ValueKey(state.uri.query),
            clientId: state.pathParameters['clientId']!,
            slotId: state.uri.queryParameters['slot'],
            initialWeek: _weekOf(state.uri.queryParameters['week']),
          ),
        ),
        GoRoute(
          path: '/utilization',
          builder: (_, state) => UtilizationPage(
            key: ValueKey(state.uri.query),
            initialMonth: _monthOf(state),
            initialTeam: state.uri.queryParameters['team'] ?? '',
            initialLocation: state.uri.queryParameters['location'] ?? '',
          ),
        ),
        GoRoute(
          path: TwoWeeksPage.path,
          builder: (_, state) => TwoWeeksPage(
            key: ValueKey(state.uri.query),
            initialWeek: DateTime.tryParse(
              state.uri.queryParameters['week'] ?? '',
            ),
            initialTeam: state.uri.queryParameters['team'] ?? '',
            initialLocation: state.uri.queryParameters['location'] ?? '',
          ),
        ),
        GoRoute(
          path: PlanningBoardPage.path,
          builder: (_, state) => PlanningBoardPage(
            key: ValueKey(state.uri.query),
            initialWeek: DateTime.tryParse(
              state.uri.queryParameters['week'] ?? '',
            ),
            initialTeam: state.uri.queryParameters['team'] ?? '',
            initialLocation: state.uri.queryParameters['location'] ?? '',
          ),
        ),
        GoRoute(
          path: '/vacation',
          builder: (_, state) => VacationPage(
            view: VacationView.parse(state.uri.queryParameters['view']),
            year: int.tryParse(state.uri.queryParameters['year'] ?? ''),
          ),
        ),
        GoRoute(
          path: '/day-review',
          builder: (_, state) => DayReviewPage(
            initialDay: DateTime.tryParse(
              state.uri.queryParameters['date'] ?? '',
            ),
            initialView: DayReviewView.parse(state.uri.queryParameters['view']),
            initialOnlyBesonderheit:
                state.uri.queryParameters['besonderheit'] == '1',
          ),
        ),
        GoRoute(
          path: '/proofs',
          builder: (_, state) => ProofsPage(
            key: ValueKey(state.uri.query),
            initialMonth: _monthOf(state),
          ),
        ),
        GoRoute(
          path: '/month-release',
          builder: (_, state) => MonthReleasePage(
            key: ValueKey(state.uri.query),
            initialMonth: _monthOf(state),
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
          builder: (_, state) => BillingRunPage(
            key: ValueKey(state.uri.query),
            initialMonth: _monthOf(state),
          ),
        ),
        GoRoute(path: '/dunning', builder: (_, _) => const DunningPage()),
        GoRoute(
          path: '/travel',
          builder: (_, state) => TravelPage(
            key: ValueKey(state.uri.query),
            initialMonth: _monthOf(state),
          ),
        ),
        for (final section in <SettingsSection?>[
          null,
          ...SettingsSection.values,
        ])
          GoRoute(
            path: section?.path ?? '/settings',
            redirect:
                section == null ||
                    section == SettingsSection.roles ||
                    section == SettingsSection.modules
                ? null
                : (_, _) =>
                      redirectFor(appState.access, '/settings') ??
                      (section.available ? null : '/settings'),
            builder: (context, state) => SettingsPage(
              section: section,
              privacyQuery: state.extra is String ? state.extra! as String : '',
              onSectionChanged: (section) => context.go(section.path),
            ),
          ),
        for (final path in [ChangeLogPage.path, ChangeLogPage.accessPath])
          GoRoute(
            path: path,
            redirect: path == ChangeLogPage.accessPath
                ? (_, _) => appState.connected ? null : ChangeLogPage.path
                : null,
            builder: (context, state) => ChangeLogPage(
              key: ValueKey(state.uri.query),
              accessFilter: path == ChangeLogPage.accessPath
                  ? _accessFilter(state.uri.queryParameters)
                  : null,
              onViewChanged: (showAccess) => context.go(
                showAccess ? ChangeLogPage.accessPath : ChangeLogPage.path,
              ),
            ),
          ),
        GoRoute(path: '/assistant', builder: (_, _) => const AssistantPage()),
      ],
    ),
  ],
);

final _fieldRoomRoute = GoRoute(
  path: ':room',
  builder: (_, state) => _fieldChatPage(state),
  routes: [
    GoRoute(
      path: ':message',
      builder: (_, state) =>
          _fieldChatPage(state, thread: state.pathParameters['message']),
    ),
  ],
);

/// The room's route also holds the `message` of the thread above it, so only
/// that thread's route passes [thread].
Widget _fieldChatPage(GoRouterState state, {String? thread}) {
  final room = state.pathParameters['room']!;
  return FieldChatPage(
    key: ValueKey((room, thread)),
    roomId: room,
    threadId: thread,
  );
}

DateTime? _weekOf(String? value) {
  final date = DateTime.tryParse(value ?? '');
  if (date == null) return null;
  return DateTime(date.year, date.month, date.day - date.weekday + 1);
}

DateTime? _monthOf(GoRouterState state) =>
    DateTime.tryParse('${state.uri.queryParameters['month'] ?? ''}-01');

AccessFilter _accessFilter(Map<String, String> query) => AccessFilter(
  from: DateTime.tryParse(query['from'] ?? ''),
  to: DateTime.tryParse(query['to'] ?? ''),
  userId: query['userId'] ?? '',
  status: query['status'] ?? '',
  route: query['route'] ?? '',
  entityId: query['entityId'] ?? '',
  entity: query['entity'] ?? '',
);
