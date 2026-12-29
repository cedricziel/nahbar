import 'dart:async';
import 'dart:math' show max;

import 'package:flutter/foundation.dart';
import 'package:material_ui/material_ui.dart' show ThemeMode;
import 'package:uuid/uuid.dart';

import 'access.dart';
import 'api_client.dart';
import 'api_mapping.dart';
import 'appearance.dart';
import 'care_demand_model.dart';
import 'changes_model.dart';
import 'billing_run_model.dart';
import 'care_proof_model.dart';
import 'client_absence_model.dart';
import 'care_level_model.dart';
import 'client_addon_price_model.dart';
import 'client_intake_model.dart';
import 'demo_data.dart';
import 'device_files.dart';
import 'download.dart';
import 'file_saver.dart';
import 'import_model.dart';
import 'models.dart';
import 'employee_document_model.dart';
import 'personnel_model.dart';
import 'contract_decision_model.dart';
import 'notice_model.dart';
import 'open_demand_model.dart';
import 'modules_model.dart';
import 'roles_model.dart';
import 'offline_queue.dart';
import 'payer_model.dart';
import 'dashboard_model.dart';
import 'planning_board_model.dart';
import 'two_weeks_model.dart';
import 'utilization_model.dart';
import 'visit_deviation.dart';
import 'month_release_model.dart';
import 'visit_review_model.dart';
import 'webhooks_model.dart';
import 'work_day_model.dart';

/// What a move changes: only the visit of the loaded week, the whole series,
/// or the series from a date on, which splits it there.
enum MoveScope { visit, series, fromDate }

class AppState extends ChangeNotifier implements ImportService {
  AppState({
    ApiClient? api,
    FileSaver? saver,
    OfflineStore? store,
    DeviceFiles? files,
    AppearanceStore? appearances,
    DateTime Function()? now,
  }) : _api = api ?? ApiClient(),
       _saver = saver ?? saveDownload,
       _store = store ?? OfflineStore(),
       _files = files ?? deviceFiles,
       _appearances = appearances ?? AppearanceStore(),
       _now = now ?? DateTime.now;

  final ApiClient _api;
  final FileSaver _saver;
  final OfflineStore _store;
  final DeviceFiles _files;
  final AppearanceStore _appearances;
  final DateTime Function() _now;
  Future<void> _fileWipe = Future.value();
  ApiUser? currentUser;

  /// How the app looks: the system's light or dark mode, or one fixed. A
  /// person's choice lives on this device; before sign-in it is the system's.
  ThemeMode appearance = ThemeMode.system;

  /// Changes the appearance now and remembers it for the signed-in person.
  Future<void> setAppearance(ThemeMode mode) async {
    final user = currentUser;
    appearance = mode;
    notifyListeners();
    if (user != null) await _appearances.save(user.id, mode);
  }

  bool get connected => currentUser != null;
  String? get token => connected ? _api.token : null;
  bool loading = false;
  DateTime? scheduleWeek;

  /// What the API reminds the planner of for the loaded week, e.g.
  /// "3 Einsätze noch im Entwurf, Frist: Donnerstag"; empty when nothing is due.
  String planReminder = '';

  static DateTime currentMonday() {
    final now = DateTime.now();
    return DateTime(now.year, now.month, now.day - now.weekday + 1);
  }

  String? error;
  final _pending = <String>{};
  bool saving(String id) => _pending.contains(id);

  /// What the session may open and do, or what the demo persona may.
  Access get access => currentUser?.access ?? _demoAccess;
  Access _demoAccess = Access.systemRole('buero');

  /// The client a client login (or the client demo) looks after: its own
  /// record. The API sends a client only its own data; the demo picks one.
  Client? get ownClient {
    if (!access.isClient) return null;
    final own = connected ? clients : clients.where((c) => c.id == 'c1');
    return own.firstOrNull;
  }

  List<Visit> get ownVisits {
    final name = ownClient?.name;
    return visits.where((v) => v.clientName == name).toList();
  }

  List<Invoice> get ownInvoices {
    final name = ownClient?.name;
    return invoices
        .where((i) => i.clientName == name && i.status != 'draft')
        .toList();
  }

  bool can(String permission, {Scope scope = Scope.eigene}) =>
      access.can(permission, scope: scope);

  /// Whether the session changes things of [employeeId], who may work in
  /// another team than the session's own.
  bool canChangeFor(String permission, String? employeeId) {
    final team = employees.where((e) => e.id == employeeId).firstOrNull?.team;
    return access.canChangeFor(permission, team ?? '');
  }

  bool _teamChosen = false;
  String _teamChoice = '';

  /// The team the schedule, the vacation calendar, the dashboard and the
  /// utilization start on: the own team for someone who reads every team but
  /// changes only their own, else all teams. The pick of a team, or of all
  /// teams, holds until sign-out.
  String get teamFilter {
    if (_teamChosen) return _teamChoice;
    final own = currentUser?.team ?? '';
    final readsAll = access.can('dienstplan.lesen', scope: Scope.alle);
    final changesTeam =
        access.can('dienstplan.bearbeiten') &&
        !access.can('dienstplan.bearbeiten', scope: Scope.alle);
    return readsAll && changesTeam ? own : '';
  }

  /// Remembers the team picked in a filter; empty means all teams.
  void rememberTeamFilter(String team) {
    _teamChosen = true;
    _teamChoice = team;
  }

  /// Whether the session may cancel, correct and add visits after the fact.
  bool get canCorrectVisits => can('einsaetze.korrigieren');

  /// Whether the session reads every invoice of the tenant, not only its own.
  bool get readsAllInvoices => can('rechnungen.lesen', scope: Scope.alle);

  /// The change log and the history tabs need a server and the permission.
  bool get canViewChangeLog => connected && can('aenderungen.lesen');

  /// Webhooks need a server; the demo has none.
  bool get canManageWebhooks => connected && can('webhooks.verwalten');

  /// The modules the demo tenant switched off.
  final _demoDisabledModules = <String>{};

  Future<List<ModuleState>> getModules() async =>
      connected ? _api.modules() : moduleStatesFor(_demoDisabledModules);

  /// Switches a module of the tenant on or off and reloads the session's
  /// access, so menus and pages follow at once. A refusal is thrown as
  /// [ApiError] with the reason and the blocking modules, as the API sends.
  Future<List<ModuleState>> switchModule(
    String key, {
    required bool enabled,
  }) async {
    final session = currentUser;
    if (session == null) return _switchDemoModule(key, enabled: enabled);
    final modules = await _api.switchModule(key, enabled: enabled);
    final me = await _api.me();
    if (identical(currentUser, session)) {
      session.access = me.access;
      notifyListeners();
      // A module switched on brings data the session has not loaded yet.
      if (enabled) unawaited(refresh().catchError((Object _) {}));
    }
    return modules;
  }

  List<ModuleState> _switchDemoModule(String key, {required bool enabled}) {
    final modules = moduleStatesFor(_demoDisabledModules);
    final module = modules.firstWhere((m) => m.key == key);
    final blocking = enabled
        ? inactivePrerequisites(module, modules)
        : activeDependents(module, modules);
    final reason = key == 'kern'
        ? 'core_module'
        : blocking.isEmpty
        ? null
        : enabled
        ? 'module_prerequisite_inactive'
        : 'module_in_use';
    if (reason != null) {
      throw ApiError(
        'Das geht im aktuellen Zustand nicht.',
        status: 409,
        reason: reason,
        details: {'modules': blocking},
      );
    }
    enabled ? _demoDisabledModules.remove(key) : _demoDisabledModules.add(key);
    final next = moduleStatesFor(_demoDisabledModules);
    _demoAccess = _demoAccess.withModules({
      for (final m in next)
        if (m.active) m.key,
    });
    notifyListeners();
    return next;
  }

  Future<bool> connect(String email, String password) async {
    if (loading) return false;
    if (connected) openDemo();
    loading = true;
    error = null;
    notifyListeners();
    try {
      _api.token = await _api.login(email.trim(), password);
      final user = await _api.me();

      final monday = currentMonday();
      final updates = await _fetchAll(user, monday);
      final stored = await _store.load(user.id);
      final chosen = await _appearances.load(user.id);
      for (final update in updates) {
        update();
      }
      queue
        ..clear()
        ..addAll(stored.queue);
      conflicts
        ..clear()
        ..addAll(stored.conflicts);

      currentUser = user;
      appearance = chosen;
      scheduleWeek = monday;
      userName = user.name;
      tenant = user.tenantName;
      role = user.access.roleNames.join(', ');
      online = true;
      _overlayQueue();
      await syncNow();
      return true;
    } catch (failure) {
      _api.token = null;
      error = failure is ApiError
          ? failure.message
          : 'Die API hat eine unerwartete Antwort gesendet.';
      return false;
    } finally {
      loading = false;
      notifyListeners();
    }
  }

  /// Fetches everything [user] may see and returns the changes that
  /// apply it, so a failing request leaves the loaded data untouched.
  Future<List<void Function()>> _fetchAll(ApiUser user, DateTime monday) async {
    final updates = <void Function()>[];
    Future<void> load<T>(
      List<T> target,
      Future<List<T>> Function()? fetch,
    ) async {
      final items = fetch == null ? <T>[] : await fetch();
      updates.add(() => _replaceAll(target, items));
    }

    final access = user.access;
    final client = access.isClient;
    bool can(String permission, [Scope scope = Scope.eigene]) =>
        access.can(permission, scope: scope);
    final readsBankDetails = can('bankverbindung.lesen');
    final allClients = can('klienten.lesen', Scope.alle);
    // A client sees half a year back and a quarter ahead.
    Future<List<Visit>> clientVisits() => _api.visitsBetween(
      monday.subtract(const Duration(days: 182)),
      monday.add(const Duration(days: 91)),
    );
    await Future.wait([
      if (can('mahnungen.lesen'))
        _api.dunning().then(
          (overview) => updates.add(() {
            _replaceAll(dunning, overview.items);
            dunningFees = overview.fees;
          }),
        ),
      if (can('buchhaltung.exportieren'))
        _api.datevSettings().then(
          (settings) => updates.add(() => datevSettings = settings),
        ),
      if (can('fahrten.lesen'))
        _api.mileageRates().then(
          (rates) => updates.add(() {
            _replaceAll(mileageRates, rates.items);
            mileageRateCents = rates.current;
          }),
        ),
      // Settings show the master data; invoices need the bank details.
      if (!client &&
          (mayOpen(access, '/settings') ||
              readsBankDetails ||
              can('mitarbeitende.bearbeiten')))
        _api.tenantSettings().then(
          (settings) => updates.add(() {
            tenantProfile = settings.profile;
            if (readsBankDetails) {
              billing = settings.billing;
              retention = settings.retention;
            }
          }),
        ),
      load(clients, can('klienten.lesen') ? _api.clients : null),
      load(
        employees,
        can('mitarbeitende.lesen', Scope.alle) ? _api.employees : null,
      ),
      load(serviceTypes, _api.serviceTypes),
      load(payers, allClients ? _api.payers : null),
      if (!client && can('klienten.lesen'))
        for (final kind in ChoiceKind.values)
          _api
              .clientChoices(kind)
              .then(
                (entries) =>
                    updates.add(() => _replaceAll(choiceLists[kind]!, entries)),
              ),
      load(absences, can('abwesenheiten.lesen') ? _api.absences : null),
      load(notices, _api.notices),
      if (user.employeeId != null && can('einsaetze.durchfuehren'))
        _api
            .todaysWorkDay(user.employeeId!)
            .then((day) => updates.add(() => workDay = day)),
      load(invoices, can('rechnungen.lesen') ? _api.invoices : null),
      load(
        visits,
        !can('einsaetze.lesen')
            ? null
            : client
            ? clientVisits
            : _api.visits,
      ),
      load(trips, can('fahrten.lesen') ? _api.trips : null),
      load(
        statements,
        can('fahrtkostenabrechnungen.lesen') ? _api.statements : null,
      ),
      load(
        assignments,
        can('dienstplan.lesen')
            ? () async {
                final week = await _api.schedule(monday);
                planReminder = week.reminder;
                return week.assignments;
              }
            : null,
      ),
    ]);
    return updates;
  }

  int _refreshes = 0;
  ApiError? _refreshError;

  /// The last failed refresh for the current session.
  ApiError? get refreshError => _refreshError;

  /// Sends the queued changes, then reloads everything from the server.
  /// A refresh overtaken by a later one drops its answers.
  /// Throws an [ApiError] when a reload request fails.
  Future<void> refresh() async {
    final run = ++_refreshes;
    await syncNow();
    final user = currentUser;
    if (user == null || loading) return;
    bool isCurrent() => identical(currentUser, user) && run == _refreshes;
    try {
      final updates = await _fetchAll(user, scheduleWeek ?? currentMonday());
      if (!isCurrent()) return;
      for (final update in updates) {
        update();
      }
      _overlayQueue();
      _refreshError = null;
    } on ApiError catch (error) {
      if (isCurrent()) {
        _refreshError = error;
        notifyListeners();
      }
      rethrow;
    }
    notifyListeners();
  }

  static const _demoName = 'Sabine Weber';
  static const _demoRole = 'Admin';
  static const _demoTenant = 'Lebensnah Betreuung Düsseldorf';

  /// Ends any session, removing its loaded data and the files it wrote to the
  /// device, and shows the synthetic demo data.
  void openDemo({
    String name = _demoName,
    String demoRole = _demoRole,
    Access? access,
  }) {
    if (loading) return;
    if (connected) {
      _replaceAll(clients, demoClients());
      _replaceAll(employees, demoEmployees());
      _replaceAll(serviceTypes, demoServiceTypes());
      _replaceAll(payers, demoPayers());
      _demoPayerDetails.clear();
      demoChoiceLists().forEach(
        (kind, entries) => _replaceAll(choiceLists[kind]!, entries),
      );
      _replaceAll(assignments, demoAssignments(clients));
      _replaceAll(visits, demoVisits());
      _replaceAll(absences, demoAbsences());
      _replaceAll(invoices, demoInvoices(clients));
      _replaceAll(trips, demoTrips());
      _replaceAll(statements, demoStatements());
      mileageRates.clear();
      mileageRateCents = defaultMileageRateCents;
      dunning.clear();
      dunningFees = defaultDunningFees;
      datevSettings = defaultDatevSettings;
      retention = defaultRetention;
      billing = demoBilling;
      tenantProfile = demoTenantProfile;
      online = true;
    }
    _syncRetry?.cancel();
    _demoPending = 2;
    _refreshError = null;
    _fileWipe = _files.clear();
    queue.clear();
    conflicts.clear();
    _attachments.clear();
    _clientPhotos.clear();
    notices.clear();
    workDay = null;
    _clientAbsences.clear();
    _demoWages.clear();
    currentUser = null;
    appearance = ThemeMode.system;
    _teamChosen = false;
    _teamChoice = '';
    scheduleWeek = null;
    planReminder = '';
    _api.token = null;
    error = null;
    _pending.clear();
    _demoCorrections.clear();
    dunningRunActive = false;
    tenant = _demoTenant;
    userName = name;
    role = demoRole;
    _demoAccess = access ?? Access.systemRole('buero');
    _demoDisabledModules.clear();
    notifyListeners();
  }

  /// Signs out on request: besides the loaded data and files that every
  /// session end removes, drops the captures not sent yet, so the next person
  /// on a shared device finds nothing.
  Future<void> signOut() async {
    if (loading) return;
    final user = currentUser;
    openDemo();
    await Future.wait([_fileWipe, if (user != null) _store.clear(user.id)]);
  }

  /// Signs out because the device was left alone. Like a manual sign-out, it
  /// drops the loaded customer data and downloaded files, but keeps unsent
  /// captures for the next sign-in; [message] is shown on the login screen.
  void expireSession(String message) {
    if (!connected) return;
    openDemo();
    error = message;
    notifyListeners();
  }

  void _replaceAll<T>(List<T> target, List<T> items) {
    target
      ..clear()
      ..addAll(items);
  }

  void _replace<T>(List<T> list, bool Function(T) match, T value) {
    final index = list.indexWhere(match);
    if (index >= 0) list[index] = value;
  }

  Future<void> _save<T>(
    String id,
    Future<T> Function() request,
    void Function(T) apply,
  ) async {
    if (!_pending.add(id)) {
      throw const ApiError('Diese Änderung wird bereits gespeichert.');
    }
    final session = currentUser;
    notifyListeners();
    try {
      final result = await request();
      if (identical(currentUser, session)) apply(result);
    } finally {
      if (identical(currentUser, session)) {
        _pending.remove(id);
        notifyListeners();
      }
    }
  }

  Future<Json> assistantChat(String message, List<Json> history) async {
    final session = currentUser;
    final response = await _api.chat(message, history);
    if (identical(currentUser, session)) {
      jsonRows(response['toolCalls']).forEach(_applyToolCall);
    }
    return response;
  }

  /// Runs an action the assistant only proposed, after the user confirmed it.
  Future<Json> assistantConfirm(String actionId) async {
    final session = currentUser;
    final response = await _api.confirmAssistantAction(actionId);
    if (identical(currentUser, session) && response['toolCall'] is Map) {
      _applyToolCall(Json.from(response['toolCall'] as Map));
    }
    return response;
  }

  void _applyToolCall(Json call) {
    final result = call['result'];
    if (call['name'] == 'approve_absence' &&
        result is Map &&
        result['approved'] == true) {
      final absence = absences
          .where((item) => item.id == result['id'])
          .firstOrNull;
      absence?.status = 'approved';
      notifyListeners();
    }
  }

  Future<AssistantCapabilities> assistantCapabilities() =>
      _api.assistantCapabilities();

  Future<List<ApiKey>> getApiKeys() => _api.apiKeys();
  Future<String> createApiKey(
    String name, {
    List<String> allowedCidrs = const [],
  }) => _api.createApiKey(name, allowedCidrs: allowedCidrs);
  Future<void> deleteApiKey(String id) => _api.deleteApiKey(id);

  Future<List<ConnectedApp>> getConnectedApps() =>
      _api.connectedApps(tenant: can('zugaenge.verwalten', scope: Scope.alle));
  Future<void> disconnectApp(String id) => _api.disconnectApp(id);

  Future<void> setPasswordWithLink(String token, String password) =>
      _api.setPasswordWithLink(token, password);

  Future<String> requestPasswordReset(
    String contact,
    DeliveryChannel channel,
  ) => _api.requestPasswordReset(contact, channel);
  Future<void> changePassword(String current, String next) =>
      _api.changePassword(current, next);

  Future<ChangeFeed> getChanges(ChangeFilter filter, {String? cursor}) =>
      _api.changes(filter, cursor: cursor);
  Future<AccessFeed> getAccess(AccessFilter filter, {String? cursor}) =>
      _api.access(filter, cursor: cursor);
  Future<EntityHistory> getEntityHistory(String entity, String id) =>
      _api.entityHistory(entity, id);
  Future<VersionDetail> getEntityVersion(
    String entity,
    String id,
    int version,
  ) => _api.entityVersion(entity, id, version);
  Future<List<WebhookSubscription>> getWebhooks() => _api.webhooks();
  Future<WebhookSubscription> getWebhook(String id) => _api.webhook(id);
  Future<List<WebhookEventType>> getWebhookEventTypes() =>
      _api.webhookEventTypes();
  Future<WebhookWithSecret> createWebhook(String url, List<String> types) =>
      _api.createWebhook(url, types);
  Future<WebhookSubscription> updateWebhook(
    String id, {
    String? url,
    List<String>? eventTypes,
    bool? active,
  }) =>
      _api.updateWebhook(id, url: url, eventTypes: eventTypes, active: active);
  Future<void> deleteWebhook(String id) => _api.deleteWebhook(id);
  Future<WebhookWithSecret> rotateWebhookSecret(String id) =>
      _api.rotateWebhookSecret(id);
  Future<WebhookDelivery> sendTestWebhook(String id) =>
      _api.sendTestWebhook(id);
  Future<List<WebhookDelivery>> getWebhookDeliveries(String id) =>
      _api.webhookDeliveries(id);
  Future<WebhookDelivery> retryWebhookDelivery(String id, String deliveryId) =>
      _api.retryWebhookDelivery(id, deliveryId);

  Future<PermissionCatalog> getPermissions() => _api.permissions();
  Future<List<RoleInfo>> getRoles() => _api.roles();
  Future<RoleInfo> createRole({
    required String key,
    required String name,
    required String kind,
    required List<String> permissions,
  }) => _api.createRole(
    key: key,
    name: name,
    kind: kind,
    permissions: permissions,
  );
  Future<RoleInfo> updateRole(
    String key, {
    required String name,
    required List<String> permissions,
  }) => _api.updateRole(key, name: name, permissions: permissions);
  Future<void> deleteRole(String key) => _api.deleteRole(key);

  Future<List<UserAccount>> getUsers() => _api.users();
  Future<CreatedUser> createUser({
    required String email,
    required List<String> roles,
    String? employeeId,
    String? clientId,
  }) => _api.createUser(
    email: email,
    roles: roles,
    employeeId: employeeId,
    clientId: clientId,
  );
  Future<UserAccount> setUserBlocked(String id, {required bool blocked}) =>
      _api.setUserBlocked(id, blocked: blocked);
  Future<UserAccount> setUserRoles(String id, List<String> roles) =>
      _api.setUserRoles(id, roles);

  /// The roles to pick from on "Benutzer & Zugänge". An API without `/roles`
  /// knows only the system roles, one per login ([single]).
  Future<RoleChoices> getAssignableRoles() async {
    try {
      return (roles: await _api.roles(), single: false);
    } on ApiError catch (error) {
      if (error.status != 404) rethrow;
      return (roles: systemRoles, single: true);
    }
  }

  Future<PasswordLink> resetUserPassword(String id) =>
      _api.resetUserPassword(id);

  Future<InvitationResult> resendInvitation(String id) =>
      _api.resendInvitation(id);

  final List<Client> clients = demoClients();
  final List<Employee> employees = demoEmployees();
  final List<ServiceType> serviceTypes = demoServiceTypes();
  final List<Payer> payers = demoPayers();

  /// The lists the Erstgespräch chooses from, in the tenant's order, with the
  /// deactivated entries; the offline demo has the defaults of a new tenant.
  final Map<ChoiceKind, List<ChoiceEntry>> choiceLists = demoChoiceLists();

  /// The entries a form offers: the active ones of [kind].
  List<ChoiceEntry> activeChoices(ChoiceKind kind) => [
    for (final entry in choiceLists[kind]!)
      if (entry.active) entry,
  ];

  /// Saves the whole list [kind]; the server's answer is what stays.
  Future<void> saveChoiceList(
    ChoiceKind kind,
    List<ChoiceEntry> entries,
  ) async {
    if (!connected) {
      _replaceAll(choiceLists[kind]!, [
        for (final (index, entry) in entries.indexed)
          ChoiceEntry(
            id: entry.id.isEmpty ? 'demo-${kind.key}-$index' : entry.id,
            label: entry.label,
            active: entry.active,
          ),
      ]);
      notifyListeners();
      return;
    }
    await _save(
      'choices-${kind.key}',
      () => _api.saveClientChoices(kind, entries),
      (saved) => _replaceAll(choiceLists[kind]!, saved),
    );
  }

  late final List<Assignment> assignments = demoAssignments(clients);
  final List<Visit> visits = demoVisits();
  final List<Absence> absences = demoAbsences();

  /// The hints of the signed-in person, newest first; the demo has none.
  final List<Notice> notices = [];
  List<Notice> get unreadNotices => [
    for (final n in notices)
      if (!n.read) n,
  ];

  /// Marks the notice as read for good; the API keeps only the own ones.
  Future<void> readNotice(Notice notice) async {
    if (!connected || notice.read) return;
    await _save(
      'notice-${notice.id}',
      () => _api.readNotice(notice.id),
      (_) => _replace(notices, (n) => n.id == notice.id, notice.asRead()),
    );
  }

  /// The employees whose fixed term awaits a decision; none without
  /// `mitarbeitende.bearbeiten` and in the demo, which has no clock the API
  /// could judge by.
  Future<List<ContractQuestion>> openContractQuestions() async =>
      _staffApi && can('mitarbeitende.bearbeiten')
      ? _api.openContractQuestions()
      : const [];

  /// The decisions about [employeeId]'s fixed term, newest first.
  Future<List<ContractDecision>> contractDecisions(String employeeId) async =>
      _staffApi && can('mitarbeitende.lesen')
      ? _api.contractDecisions(employeeId)
      : const [];

  /// Answers the open question about [employeeId]'s fixed term. The employee
  /// changes with it, and the notices of the question are read for everyone.
  Future<void> decideContract(
    String employeeId,
    ContractAnswer answer, {
    DateTime? newContractEnd,
    String note = '',
  }) async {
    if (!connected) return;
    final session = currentUser;
    ExitPlanning? planning;
    await _save(
      'contract-$employeeId',
      () => _api.decideContract(
        employeeId,
        answer,
        newContractEnd: newContractEnd,
        note: note,
      ),
      (saved) {
        _replace(employees, (e) => e.id == employeeId, saved.employee);
        planning = saved.exitPlanning;
      },
    );
    final notices = await _api.notices();
    if (identical(currentUser, session)) {
      _replaceAll(this.notices, notices);
      notifyListeners();
    }
    if (planning?.message != null)
      await _refreshSchedule(session, scheduleWeek);
  }

  /// The carer's work day of today; null before the first start and in the
  /// demo.
  WorkDay? workDay;

  /// Starts the work day from `home` or `office` with one tap, or at
  /// [startedAt] when the carer forgot the tap. Queued like a check-in, so it
  /// works without a network and reaches the server once.
  Future<void> startWorkDay(String startOrt, {DateTime? startedAt}) async {
    if (!connected) return;
    final key = const Uuid().v4();
    final now = _now();
    await _enqueueWorkDay(
      QueuedMutation(
        key: key,
        action: VisitAction.workDayStart,
        visitId: 'lokal-$key',
        clientName: 'Arbeitszeit',
        visitStart: startedAt ?? now,
        payload: {
          'timestamp': now.toUtc().toIso8601String(),
          'startOrt': startOrt,
          if (startedAt != null)
            'startedAt': startedAt.toUtc().toIso8601String(),
        },
        queuedAt: now,
      ),
    );
  }

  /// Ends the open work day; a visit's check-out does not.
  Future<void> endWorkDay() async {
    final day = workDay;
    if (!connected || day == null || !day.open) return;
    final now = _now();
    await _enqueueWorkDay(
      QueuedMutation(
        key: const Uuid().v4(),
        action: VisitAction.workDayEnd,
        visitId: day.id,
        clientName: 'Arbeitszeit',
        visitStart: day.startedAt,
        payload: {'timestamp': now.toUtc().toIso8601String()},
        queuedAt: now,
      ),
    );
  }

  Future<void> _enqueueWorkDay(QueuedMutation mutation) =>
      _enqueue(mutation, lock: 'work-day');

  /// Corrects the work day [id] with a [reason]; what is left out keeps its
  /// value.
  Future<void> correctWorkDay(
    String id, {
    DateTime? startedAt,
    DateTime? endedAt,
    String? startOrt,
    required String reason,
  }) => _api.correctWorkDay(
    id,
    startedAt: startedAt,
    endedAt: endedAt,
    startOrt: startOrt,
    reason: reason,
  );

  final Map<String, List<ClientAbsence>> _clientAbsences = {};

  /// The planned absences of the client, loaded by [loadClientAbsences].
  List<ClientAbsence> clientAbsencesOf(String clientId) =>
      List.unmodifiable(_clientAbsences[clientId] ?? const []);

  Future<void> loadClientAbsences(String clientId) async {
    if (!connected) return;
    await _save(
      'client-absences-$clientId',
      () => _api.clientAbsences(clientId),
      (items) => _clientAbsences[clientId] = items,
    );
  }

  /// Captures a planned absence of [client]. The API suspends the visits in it
  /// from tomorrow on and tells their carers; the visits are reloaded so the
  /// plan shows them as suspended. An overlap or a past end is refused with
  /// an [ApiError].
  Future<ClientAbsenceResult> addClientAbsence(
    Client client, {
    required DateTime start,
    required DateTime end,
    required String reason,
  }) async {
    if (!connected) {
      final absence = ClientAbsence(
        id: const Uuid().v4(),
        start: start,
        end: end,
        reason: reason,
      );
      (_clientAbsences[client.id] ??= []).insert(0, absence);
      notifyListeners();
      return ClientAbsenceResult(absence: absence, suspended: 0, undecided: []);
    }
    late ClientAbsenceResult result;
    await _save(
      'client-absences-${client.id}',
      () => _api.createClientAbsence(
        client.id,
        start: start,
        end: end,
        reason: reason,
      ),
      (created) {
        result = created;
        (_clientAbsences[client.id] ??= []).insert(0, created.absence);
      },
    );
    await refresh();
    return result;
  }

  /// Changes [absence] of [client]. The API suspends the visits the new span
  /// adds, plans the ones it no longer covers again and tells their carers;
  /// the visits are reloaded. Overlaps and spans over six months are refused
  /// with an [ApiError].
  Future<ClientAbsenceResult> updateClientAbsence(
    Client client,
    ClientAbsence absence, {
    required DateTime start,
    required DateTime end,
    required String reason,
  }) async {
    void replace(ClientAbsence changed) => _replace(
      _clientAbsences[client.id] ??= [],
      (a) => a.id == absence.id,
      changed,
    );
    if (!connected) {
      final changed = ClientAbsence(
        id: absence.id,
        start: start,
        end: end,
        reason: reason,
      );
      replace(changed);
      notifyListeners();
      return ClientAbsenceResult(absence: changed, suspended: 0, undecided: []);
    }
    late ClientAbsenceResult result;
    await _save(
      'client-absences-${client.id}',
      () => _api.updateClientAbsence(
        client.id,
        absence.id,
        start: start,
        end: end,
        reason: reason,
      ),
      (changed) {
        result = changed;
        replace(changed.absence);
      },
    );
    await refresh();
    return result;
  }

  /// Lifts [absence] of [client]; the API plans its suspended visits again, as
  /// far as they are still ahead, and tells their carers.
  Future<ClientAbsenceResult> removeClientAbsence(
    Client client,
    ClientAbsence absence,
  ) async {
    void remove() =>
        _clientAbsences[client.id]?.removeWhere((a) => a.id == absence.id);
    if (!connected) {
      remove();
      notifyListeners();
      return ClientAbsenceResult(absence: absence, suspended: 0, undecided: []);
    }
    late ClientAbsenceResult result;
    await _save(
      'client-absences-${client.id}',
      () => _api.deleteClientAbsence(client.id, absence.id),
      (lifted) {
        result = lifted;
        remove();
      },
    );
    await refresh();
    return result;
  }

  final Map<String, List<CareLevelEntry>> _careLevels = {};

  /// The Pflegegrad history of the client, newest first, loaded by
  /// [loadCareLevels]; null before that.
  List<CareLevelEntry>? careLevelsOf(String clientId) => _careLevels[clientId];

  Future<void> loadCareLevels(String clientId) => _save(
    'care-levels-$clientId',
    () => _api.careLevels(clientId),
    (items) => _careLevels[clientId] = items,
  );

  /// Adds a Pflegegrad to the history of [client], or corrects [entry].
  Future<void> saveCareLevel(
    Client client, {
    CareLevelEntry? entry,
    required int careLevel,
    DateTime? validFrom,
  }) => _changeCareLevels(
    client,
    () => _api.saveCareLevel(
      client.id,
      id: entry?.id,
      careLevel: careLevel,
      validFrom: validFrom,
    ),
  );

  Future<void> removeCareLevel(Client client, CareLevelEntry entry) =>
      _changeCareLevels(
        client,
        () => _api.deleteCareLevel(client.id, entry.id),
      );

  /// A change can alter today's Pflegegrad, so the client is loaded again.
  Future<void> _changeCareLevels(
    Client client,
    Future<void> Function() change,
  ) => _save(
    'care-levels-${client.id}',
    () async {
      await change();
      return (await _api.careLevels(client.id), await _api.client(client.id));
    },
    (loaded) {
      _careLevels[client.id] = loaded.$1;
      _replace(clients, (c) => c.id == client.id, loaded.$2);
    },
  );

  final Map<String, List<ClientAddonPrice>> _clientAddonPrices = {};

  /// The agreed add-on amounts of the client, newest period first, loaded by
  /// [loadClientAddonPrices].
  List<ClientAddonPrice> clientAddonPricesOf(String clientId) =>
      List.unmodifiable(_clientAddonPrices[clientId] ?? const []);

  void _sortAddonPrices(String clientId) => _clientAddonPrices[clientId]?.sort(
    (a, b) => b.validFrom.compareTo(a.validFrom),
  );

  Future<void> loadClientAddonPrices(String clientId) async {
    if (!connected) return;
    await _save(
      'client-addon-prices-$clientId',
      () => _api.clientAddonPrices(clientId),
      (items) => _clientAddonPrices[clientId] = items,
    );
  }

  /// Agrees an own amount per visit of [client] for the flat add-on
  /// [serviceTypeId]. An overlapping period is refused with an [ApiError].
  Future<void> addClientAddonPrice(
    Client client, {
    required String serviceTypeId,
    required int amountCents,
    required DateTime validFrom,
    DateTime? validTo,
    required String note,
  }) async {
    void add(ClientAddonPrice created) {
      (_clientAddonPrices[client.id] ??= []).add(created);
      _sortAddonPrices(client.id);
    }

    if (!connected) {
      add(
        ClientAddonPrice(
          id: const Uuid().v4(),
          serviceTypeId: serviceTypeId,
          serviceTypeName: _serviceName(serviceTypeId),
          amountCents: amountCents,
          validFrom: validFrom,
          validTo: validTo,
          note: note,
        ),
      );
      notifyListeners();
      return;
    }
    await _save(
      'client-addon-prices-${client.id}',
      () => _api.createClientAddonPrice(
        client.id,
        serviceTypeId: serviceTypeId,
        amountCents: amountCents,
        validFrom: validFrom,
        validTo: validTo,
        note: note,
      ),
      add,
    );
  }

  Future<void> updateClientAddonPrice(
    Client client,
    ClientAddonPrice price, {
    required String serviceTypeId,
    required int amountCents,
    required DateTime validFrom,
    DateTime? validTo,
    required String note,
  }) async {
    void replace(ClientAddonPrice changed) {
      _replace(
        _clientAddonPrices[client.id] ??= [],
        (p) => p.id == price.id,
        changed,
      );
      _sortAddonPrices(client.id);
    }

    if (!connected) {
      replace(
        ClientAddonPrice(
          id: price.id,
          serviceTypeId: serviceTypeId,
          serviceTypeName: _serviceName(serviceTypeId),
          amountCents: amountCents,
          validFrom: validFrom,
          validTo: validTo,
          note: note,
        ),
      );
      notifyListeners();
      return;
    }
    await _save(
      'client-addon-prices-${client.id}',
      () => _api.updateClientAddonPrice(
        client.id,
        price.id,
        serviceTypeId: serviceTypeId,
        amountCents: amountCents,
        validFrom: validFrom,
        validTo: validTo,
        note: note,
      ),
      replace,
    );
  }

  Future<void> removeClientAddonPrice(
    Client client,
    ClientAddonPrice price,
  ) async {
    void remove(void _) =>
        _clientAddonPrices[client.id]?.removeWhere((p) => p.id == price.id);
    if (!connected) {
      remove(null);
      notifyListeners();
      return;
    }
    await _save(
      'client-addon-prices-${client.id}',
      () => _api.deleteClientAddonPrice(client.id, price.id),
      remove,
    );
  }

  String _serviceName(String id) =>
      serviceTypes.where((s) => s.id == id).firstOrNull?.name ?? '';

  late final List<Invoice> invoices = demoInvoices(clients);
  final List<Trip> trips = demoTrips();
  final List<TravelStatement> statements = demoStatements();
  final List<DunningItem> dunning = [];
  List<int> dunningFees = defaultDunningFees;
  DatevSettings datevSettings = defaultDatevSettings;
  RetentionPeriods retention = defaultRetention;
  BillingDetails billing = demoBilling;
  TenantProfile tenantProfile = demoTenantProfile;
  final List<MileageRate> mileageRates = [];
  int mileageRateCents = defaultMileageRateCents;

  String userName = _demoName;
  String role = _demoRole;
  String tenant = _demoTenant;
  bool online = true;

  /// Captures waiting for the server. The demo has no server and shows a
  /// fixed number.
  int get pendingSync => connected ? queue.length : _demoPending;
  int _demoPending = 2;

  /// Check-ins and check-outs not yet acknowledged by the server, oldest first.
  final List<QueuedMutation> queue = [];

  /// Queued changes the server refused; they wait for the user's decision.
  final List<SyncConflict> conflicts = [];

  /// Files the server holds per visit, as far as this session knows.
  final Map<String, List<AttachmentInfo>> _attachments = {};

  List<AttachmentInfo> attachmentsOf(String visitId) =>
      List.unmodifiable(_attachments[visitId] ?? const []);

  bool hasPendingCapture(String visitId) =>
      queue.any((mutation) => mutation.visitId == visitId);

  int pendingAttachmentsOf(String visitId) => queue
      .where((m) => m.action == VisitAction.attachment && m.visitId == visitId)
      .length;

  int get openInvoices => invoices.where((i) => i.status == 'issued').length;
  int get openInvoiceCents => invoices
      .where((i) => i.status == 'issued')
      .fold(0, (sum, i) => sum + i.totalCents);
  int get pendingAbsences =>
      absences.where((a) => a.status == 'requested').length;
  List<BudgetWarning> get budgetWarnings =>
      clients
          .where((c) => c.status == 'active' && c.budgetPercent >= 80)
          .map(
            (c) => BudgetWarning(
              c.name,
              c.account.availableCents,
              c.usedCents,
              c.budgetPercent,
            ),
          )
          .toList()
        ..sort((a, b) => b.percent.compareTo(a.percent));
  double get averageUtilization {
    final active = employees.where((e) => e.targetHours > 0).toList();
    if (active.isEmpty) return 0;
    return active.fold<double>(0, (sum, e) => sum + e.utilization) /
        active.length;
  }

  /// Utilization per employee: from the API when connected, from the local
  /// employees in demo mode.
  Future<UtilizationReport> utilizationReport(UtilizationQuery query) async =>
      _staffApi ? _api.utilization(query) : demoUtilization(employees, query);

  /// How the cells of the board judge the card of [slotId]; see
  /// [ApiClient.boardSuggestions]. The demo has no open demand.
  Future<List<BoardSuggestion>> boardSuggestions({
    required String slotId,
    required DateTime week,
    ({String employeeId, bool weekA, int weekday})? cell,
    int? intervalWeeks,
    String? start,
  }) async => _staffApi
      ? _api.boardSuggestions(
          slotId: slotId,
          week: week,
          cell: cell,
          intervalWeeks: intervalWeeks,
          start: start,
        )
      : const [];

  /// Lays the card into a series and returns the new series with the changed
  /// rows of the board, or null in the demo.
  Future<
    ({List<Assignment> series, List<String> warnings, BoardChanges? board})?
  >
  dropBoardCard(BoardCard card, CareSeriesChoice choice, DateTime board) async {
    if (!_staffApi) return null;
    final session = currentUser;
    ({List<Assignment> series, List<String> warnings, BoardChanges? board})?
    answer;
    await _save(
      'schedule',
      () => _api.dropBoardCard(card.demand.clientId, choice, board),
      (result) => answer = result,
    );
    await _refreshSchedule(session, scheduleWeek);
    return answer;
  }

  /// Moves the series of a board entry; see [ApiClient.moveBoardSeries].
  /// Returns null in the demo.
  Future<({List<String> warnings, BoardChanges? board})?> moveBoardSeries(
    String assignmentId, {
    required DateTime from,
    required String employeeId,
    required int weekday,
    required DateTime board,
    int? intervalWeeks,
    DateTime? anchorWeek,
  }) async {
    if (!_staffApi) return null;
    final session = currentUser;
    ({List<String> warnings, BoardChanges? board})? answer;
    await _save(
      'schedule',
      () => _api.moveBoardSeries(
        assignmentId,
        from: from,
        employeeId: employeeId,
        weekday: weekday,
        board: board,
        intervalWeeks: intervalWeeks,
        anchorWeek: anchorWeek,
      ),
      (result) => answer = result,
    );
    await _refreshSchedule(session, scheduleWeek);
    return answer;
  }

  /// Takes back what [dropBoardCard] planned.
  Future<void> undoBoardDrop(List<Assignment> series) async {
    if (!_staffApi) return;
    final session = currentUser;
    for (final one in series) {
      await _api.deleteAssignment(one.id);
    }
    await _refreshSchedule(session, scheduleWeek);
  }

  /// The planning board of the pair of weeks that holds [BoardQuery.week]:
  /// from the API when connected, from the local lists in the demo.
  Future<BoardReport> boardReport(BoardQuery query) async =>
      _staffApi ? _api.board(query) : demoBoard(employees, assignments, query);

  /// Target, planned and worked hours per carer for the pair of weeks around
  /// [TwoWeeksQuery.week]: from the API when connected, from the local lists
  /// in demo mode.
  Future<TwoWeeksReport> twoWeeksReport(TwoWeeksQuery query) async => _staffApi
      ? _api.twoWeeks(query)
      : demoTwoWeeks(employees, assignments, query);

  /// The clients whose series leave their care demand open in the week of
  /// [monday]: from the API when connected, from the local lists in demo mode.
  Future<List<OpenDemand>> openDemand(DateTime monday) async => _staffApi
      ? _api.openDemand(monday)
      : demoOpenDemand(clients, assignments, monday);

  /// The carers who can take the weekdays of [choice] for [client], ranked.
  Future<SubstituteSuggestions> careCandidates(
    Client client,
    CareSeriesChoice choice,
  ) async {
    if (_staffApi) return _api.careCandidates(client.id, choice);
    final answer = _demoRanking(
      client,
      exceptEmployeeId: choice.excludeEmployeeId,
    );
    return SubstituteSuggestions(
      items: answer.items,
      hint: answer.items.isEmpty ? 'Keine Betreuungskraft verfügbar' : '',
    );
  }

  /// Plans the care demand of [client] into one series per weekday of
  /// [choice]; returns the warnings. The demo adds the series locally.
  Future<List<String>> planCareDemand(
    Client client,
    CareSeriesChoice choice,
  ) async {
    if (_staffApi) {
      final session = currentUser;
      var warnings = <String>[];
      await _save(
        'schedule',
        () => _api.planCareDemand(client.id, choice),
        (result) => warnings = result.warnings,
      );
      await _refreshSchedule(session, scheduleWeek);
      return warnings;
    }
    final demand = client.careDemand;
    final minutes = demand?.minutes;
    final end = minutes == null
        ? choice.end ?? choice.start
        : careSeriesEnd(choice.start, minutes) ?? choice.start;
    final interval = demand?.intervalWeeks ?? 1;
    final from = choice.validFrom;
    final single =
        demand != null &&
        (demand.pattern == 'daily' || demand.pattern == 'monthly');
    for (final weekday in single ? const [1] : choice.weekdays) {
      assignments.add(
        Assignment(
          id: 'a${assignments.length + 1}',
          clientId: client.id,
          clientName: client.name,
          employeeId: choice.employeeId ?? '',
          weekday: weekday,
          start: choice.start,
          end: end,
          serviceName: 'Einzelbetreuung',
          color: 0xFF0F766E,
          validFrom: apiDate(from),
          intervalWeeks: interval,
          anchorWeek: interval >= 2 && choice.anchorWeek != null
              ? apiDate(choice.anchorWeek!)
              : '',
          pattern: single ? demand.pattern : 'weekly',
          dailyKind: single && demand.dailyKind.isNotEmpty
              ? demand.dailyKind
              : 'every_n',
          intervalDays: demand?.intervalDays ?? 1,
          monthOrdinal: demand?.monthOrdinal ?? 1,
          skipHolidays: demand?.skipHolidays ?? false,
        ),
      );
      if (choice.secondEmployeeId case final second?) {
        _pairDemoSeries(assignments.removeLast(), second);
      }
    }
    notifyListeners();
    return const [];
  }

  /// Adds [first] and a copy for [secondId] to the demo plan, each naming the
  /// other carer, as the API does for a double staffing.
  void _pairDemoSeries(Assignment first, String secondId) {
    final pairId = 'pair-${first.id}';
    String nameOf(String id) =>
        employees.where((e) => e.id == id).firstOrNull?.name ?? '';
    assignments
      ..add(first.pairedWith(pairId, secondId, nameOf(secondId)))
      ..add(
        first
            .movedTo(
              weekday: first.weekday,
              start: first.start,
              end: first.end,
              employeeId: secondId,
            )
            .pairedWith(
              pairId,
              first.employeeId,
              nameOf(first.employeeId),
              id: '${first.id}-2',
            ),
      );
  }

  /// Tenant-wide figures come from the API only for staff; a client login
  /// works with the lists it may read and a demo session with local data.
  bool get _staffApi => connected && !access.isClient;

  /// Dashboard figures: from the API when connected, derived from the local
  /// lists in demo mode, where only the team and location filters apply to
  /// employees, hours and utilization.
  Future<DashboardSummary> dashboardSummary(DashboardQuery query) async {
    if (_staffApi) return _api.dashboard(query);
    final report = demoUtilization(employees, query.utilization);
    return DashboardSummary(
      activeClients: clients.where((c) => c.status == 'active').length,
      activeEmployees: report.rows.length,
      plannedHours: report.totalPlanned,
      actualHours: report.totalActual,
      averageUtilization: report.average,
      openInvoices: openInvoices,
      openInvoiceCents: openInvoiceCents,
      pendingAbsences: pendingAbsences,
      absentEmployees: _absentToday(report),
      budgetWarnings: budgetWarnings,
      teams: report.teams,
      locations: report.locations,
    );
  }

  /// Employees of the report's scope with an approved absence covering today,
  /// once each and by name.
  List<AbsentEmployee> _absentToday(UtilizationReport report) {
    final now = DateTime.now();
    final today = DateTime(now.year, now.month, now.day);
    DateTime day(DateTime d) => DateTime(d.year, d.month, d.day);
    final inScope = {for (final row in report.rows) row.name};
    final absent = <String, AbsentEmployee>{};
    for (final a in absences) {
      if (a.status == 'approved' &&
          !day(a.start).isAfter(today) &&
          !day(a.end).isBefore(today) &&
          inScope.contains(a.employeeName)) {
        absent.putIfAbsent(
          a.employeeName,
          () => AbsentEmployee(a.employeeName, a.type),
        );
      }
    }
    return absent.values.toList()..sort((a, b) => a.name.compareTo(b.name));
  }

  /// Issued invoices, narrowed to the dashboard's team and location when
  /// connected. Only sessions reading all invoices get them from the API.
  Future<List<Invoice>> openInvoiceList(DashboardQuery query) async {
    if (!_staffApi) return invoices.where((i) => i.status == 'issued').toList();
    return readsAllInvoices ? _api.openInvoices(query) : const [];
  }

  /// Ids of the invoices with visits of [team] and [location]; null when
  /// neither is set or in demo mode, where invoices carry no team.
  Future<Set<String>?> invoiceIdsFor({
    String team = '',
    String location = '',
  }) async {
    if (!_staffApi || (team.isEmpty && location.isEmpty)) return null;
    final scoped = await _api.invoices(team: team, location: location);
    return {for (final invoice in scoped) invoice.id};
  }

  /// Visits and absences of one employee in [month].
  Future<UtilizationDetail> utilizationDetail(
    String employeeId,
    DateTime month,
  ) async {
    if (connected) return _api.utilizationDetail(employeeId, month);
    final name = employees.firstWhere((e) => e.id == employeeId).name;
    bool inMonth(DateTime d) => d.year == month.year && d.month == month.month;
    return UtilizationDetail(
      visits: [
        for (final v in visits.where(
          (v) => v.employeeName == name && inMonth(v.start),
        ))
          UtilizationVisit(
            clientName: v.clientName,
            serviceName: v.serviceName,
            start: v.start,
            status: v.status,
            plannedHours: v.end.difference(v.start).inMinutes / 60,
            actualHours: v.actualStart == null || v.actualEnd == null
                ? 0
                : v.actualEnd!.difference(v.actualStart!).inMinutes / 60,
          ),
      ],
      absences: absences
          .where(
            (a) =>
                a.employeeName == name &&
                a.status != 'rejected' &&
                a.start.isBefore(DateTime(month.year, month.month + 1)) &&
                !a.end.isBefore(month),
          )
          .toList(),
    );
  }

  Future<void> approveAbsence(String id) => _decideAbsence(id, true);
  Future<void> rejectAbsence(String id) => _decideAbsence(id, false);

  Future<void> _decideAbsence(String id, bool approve) async {
    if (connected) {
      return _saveAbsence(
        id,
        () => _api.decideAbsence(id, approve: approve),
        (updated) => _replace(absences, (a) => a.id == id, updated),
      );
    }
    updateDemoAbsence(id, approve);
  }

  /// Files an absence. [employeeId] is only honoured for planners; the API
  /// pins field users to their own employee record.
  Future<void> requestAbsence({
    required String type,
    required DateTime start,
    required DateTime end,
    String? employeeId,
    String note = '',
  }) async {
    if (connected) {
      return _saveAbsence(
        'new-absence',
        () => _api.createAbsence(
          employeeId: employeeId,
          type: type,
          start: start,
          end: end,
          note: note,
        ),
        (created) => absences.insert(0, created),
      );
    }
    final employee = employees.firstWhere(
      (e) => e.id == employeeId,
      orElse: () => employees.first,
    );
    absences.insert(
      0,
      Absence(
        id: 'local-${absences.length + 1}',
        employeeId: employee.id,
        employeeName: employee.name,
        type: type,
        start: start,
        end: end,
        // Demo data has no holiday calendar; the API counts holidays itself.
        days: _weekdaysBetween(start, end),
        status: type == 'sick' ? 'approved' : 'requested',
        note: note,
      ),
    );
    notifyListeners();
  }

  Future<void> cancelAbsence(String id) async {
    if (connected) {
      return _saveAbsence(
        id,
        () => _api.cancelAbsence(id),
        (updated) => _replace(absences, (a) => a.id == id, updated),
      );
    }
    absences.firstWhere((a) => a.id == id).status = 'cancelled';
    notifyListeners();
  }

  static double _weekdaysBetween(DateTime start, DateTime end) {
    var days = 0;
    for (var d = start; !d.isAfter(end); d = d.add(const Duration(days: 1))) {
      if (d.weekday <= DateTime.friday) days++;
    }
    return days.toDouble();
  }

  Future<void> _saveAbsence(
    String id,
    Future<Absence> Function() request,
    void Function(Absence) apply,
  ) async {
    final session = currentUser;
    String? employeeId;
    await _save(id, () async {
      final absence = await request();
      employeeId = absence.employeeId;
      return absence;
    }, apply);
    await _refreshBalance(session, employeeId);
  }

  /// Reloads one employee's vacation figures after an absence changed. A
  /// failing reload only leaves the figures stale. Users without an employee
  /// list (field staff) have no figures to refresh.
  Future<void> _refreshBalance(Object? session, String? employeeId) async {
    final employee = employees.where((e) => e.id == employeeId).firstOrNull;
    if (employee == null || !identical(currentUser, session)) return;
    try {
      final balance = await _api.vacationBalance(employee.id);
      if (identical(currentUser, session)) {
        employee.applyBalance(balance);
        notifyListeners();
      }
    } on ApiError {
      // The next employee load replaces the stale figures.
    }
  }

  /// The employee's planned visits within [absence], which need a substitute.
  /// Demo mode derives them from the local visits.
  Future<List<AffectedVisit>> affectedVisits(Absence absence) async {
    if (connected) return _api.affectedVisits(absence.id);
    final end = absence.end;
    final until = DateTime(end.year, end.month, end.day + 1);
    return [
      for (final v in visits)
        if (v.employeeName == absence.employeeName &&
            (v.status == 'planned' || v.status == 'in_progress') &&
            !v.start.isBefore(absence.start) &&
            v.start.isBefore(until))
          AffectedVisit(
            id: v.id,
            clientName: v.clientName,
            serviceName: v.serviceName,
            start: v.start,
            end: v.end,
          ),
    ]..sort((a, b) => a.start.compareTo(b.start));
  }

  final _holidays = <int, Map<String, String>>{};

  /// Loads the public holidays of [year] once; without a connection (demo) or
  /// when the API is unreachable the calendar marks weekends only.
  Future<void> loadHolidays(int year) async {
    if (!connected || _holidays.containsKey(year)) return;
    final session = currentUser;
    try {
      final loaded = await _api.holidays(year);
      if (!identical(currentUser, session)) return;
      _holidays[year] = loaded;
      notifyListeners();
    } on ApiError {
      // Retried the next time the calendar shows that year.
    }
  }

  @visibleForTesting
  void putHolidays(int year, Map<String, String> holidays) =>
      _holidays[year] = holidays;

  String? holidayName(DateTime day) => _holidays[day.year]?[apiDate(day)];

  void updateDemoAbsence(String id, bool approve) {
    if (connected) return;
    final absence = absences.firstWhere((a) => a.id == id);
    absence.status = approve ? 'approved' : 'rejected';
    notifyListeners();
  }

  /// Fetches a PDF or CSV from the API with the session token and saves it.
  Future<void> download(
    String path, {
    Json? query,
    Duration? receiveTimeout,
  }) async {
    if (!connected) {
      throw const ApiError(
        'Der Download ist nur mit verbundener API verfügbar.',
      );
    }
    await saveFile(
      await _api.download(path, query: query, receiveTimeout: receiveTimeout),
    );
  }

  /// Whether the session sees where signatures are missing and notes paper
  /// signatures.
  bool get canReviewProofs => can('leistungen.freigeben');

  final _demoSignedMonths = <String>{};
  final _demoPaperMonths = <String>{};
  final _demoAssignmentDefaults = <String, Assignments>{};
  String _demoMonthKey(String clientId, DateTime month) =>
      '$clientId|${apiMonth(month)}';

  /// The demo derives a proof from its visits; the API does it for a session.
  CareProof _demoProof(Client client, DateTime month) {
    final completed = visits.where(
      (v) =>
          v.belongsTo(client) &&
          v.status == 'completed' &&
          v.start.year == month.year &&
          v.start.month == month.month,
    );
    final key = _demoMonthKey(client.id, month);
    final unsigned = [
      for (final v in completed)
        if (!v.signature) v.id,
    ];
    final signed = _demoSignedMonths.contains(key);
    final paper = _demoPaperMonths.contains(key);
    return CareProof(
      clientId: client.id,
      clientName: client.name,
      month: DateTime(month.year, month.month),
      status: signed || paper || (completed.isNotEmpty && unsigned.isEmpty)
          ? ProofStatus.signed
          : ProofStatus.open,
      visitCount: completed.length,
      unsignedVisitIds: unsigned,
      signedAt: signed ? DateTime.now() : null,
      paperAt: paper ? DateTime.now() : null,
      assignmentDefaults:
          _demoAssignmentDefaults[client.id] ??
          (entlastung: client.assignmentSigned, verhinderung: false),
    );
  }

  /// The service proof of [client] for [month].
  Future<CareProof> careProofOf(Client client, DateTime month) async =>
      connected ? _api.careProof(client.id, month) : _demoProof(client, month);

  /// The own client signs the completed [visit] with the PNG data URL
  /// [signatureData].
  Future<void> signOwnVisit(Visit visit, String signatureData) => _saveVisit(
    visit,
    () => _api.signVisit(visit.id, signatureData),
    visit.copyWith(signature: true),
  );

  /// The own client signs the whole [month], with the [assignments] she chose
  /// if she was asked.
  Future<CareProof> signOwnMonth(
    DateTime month,
    String signatureData, {
    Assignments? assignments,
  }) async {
    final client = ownClient;
    if (client == null) throw const ApiError('Kein Kunde zugeordnet.');
    if (connected) {
      return _api.signCareProof(
        client.id,
        month,
        signatureData,
        assignments: assignments,
      );
    }
    _demoSignedMonths.add(_demoMonthKey(client.id, month));
    return _demoProof(client, month);
  }

  /// Sets which assignments are preselected when [client] signs a month; an
  /// omitted one stays as it is.
  Future<void> setAssignmentDefaults(
    Client client, {
    bool? entlastung,
    bool? verhinderung,
  }) async {
    if (connected) {
      return _api.setAssignmentDefaults(
        client.id,
        entlastung: entlastung,
        verhinderung: verhinderung,
      );
    }
    final current = _demoProof(client, DateTime.now()).assignmentDefaults!;
    _demoAssignmentDefaults[client.id] = (
      entlastung: entlastung ?? current.entlastung,
      verhinderung: verhinderung ?? current.verhinderung,
    );
  }

  /// The proofs of [month] that lack the signature or whose client took the
  /// § 45b assignment out.
  Future<ProofsToCheck> proofsToCheck(DateTime month) async {
    if (connected) return _api.proofsToCheck(month);
    return (
      open: [
        for (final c in clients)
          if (_demoProof(c, month) case final p
              when p.visitCount > 0 && p.status == ProofStatus.open)
            p,
      ],
      assignmentWithdrawn: const <CareProof>[],
    );
  }

  /// Notes, or withdraws, that the signature of the client for [month] is on
  /// paper.
  Future<void> setPaperSignature(
    String clientId,
    DateTime month, {
    required bool paper,
  }) async {
    if (connected) {
      await _api.setPaperSignature(clientId, month, paper: paper);
      return;
    }
    final key = _demoMonthKey(clientId, month);
    paper ? _demoPaperMonths.add(key) : _demoPaperMonths.remove(key);
  }

  final _demoReleased = <String>{};

  ReviewVisit _demoReview(Visit v) {
    final start = v.actualStart;
    final end = v.actualEnd;
    return ReviewVisit(
      id: v.id,
      clientName: v.clientName,
      // The demo visits carry no carer ID; the name tells carers apart.
      employeeId: v.employeeName,
      staffingPairKey: v.staffingPairKey ?? '',
      employeeName: v.employeeName,
      serviceName: v.serviceName,
      status: v.status,
      plannedStart: v.start,
      plannedEnd: v.end,
      actualStart: start,
      actualEnd: end,
      statusReason: v.statusReason,
      deviationComment: v.deviationComment,
      correctionReason: v.correctionReason,
      signed: v.signature,
      highlights: [
        if (v.status == 'cancelled' || v.status == 'missed') v.status,
        if (v.status == 'completed' &&
            start != null &&
            end != null &&
            needsDeviationComment(
              visitDeviationMinutes(
                plannedStart: v.start,
                plannedEnd: v.end,
                actualStart: start,
                stop: end,
              ),
            ))
          'deviation',
      ],
      reviewedAt: _demoReleased.contains(v.id) ? DateTime.now() : null,
      reviewedByName: _demoReleased.contains(v.id) ? userName : '',
    );
  }

  /// The visits of [day] with their plan and actual times, for the day review.
  Future<ReviewDay> visitReview(DateTime day) async {
    if (connected) return _api.visitReview(day);
    return ReviewDay(day, [
      for (final v in visits)
        if (v.start.year == day.year &&
            v.start.month == day.month &&
            v.start.day == day.day)
          _demoReview(v),
    ]);
  }

  /// Releases the [visits] to billing, each on its own.
  Future<ReleaseResult> releaseVisits(List<ReviewVisit> visits) async {
    if (connected) return _api.releaseVisits([for (final v in visits) v.id]);
    final releasable = visits.where((v) => v.canRelease).toList();
    _demoReleased.addAll(releasable.map((v) => v.id));
    return ReleaseResult(
      released: releasable.length,
      refusals: [
        for (final v in visits)
          if (!v.finished) 'Der Einsatz ist noch nicht abgeschlossen und lässt sich noch nicht freigeben.',
      ],
    );
  }

  final _demoLockedMonths = <String>{};

  /// How far [month] is reviewed and signed, and what keeps its release.
  Future<MonthOverview> monthOverview(DateTime month) async {
    if (connected) return _api.monthOverview(month);
    final inMonth = [
      for (final v in visits)
        if (v.start.year == month.year && v.start.month == month.month) v,
    ];
    final locked = _demoLockedMonths.contains(apiMonth(month));
    return MonthOverview(
      month: DateTime(month.year, month.month),
      visitCount: inMonth.length,
      reviewedCount: inMonth.where((v) => _demoReleased.contains(v.id)).length,
      locked: locked,
      proofs: [
        for (final c in clients)
          if (_demoProof(c, month) case final p when p.visitCount > 0) p,
      ],
      openVisits: [
        for (final v in inMonth)
          if (!_demoReleased.contains(v.id))
            OpenVisit(
              visitId: v.id,
              clientName: v.clientName,
              plannedStart: v.start,
              notCompleted: v.status == 'planned' || v.status == 'in_progress',
            ),
      ],
    );
  }

  /// Releases [month] for billing, or refuses while something is open.
  Future<MonthRelease> releaseMonth(DateTime month) async {
    if (connected) return _api.releaseMonth(month);
    final overview = await monthOverview(month);
    if (!overview.releasable) {
      throw const ApiError(
        'Der Monat lässt sich noch nicht freigeben.',
        status: 409,
        reason: 'month_open',
      );
    }
    _demoLockedMonths.add(apiMonth(month));
    return MonthRelease(locked: overview.proofs.length);
  }

  /// Sets the actual times of [visit] in the day review, which takes back its
  /// release.
  Future<void> correctReviewedTimes(
    ReviewVisit visit, {
    required DateTime start,
    required DateTime end,
    required String reason,
    String lockedMonthReason = '',
  }) async {
    if (connected) {
      return _api.correctReviewedTimes(
        visit.id,
        start: start,
        end: end,
        reason: reason,
        lockedMonthReason: lockedMonthReason,
      );
    }
    _demoReleased.remove(visit.id);
    final demo = visits.firstWhere((v) => v.id == visit.id);
    return correctVisitTimes(demo, start: start, end: end, reason: reason);
  }

  Future<BillingRunPreview> billingRunPreview(DateTime month) =>
      _api.billingRunPreview(month);

  /// Whether the session may generate and issue a month's invoices at once.
  bool get canRunBilling =>
      can('rechnungen.erstellen') && can('rechnungen.ausstellen');

  /// Bills the clients and reloads in the background, so the invoices the run
  /// created show up without holding back its result.
  Future<BillingRunResult> runBilling(
    DateTime month,
    List<String> clientIds,
  ) async {
    final result = await _api.runBilling(month, clientIds);
    unawaited(refresh().catchError((Object _) {}));
    return result;
  }

  /// Saves the issued invoices of [month] to one payer, or to the
  /// self-payers with [payerKey] `private`, as a PDF or ZIP bundle.
  Future<void> downloadBillingBundle(
    DateTime month,
    String payerKey, {
    required bool zip,
  }) => download(
    '/invoices/billing-run/bundle',
    query: {
      'month': apiMonth(month),
      'payer': payerKey,
      'format': zip ? 'zip' : 'pdf',
    },
    receiveTimeout: slowRequest,
  );

  /// Saves the digitally signed service proofs of [month] across all payers
  /// as one PDF.
  Future<void> downloadSignedProofs(DateTime month) => download(
    '/invoices/billing-run/proofs.pdf',
    query: {'month': apiMonth(month)},
    receiveTimeout: slowRequest,
  );

  /// Hands [file] to the platform, also without a connection: the exports
  /// the app builds from its loaded lists need no API.
  @override
  Future<ImportPreview> importPreview(
    ImportKind kind, {
    required String fileName,
    required Uint8List bytes,
    Map<String, String> mapping = const {},
    String? presetId,
    String? sheet,
  }) => _api.importPreview(
    kind,
    fileName: fileName,
    bytes: bytes,
    mapping: mapping,
    presetId: presetId,
    sheet: sheet,
  );

  @override
  Future<ImportResult> importRun(
    ImportKind kind, {
    required String fileName,
    required Uint8List bytes,
    required Map<String, String> mapping,
    String? presetId,
    String? sheet,
  }) async {
    final result = await _api.runImport(
      kind,
      fileName: fileName,
      bytes: bytes,
      mapping: mapping,
      presetId: presetId,
      sheet: sheet,
    );
    // The import succeeded even if the list reload fails; the next refresh
    // then shows the new records.
    try {
      await refresh();
    } on ApiError {
      // Keep the result the server already confirmed.
    }
    return result;
  }

  @override
  Future<List<ImportPreset>> importPresets(ImportKind kind) =>
      _api.importPresets(kind);

  @override
  Future<ImportPreset> importSavePreset({
    required ImportKind kind,
    required String name,
    required Map<String, String> mapping,
    bool overwrite = false,
  }) => _api.saveImportPreset(
    kind: kind,
    name: name,
    mapping: mapping,
    overwrite: overwrite,
  );

  @override
  Future<void> importDeletePreset(String id) => _api.deleteImportPreset(id);

  Future<void> saveFile(Download file) async {
    try {
      await _saver(file);
    } on Exception {
      throw const ApiError('Die Datei konnte nicht gespeichert werden.');
    }
  }

  /// Stores the rate valid from [validFrom]. The server reprices trips that are
  /// not on a statement yet, so the trips are reloaded as well.
  Future<void> setMileageRate(DateTime validFrom, int rateCents) async {
    if (!connected) {
      mileageRates
        ..removeWhere((r) => r.validFrom == validFrom)
        ..add(MileageRate(validFrom: validFrom, rateCents: rateCents))
        ..sort((a, b) => b.validFrom.compareTo(a.validFrom));
      final today = DateTime.now();
      mileageRateCents =
          mileageRates
              .where((r) => !r.validFrom.isAfter(today))
              .firstOrNull
              ?.rateCents ??
          defaultMileageRateCents;
      notifyListeners();
      return;
    }
    await _save(
      'mileage-rate',
      () async {
        await _api.setMileageRate(validFrom, rateCents);
        return (await _api.mileageRates(), await _api.trips());
      },
      (reloaded) {
        _replaceAll(mileageRates, reloaded.$1.items);
        mileageRateCents = reloaded.$1.current;
        _replaceAll(trips, reloaded.$2);
      },
    );
  }

  final Map<String, List<TripCorrection>> _demoCorrections = {};

  Future<List<TripCorrection>> tripCorrections(String tripId) async => connected
      ? _api.tripCorrections(tripId)
      : _demoCorrections[tripId] ?? const [];

  Future<void> correctTrip(Trip trip, double km, String reason) async {
    if (connected) {
      return _save(
        trip.id,
        () => _api.correctTrip(trip.id, km, reason),
        (updated) => _replace(trips, (t) => t.id == trip.id, updated),
      );
    }
    (_demoCorrections[trip.id] ??= []).add(
      TripCorrection(
        at: DateTime.now(),
        userName: userName,
        oldKm: trip.km,
        newKm: km,
        reason: reason,
      ),
    );
    _replace(
      trips,
      (t) => t.id == trip.id,
      Trip(
        id: trip.id,
        employeeName: trip.employeeName,
        date: trip.date,
        from: trip.from,
        to: trip.to,
        km: km,
        source: 'manual',
        status: 'complete',
      ),
    );
    notifyListeners();
  }

  Future<void> generateStatement(Employee employee, DateTime month) async {
    if (connected) {
      return _save(
        'statement-new',
        () => _api.generateStatement(employee.id, month),
        (created) => statements.insert(0, created),
      );
    }
    final km = trips
        .where(
          (t) =>
              t.employeeName == employee.name &&
              t.date.year == month.year &&
              t.date.month == month.month,
        )
        .fold<double>(0, (sum, t) => sum + t.km);
    statements.insert(
      0,
      TravelStatement(
        id: 'ts${statements.length + 1}-${month.year}-${month.month}',
        employeeId: employee.id,
        employeeName: employee.name,
        period: monthDe(month),
        km: km,
        status: 'draft',
      ),
    );
    notifyListeners();
  }

  Future<void> submitStatement(String id) => _changeStatement(
    id,
    () => _api.submitStatement(id),
    (s) => s.status = 'submitted',
  );

  Future<void> approveStatement(String id) => _changeStatement(
    id,
    () => _api.approveStatement(id),
    (s) => s.status = 'approved',
  );

  Future<void> rejectStatement(String id, String reason) =>
      _changeStatement(id, () => _api.rejectStatement(id, reason), (s) {
        s.status = 'rejected';
        s.note = reason;
      });

  Future<void> _changeStatement(
    String id,
    Future<TravelStatement> Function() request,
    void Function(TravelStatement) demoChange,
  ) async {
    if (connected) {
      return _save(
        id,
        request,
        (updated) => _replace(statements, (s) => s.id == id, updated),
      );
    }
    demoChange(statements.firstWhere((s) => s.id == id));
    notifyListeners();
  }

  Future<void> loadInvoice(String id) async {
    if (!connected) return;
    await _save(
      id,
      () => _api.invoice(id),
      (updated) => _replace(invoices, (i) => i.id == id, updated),
    );
  }

  Future<void> loadSchedule(DateTime monday) async {
    if (!connected) return;
    await _save('schedule', () => _api.schedule(monday), (week) {
      _replaceAll(assignments, week.assignments);
      planReminder = week.reminder;
      scheduleWeek = monday;
    });
  }

  /// Issues the draft. A [splitBudget] also loads the private invoice the
  /// API issued for the part the budget does not cover.
  Future<void> issueInvoice(
    String id, {
    bool confirmUnsigned = false,
    bool confirmAssignment = false,
    bool splitBudget = false,
    String? overrideReason,
  }) async {
    if (connected) {
      return _save(
        id,
        () async {
          final issued = await _api.issueInvoice(
            id,
            confirmUnsigned: confirmUnsigned,
            confirmAssignment: confirmAssignment,
            splitBudget: splitBudget,
            overrideReason: overrideReason,
          );
          final privateId = issued.splitInvoiceId;
          return (
            issued: issued,
            private: privateId == null ? null : await _api.invoice(privateId),
          );
        },
        (result) {
          _replace(invoices, (i) => i.id == id, result.issued);
          if (result.private case final private?) invoices.insert(0, private);
        },
      );
    }

    final inv = invoices.firstWhere((x) => x.id == id);
    if (inv.status != 'draft') return;
    inv.issuedAt = DateTime.now();
    inv.status = 'issued';
    if (inv.number == '—') {
      final count = invoices.where((i) => i.number.startsWith('RE-')).length;
      inv.number =
          'RE-${DateTime.now().year}-${(count + 1).toString().padLeft(4, '0')}';
    }
    notifyListeners();
  }

  /// What an invoice for [client] and [month] would bill. The demo answers with
  /// a fixed sample because it has no completed visits.
  Future<BillablePreview> previewInvoice(Client client, DateTime month) async {
    if (!connected) return demoBillablePreview;
    final session = currentUser;
    final preview = await _api.billablePreview(
      clientId: client.id,
      start: _monthStart(month),
      end: _monthEnd(month),
    );
    if (!identical(currentUser, session)) {
      throw const ApiError('Die Sitzung wurde gewechselt.');
    }
    return preview;
  }

  /// Creates the draft for [client] and [month] and adds it to the list.
  Future<Invoice> createInvoice(Client client, DateTime month) async {
    Invoice? created;
    if (connected) {
      await _save(
        'invoice-new',
        () => _api.generateInvoice(
          clientId: client.id,
          start: _monthStart(month),
          end: _monthEnd(month),
        ),
        (invoice) => invoices.insert(0, created = invoice),
      );
    } else {
      created = Invoice(
        id: 'inv${invoices.length + 1}',
        number: '—',
        clientId: client.id,
        clientName: client.name,
        payerName: client.payer,
        periodStart: _monthStart(month),
        periodEnd: _monthEnd(month),
        status: 'draft',
        lines: demoBillablePreview.lines,
      );
      invoices.insert(0, created);
      notifyListeners();
    }
    return created ?? (throw const ApiError('Die Sitzung wurde gewechselt.'));
  }

  /// Cancels an issued or paid invoice. The credit note joins the list and the
  /// original stays as `cancelled`.
  Future<void> cancelInvoice(String id, String reason) async {
    void apply(Invoice creditNote) {
      invoices.firstWhere((i) => i.id == id).status = 'cancelled';
      dunning.removeWhere((item) => item.invoiceId == id);
      invoices.insert(0, creditNote);
    }

    if (connected) {
      return _save(id, () => _api.cancelInvoice(id, reason), apply);
    }
    final inv = invoices.firstWhere((x) => x.id == id);
    final count = invoices.where((i) => i.number.startsWith('ST-')).length;
    apply(
      Invoice(
        id: 'inv${invoices.length + 1}',
        number:
            'ST-${DateTime.now().year}-${(count + 1).toString().padLeft(4, '0')}',
        clientName: inv.clientName,
        payerName: inv.payerName,
        periodStart: inv.periodStart,
        periodEnd: inv.periodEnd,
        status: 'issued',
        issuedAt: DateTime.now(),
        lines: [
          for (final l in inv.lines)
            InvoiceLine(
              'Storno: ${l.description}',
              -l.minutes,
              l.unitPriceCents,
              visits: l.visits == null ? null : -l.visits!,
            ),
        ],
      ),
    );
    notifyListeners();
  }

  static DateTime _monthStart(DateTime month) =>
      DateTime(month.year, month.month);
  static DateTime _monthEnd(DateTime month) =>
      DateTime(month.year, month.month + 1, 0);

  /// Overdue invoices with their dunning state: from the API when connected,
  /// derived from the local invoices in demo mode.
  List<DunningItem> get dunningItems {
    final items = connected
        ? dunning
        : [
            for (final invoice in invoices)
              if (invoice.status == 'issued' && invoice.daysOverdue > 0)
                DunningItem.fromInvoice(invoice),
          ];
    return [...items]..sort((a, b) => b.daysOverdue.compareTo(a.daysOverdue));
  }

  /// True while a Mahnlauf escalates invoices one by one.
  /// Stores the fee in cents for each dunning level; it applies to the next
  /// escalation, earlier fees stay as charged.
  Future<void> setDunningFees(List<int> fees) async {
    if (!connected) {
      dunningFees = List.of(fees);
      notifyListeners();
      return;
    }
    await _save(
      'dunning-fees',
      () => _api.setDunningFees(fees),
      (saved) => dunningFees = saved,
    );
  }

  /// Stores the numbers of the DATEV posting batch; the next export uses them.
  Future<void> setDatevSettings(DatevSettings settings) async {
    if (!connected) {
      datevSettings = settings;
      notifyListeners();
      return;
    }
    await _save(
      'datev-settings',
      () => _api.setDatevSettings(settings),
      (saved) => datevSettings = saved,
    );
  }

  /// Stores the tenant's name, address and contact. The API validates them;
  /// a refusal is thrown as [ApiError].
  Future<void> saveTenantProfile(TenantProfile profile) async {
    void apply(TenantProfile saved) {
      tenantProfile = saved;
      tenant = saved.name;
    }

    if (!connected) {
      apply(profile);
      notifyListeners();
      return;
    }
    await _save('tenant-profile', () => _api.saveTenantProfile(profile), apply);
  }

  /// Sets the full-time weekly hours of the tenant. The API allows 10 to 48
  /// hours; a refusal is thrown as [ApiError].
  Future<void> saveFullTimeHours(double hours) async {
    if (!connected) {
      tenantProfile = tenantProfile.copyWith(fullTimeWeeklyHours: hours);
      notifyListeners();
      return;
    }
    await _save(
      'full-time-hours',
      () => _api.saveFullTimeHours(hours),
      (saved) => tenantProfile = saved,
    );
  }

  /// Sets the day by which carried-over vacation must be taken; a refusal is
  /// thrown as [ApiError].
  Future<void> saveVacationCarryoverCutoff(int month, int day) async {
    if (!connected) {
      tenantProfile = tenantProfile.copyWith(
        vacationCarryoverCutoffMonth: month,
        vacationCarryoverCutoffDay: day,
      );
      notifyListeners();
      return;
    }
    await _save(
      'vacation-carryover-cutoff',
      () => _api.saveVacationCarryoverCutoff(month, day),
      (saved) => tenantProfile = saved,
    );
  }

  /// Stores the details printed on invoices and dunning letters. The API
  /// validates them; a refusal is thrown as [ApiError].
  Future<void> saveBillingDetails(BillingDetails details) async {
    if (!connected) {
      billing = details;
      notifyListeners();
      return;
    }
    await _save(
      'billing-details',
      () => _api.saveBillingDetails(details),
      (saved) => billing = saved,
    );
  }

  bool dunningRunActive = false;

  /// Escalates [invoiceId] from [fromLevel], the level the user saw. Returns
  /// false when the invoice no longer sits at that level; the list is then
  /// reloaded and nothing was sent.
  Future<bool> escalateDunning(
    String invoiceId, {
    required int fromLevel,
    String note = '',
  }) async {
    if (connected) {
      var applied = true;
      await _save(
        invoiceId,
        () async {
          try {
            await _api.escalateDunning(
              invoiceId,
              fromLevel: fromLevel,
              note: note,
            );
          } on ApiError catch (error) {
            if (error.status != 409) rethrow;
            applied = false;
          }
          return _api.dunning();
        },
        (overview) {
          _replaceAll(dunning, overview.items);
          dunningFees = overview.fees;
        },
      );
      return applied;
    }
    final invoice = invoices.firstWhere((i) => i.id == invoiceId);
    if (invoice.dunningLevel != fromLevel ||
        invoice.dunningLevel >= defaultDunningFees.length) {
      return false;
    }
    invoice.dunningLevel++;
    invoice.lastReminderAt = DateTime.now();
    notifyListeners();
    return true;
  }

  /// Sends the first reminder for every invoice that has none yet and returns
  /// how many were sent. Each invoice is checked against the current list right
  /// before it is sent, so one escalated in the meantime is skipped.
  Future<int> runDunning() async {
    if (dunningRunActive) {
      throw const ApiError('Der Mahnlauf läuft bereits.');
    }
    final session = currentUser;
    dunningRunActive = true;
    notifyListeners();
    var sent = 0;
    try {
      final ids = [
        for (final item in dunningItems)
          if (item.level == 0 && !item.blocked) item.invoiceId,
      ];
      for (final id in ids) {
        if (!identical(currentUser, session)) break;
        final current = dunningItems.where((i) => i.invoiceId == id);
        if (current.isEmpty ||
            current.first.level != 0 ||
            current.first.blocked) {
          continue;
        }
        if (await escalateDunning(id, fromLevel: 0)) sent++;
      }
    } finally {
      dunningRunActive = false;
      notifyListeners();
    }
    return sent;
  }

  /// Books what the payment dialog collected: a payment, a cut, or both.
  Future<void> bookPayment(String id, PaymentEntry entry) async {
    final bookings = entry.bookings;
    if (connected) {
      return _save(
        id,
        () async {
          late Invoice updated;
          for (final b in bookings) {
            updated = await _api.bookPayment(id, b);
          }
          return updated;
        },
        (updated) {
          _replace(invoices, (i) => i.id == id, updated);
          if (updated.openCents == 0) {
            dunning.removeWhere((item) => item.invoiceId == id);
          }
        },
      );
    }
    final inv = invoices.firstWhere((x) => x.id == id)
      ..payments.addAll(bookings);
    if (inv.openCents == 0) {
      inv.status = 'paid';
      inv.paidAt = entry.date;
    }
    notifyListeners();
  }

  /// Moves the whole open amount of [id] onto the next invoice for the same
  /// recipient. The invoice is paid and carried afterwards.
  Future<void> carryOver(String id) async {
    final today = DateTime.now();
    if (connected) {
      return _save(
        id,
        () => _api.bookPayment(
          id,
          InvoicePayment(
            id: '',
            kind: 'carryover',
            date: today,
            amountCents: 0,
          ),
        ),
        (updated) {
          _replace(invoices, (i) => i.id == id, updated);
          dunning.removeWhere((item) => item.invoiceId == id);
        },
      );
    }
    final inv = invoices.firstWhere((x) => x.id == id);
    inv.payments.add(
      InvoicePayment(
        id: 'demo-${today.microsecondsSinceEpoch}-carryover',
        kind: 'carryover',
        date: today,
        amountCents: inv.openCents,
      ),
    );
    inv.status = 'paid';
    inv.paidAt = today;
    dunning.removeWhere((item) => item.invoiceId == id);
    notifyListeners();
  }

  /// Moves the payment date of an issued invoice to [dueDate]; the
  /// first date stays on record as the original.
  Future<void> moveDueDate(String id, DateTime dueDate, String note) async {
    if (connected) {
      return _save(
        id,
        () => _api.moveDueDate(id, dueDate, note),
        (updated) => _replace(invoices, (i) => i.id == id, updated),
      );
    }
    final inv = invoices.firstWhere((x) => x.id == id);
    inv.originalDueDate ??= inv.dueDate;
    inv.serverDueDate = dueDate;
    notifyListeners();
  }

  /// Blocks [id] from dunning until [until], or without an end date.
  Future<void> setDunningBlock(
    String id,
    String reason,
    DateTime? until,
  ) async {
    if (connected) {
      return _save(
        id,
        () async => (
          await _api.setDunningBlock(id, reason, until),
          await _api.dunning(),
        ),
        (result) {
          _replace(invoices, (i) => i.id == id, result.$1);
          _replaceAll(dunning, result.$2.items);
        },
      );
    }
    invoices.firstWhere((x) => x.id == id).dunningBlock = DunningBlock(
      reason: reason,
      until: until,
    );
    notifyListeners();
  }

  /// Lifts the Mahnsperre of [id].
  Future<void> clearDunningBlock(String id) async {
    if (connected) {
      return _save(
        id,
        () async => (await _api.clearDunningBlock(id), await _api.dunning()),
        (result) {
          _replace(invoices, (i) => i.id == id, result.$1);
          _replaceAll(dunning, result.$2.items);
        },
      );
    }
    invoices.firstWhere((x) => x.id == id).dunningBlock = null;
    notifyListeners();
  }

  /// Deletes a wrong booking; a paid invoice reopens.
  Future<void> deletePayment(String id, String paymentId) async {
    if (connected) {
      return _save(
        id,
        () => _api.deletePayment(id, paymentId),
        (updated) => _replace(invoices, (i) => i.id == id, updated),
      );
    }
    final inv = invoices.firstWhere((x) => x.id == id);
    inv.payments.removeWhere((p) => p.id == paymentId);
    if (inv.status == 'paid') {
      inv.status = 'issued';
      inv.paidAt = null;
    }
    notifyListeners();
  }

  final Map<String, List<EmployeeWage>> _demoWages = {};

  /// The wage history of [employeeId], newest first; kept in memory offline.
  Future<List<EmployeeWage>> employeeWages(String employeeId) async => connected
      ? _api.employeeWages(employeeId)
      : _sortedWages(_demoWages[employeeId] ?? const []);

  Future<List<EmployeeWage>> saveEmployeeWage(
    String employeeId,
    EmployeeWage wage,
  ) async {
    if (connected) {
      await _api.saveEmployeeWage(employeeId, wage);
      return _api.employeeWages(employeeId);
    }
    final wages = _demoWages[employeeId] ??= [];
    wages.removeWhere((w) => w.validFrom == wage.validFrom);
    wages.add(
      EmployeeWage(
        id: const Uuid().v4(),
        validFrom: wage.validFrom,
        hourlyCents: wage.hourlyCents,
        allowance45bCents: wage.allowance45bCents,
        monthlyCents: wage.monthlyCents,
      ),
    );
    return _sortedWages(wages);
  }

  Future<List<EmployeeWage>> deleteEmployeeWage(
    String employeeId,
    String wageId,
  ) async {
    if (connected) {
      await _api.deleteEmployeeWage(employeeId, wageId);
      return _api.employeeWages(employeeId);
    }
    final wages = _demoWages[employeeId] ??= [];
    wages.removeWhere((w) => w.id == wageId);
    return _sortedWages(wages);
  }

  static List<EmployeeWage> _sortedWages(List<EmployeeWage> wages) =>
      wages.toList()..sort((a, b) => b.validFrom.compareTo(a.validFrom));

  /// The adjustments of [clientId]'s account of [year]; none offline.
  Future<List<BudgetAdjustment>> budgetAdjustments(String clientId, int year) =>
      connected
      ? _api.budgetAdjustments(clientId, year)
      : Future.value(const []);

  /// Enters [adjustment] and reloads the clients, whose budget summary
  /// changes with it.
  Future<List<BudgetAdjustment>> addBudgetAdjustment(
    String clientId,
    BudgetAdjustment adjustment,
  ) => _adjustBudget(
    clientId,
    () => _api.addBudgetAdjustment(clientId, adjustment),
  );

  Future<List<BudgetAdjustment>> deleteBudgetAdjustment(
    String clientId,
    String id,
  ) => _adjustBudget(clientId, () => _api.deleteBudgetAdjustment(clientId, id));

  Future<List<BudgetAdjustment>> _adjustBudget(
    String clientId,
    Future<List<BudgetAdjustment>> Function() request,
  ) async {
    var adjustments = const <BudgetAdjustment>[];
    await _save(
      'budget-$clientId',
      () async => (adjustments: await request(), clients: await _api.clients()),
      (result) {
        adjustments = result.adjustments;
        _replaceAll(clients, result.clients);
      },
    );
    return adjustments;
  }

  Future<void> startVisit(
    String id, {
    DateTime? startedAt,
    double? lat,
    double? lng,
    double? accuracy,
  }) async {
    if (connected) {
      return _submit(id, VisitAction.checkIn, {
        'timestamp': ?startedAt?.toUtc().toIso8601String(),
        'lat': ?lat,
        'lng': ?lng,
        'accuracy': ?accuracy,
      });
    }
    final v = visits.firstWhere((x) => x.id == id);
    v.status = 'in_progress';
    notifyListeners();
  }

  Future<void> completeVisit(
    String id, {
    String notes = '',
    String? signatureData,
    String? deviationComment,
    DateTime? stoppedAt,
    double? lat,
    double? lng,
    double? accuracy,
  }) async {
    if (connected) {
      return _submit(id, VisitAction.checkOut, {
        'timestamp': ?stoppedAt?.toUtc().toIso8601String(),
        'notes': notes,
        'signatureData': ?signatureData,
        'deviationComment': ?deviationComment,
        'lat': ?lat,
        'lng': ?lng,
        'accuracy': ?accuracy,
      });
    }
    final v = visits.firstWhere((x) => x.id == id);
    v.status = 'completed';
    v.signature = true;
    v.notes = notes;
    notifyListeners();
  }

  /// The visit [id] as the API shows it to this login, or null where it is
  /// refused or unknown. Without a server it comes from the loaded visits.
  Future<Visit?> visitDetail(String id) async {
    if (!connected) return visits.where((v) => v.id == id).firstOrNull;
    try {
      return await _api.visit(id);
    } on ApiError {
      return null;
    }
  }

  /// Saves the carer's Besonderheit of [id] on its own: queued like a
  /// check-out, so it survives a missing network. Without a server (demo) it
  /// is only stored on the visit.
  Future<void> saveVisitNotes(String id, String notes) async {
    if (connected) {
      return _submit(id, VisitAction.notes, {'notes': notes.trim()});
    }
    final index = visits.indexWhere((x) => x.id == id);
    visits[index] = visits[index].copyWith(
      notes: notes.trim(),
      notesAt: DateTime.now(),
    );
    notifyListeners();
  }

  /// Adds a photo or voice memo to a visit: queued with the file kept on the
  /// device, then sent when the network allows. Without a server (demo) it is
  /// only listed.
  Future<void> attachFile(
    String visitId, {
    required AttachmentKind kind,
    required String filename,
    required Uint8List bytes,
  }) async {
    if (!connected) {
      _attachments
          .putIfAbsent(visitId, () => [])
          .add(
            AttachmentInfo(
              id: const Uuid().v4(),
              kind: kind,
              filename: filename,
              sizeBytes: bytes.length,
              createdAt: DateTime.now(),
            ),
          );
      notifyListeners();
      return;
    }
    await _submit(visitId, VisitAction.attachment, {
      'kind': kind.name,
      'filename': filename,
    }, file: bytes);
  }

  Future<void> loadAttachments(String visitId) async {
    if (!connected) return;
    await _save(
      'attachments-$visitId',
      () => _api.attachments(visitId),
      (items) => _attachments[visitId] = items,
    );
  }

  /// The personnel sheet of one employee as a PDF for the tax adviser.
  Future<Download> personnelSheetPdf(String employeeId) =>
      _api.download('/employees/$employeeId/personnel-sheet.pdf');

  /// The personnel sheets of the given employees as one CSV file, a row each.
  Future<Download> personnelSheetsCsv(List<String> employeeIds) =>
      _api.download(
        '/employees/personnel-sheets.csv',
        query: {'team': 'all', 'active': 'all', 'ids': employeeIds.join(',')},
      );

  /// Fetches one stored photo or voice memo, to show or play it in the app.
  Future<Download> attachmentFile(String visitId, String attachmentId) =>
      _api.download('/visits/$visitId/attachments/$attachmentId');

  Future<Uint8List> attachmentBytes(
    String visitId,
    String attachmentId,
  ) async => (await attachmentFile(visitId, attachmentId)).bytes;

  /// Records a check-in or check-out in the persistent queue, shows its effect
  /// at once and sends it when the network allows. A refusal that comes back
  /// immediately is thrown, so the user sees it where they acted.
  Future<void> _submit(
    String id,
    VisitAction action,
    Json payload, {
    Uint8List? file,
  }) async {
    final visit = visits.where((v) => v.id == id).firstOrNull;
    if (visit == null || currentUser == null) {
      throw const ApiError('Der Einsatz ist auf diesem Gerät nicht geladen.');
    }
    return _enqueue(
      QueuedMutation(
        key: const Uuid().v4(),
        action: action,
        visitId: id,
        clientName: visit.clientName,
        visitStart: visit.start,
        payload: {
          'timestamp': DateTime.now().toUtc().toIso8601String(),
          ...payload,
        },
        queuedAt: DateTime.now(),
      ),
      file: file,
    );
  }

  /// Queues [mutation], shows its effect and sends it when the network allows.
  /// [lock] keeps a second change of the same thing out meanwhile.
  Future<void> _enqueue(
    QueuedMutation mutation, {
    Uint8List? file,
    String? lock,
  }) async {
    final id = lock ?? mutation.visitId;
    final user = currentUser!;
    if (!_pending.add(id)) {
      throw const ApiError('Diese Änderung wird bereits gespeichert.');
    }
    try {
      if (file != null && !await _store.saveFile(user.id, mutation.key, file)) {
        throw const ApiError(
          'Die Datei passt nicht mehr in den Speicher dieses Geräts. '
          'Bitte zuerst die Synchronisation abwarten.',
        );
      }
      queue.add(mutation);
      _overlayQueue();
      notifyListeners();
      await _persist(user);
      if (online) await syncNow();
      final refused = conflicts
          .where((c) => c.mutation.key == mutation.key)
          .firstOrNull;
      if (refused != null && identical(currentUser, user)) {
        conflicts.remove(refused);
        await _persist(user);
        throw ApiError(
          refused.reasonLabel,
          status: 409,
          reason: refused.reason,
        );
      }
    } finally {
      if (identical(currentUser, user)) {
        _pending.remove(id);
        notifyListeners();
      }
    }
  }

  /// Signs the approved [statement] with the PNG data URL [signatureData].
  /// Without a connection the signature is queued, the statement counts as
  /// signed at once and the server hears of it, with the day it was signed,
  /// as soon as the network is back.
  Future<void> signStatement(
    TravelStatement statement,
    String signatureData,
  ) async {
    if (!connected) {
      statement
        ..signatureState = 'signed'
        ..signedAt = DateTime.now();
      notifyListeners();
      return;
    }
    if (currentUser == null) {
      throw const ApiError('Nicht angemeldet.');
    }
    await _enqueue(
      QueuedMutation(
        key: const Uuid().v4(),
        action: VisitAction.statementSignature,
        visitId: statement.id,
        clientName: 'Fahrtkosten ${statement.period}',
        visitStart: statement.month ?? DateTime.now(),
        payload: {
          'timestamp': DateTime.now().toUtc().toIso8601String(),
          'signature': signatureData,
        },
        queuedAt: DateTime.now(),
      ),
    );
  }

  /// The approved statements of the signed-in employee that still wait for
  /// their signature.
  List<TravelStatement> get statementsToSign {
    final employeeId = currentUser?.employeeId;
    return [
      for (final s in statements)
        if (s.signatureOpen && (!connected || s.employeeId == employeeId)) s,
    ];
  }

  /// The trips of [statement]: its employee's complete trips of its month.
  List<Trip> tripsOf(TravelStatement statement) {
    final month = statement.month;
    if (month == null) return const [];
    return [
      for (final t in trips)
        if (t.employeeName == statement.employeeName &&
            t.status == 'complete' &&
            t.date.year == month.year &&
            t.date.month == month.month)
          t,
    ];
  }

  /// Applies the queued captures to the visits as they were loaded, so the
  /// user keeps seeing what they did while the server has not heard of it.
  void _overlayQueue() {
    for (final mutation in queue) {
      if (mutation.action == VisitAction.statementSignature) {
        final signed = statements
            .where((s) => s.id == mutation.visitId)
            .firstOrNull;
        if (signed != null) {
          signed
            ..signatureState = 'signed'
            ..signedAt = DateTime.parse(mutation.payload['timestamp'] as String)
                .toLocal();
        }
        continue;
      }
      if (mutation.isWorkDay) {
        _overlayWorkDay(mutation);
        continue;
      }
      final index = visits.indexWhere((v) => v.id == mutation.visitId);
      if (index < 0) continue;
      final visit = visits[index];
      final at = DateTime.parse(mutation.payload['timestamp'] as String)
          .toLocal();
      visits[index] = switch (mutation.action) {
        VisitAction.checkIn when visit.status == 'planned' => visit.copyWith(
          status: 'in_progress',
          actualStart: at,
        ),
        VisitAction.checkOut when visit.status != 'completed' => visit.copyWith(
          status: 'completed',
          actualEnd: at,
          notes: mutation.payload['notes'] as String?,
          signature: mutation.payload['signatureData'] != null,
          signatureData: mutation.payload['signatureData'] as String?,
          deviationComment: mutation.payload['deviationComment'] as String?,
        ),
        VisitAction.notes => visit.copyWith(
          notes: mutation.payload['notes'] as String?,
          notesAt: at,
          notesBy: currentUser?.name,
        ),
        _ => visit,
      };
    }
  }

  void _overlayWorkDay(QueuedMutation mutation) {
    if (mutation.action == VisitAction.workDayStart) {
      workDay = WorkDay(
        id: mutation.visitId,
        startedAt: mutation.enteredStart ?? mutation.capturedAt,
        startOrt: mutation.payload['startOrt'] as String,
        backfilled: mutation.enteredStart != null,
      );
    } else if (workDay case final day? when day.id == mutation.visitId) {
      workDay = day.endedOn(mutation.capturedAt);
    }
  }

  Future<void> _persist(ApiUser user) => _store.save(user.id, queue, conflicts);

  StreamSubscription<bool>? _network;
  bool _deviceReachable = true;
  Timer? _syncRetry;

  /// Pauses retries when the device is offline and sends the queue as soon
  /// as it reports a connection again.
  void watchConnectivity(Stream<bool> reachable) {
    _network?.cancel();
    _network = reachable.listen((up) {
      _deviceReachable = up;
      if (!up || queue.isEmpty) online = up;
      notifyListeners();
      if (!up) {
        _syncRetry?.cancel();
      } else if (connected) {
        unawaited(syncNow());
      }
    });
  }

  @override
  void dispose() {
    _network?.cancel();
    _syncRetry?.cancel();
    super.dispose();
  }

  Future<void>? _draining;

  /// Sends the queue in order. Calls made while a run is active join it.
  Future<void> syncNow() {
    if (!connected) {
      _demoPending = 0;
      notifyListeners();
      return Future.value();
    }
    _syncRetry?.cancel();
    return _draining ??= _drain().whenComplete(() => _draining = null);
  }

  Future<void> _drain() async {
    final user = currentUser!;
    while (queue.isNotEmpty && identical(currentUser, user)) {
      final mutation = queue.first;
      try {
        await _send(mutation, user);
        if (!identical(currentUser, user)) return;
        online = _deviceReachable;
      } on ApiError catch (error) {
        if (!identical(currentUser, user)) return;
        if (!_isRefusal(error)) {
          online = _deviceReachable && error.status != null;
          // The API can recover without a change in the device's network.
          if (_deviceReachable && error.status != 401) {
            _syncRetry = Timer(const Duration(seconds: 5), () {
              unawaited(syncNow());
            });
          }
          notifyListeners();
          return;
        }
        conflicts.add(
          SyncConflict(
            mutation: mutation,
            reason: error.reason ?? 'rejected',
            message: error.message,
            detectedAt: DateTime.now(),
          ),
        );
        await _store.deleteFile(user.id, mutation.key);
        if (mutation.action == VisitAction.statementSignature) {
          await _reloadStatements();
        } else if (mutation.isWorkDay) {
          _refuseEndOf(mutation);
          await _reloadWorkDay(user);
        } else {
          await _reloadVisit(mutation.visitId);
        }
      }
      queue.remove(mutation);
      _overlayQueue();
      await _persist(user);
      notifyListeners();
    }
  }

  /// Takes the end of a refused start out of the queue: the server knows no
  /// day it could end.
  void _refuseEndOf(QueuedMutation start) {
    if (start.action != VisitAction.workDayStart) return;
    final ends = queue
        .where((m) => m != start && m.visitId == start.visitId)
        .toList();
    for (final end in ends) {
      queue.remove(end);
      conflicts.add(
        SyncConflict(
          mutation: end,
          reason: 'start_refused',
          message: 'Der Start dieses Arbeitstags wurde nicht übernommen.',
          detectedAt: _now(),
        ),
      );
    }
  }

  Future<void> _send(QueuedMutation mutation, ApiUser user) async {
    if (mutation.isWorkDay) {
      final day = await _api.sendWorkDay(mutation, _now());
      if (!identical(currentUser, user)) return;
      workDay = day;
      // An end captured without a network only knows the local id.
      for (final (i, queued) in queue.indexed) {
        if (queued != mutation && queued.visitId == mutation.visitId) {
          queue[i] = queued.forWorkDay(day.id);
        }
      }
      return;
    }
    if (mutation.action == VisitAction.statementSignature) {
      final statement = await _api.sendStatementSignature(mutation);
      if (identical(currentUser, user)) {
        _replace(statements, (s) => s.id == mutation.visitId, statement);
      }
      return;
    }
    if (mutation.action != VisitAction.attachment) {
      final visit = await _api.sendVisitMutation(mutation);
      if (identical(currentUser, user)) {
        _replace(visits, (v) => v.id == mutation.visitId, visit);
      }
      return;
    }
    final bytes = await _store.loadFile(user.id, mutation.key);
    if (bytes == null) {
      throw const ApiError(
        'Die Datei ist auf diesem Gerät nicht mehr vorhanden.',
        status: 410,
      );
    }
    final sent = await _api.sendAttachment(mutation, bytes);
    if (!identical(currentUser, user)) return;
    _attachments.putIfAbsent(mutation.visitId, () => []).add(sent);
    await _store.deleteFile(user.id, mutation.key);
  }

  /// The server answered and said no, as opposed to not answering: retrying
  /// the same request cannot succeed.
  bool _isRefusal(ApiError error) {
    final status = error.status;
    return status != null &&
        status >= 400 &&
        status < 500 &&
        !const {401, 408, 429}.contains(status);
  }

  Future<void> _reloadWorkDay(ApiUser user) async {
    try {
      final day = await _api.todaysWorkDay(user.employeeId!);
      if (identical(currentUser, user)) workDay = day;
    } on ApiError {
      // The next full load brings it back.
    }
  }

  Future<void> _reloadStatements() async {
    try {
      _replaceAll(statements, await _api.statements());
    } on ApiError {
      // The next full load brings them back.
    }
  }

  Future<void> _reloadVisit(String id) async {
    try {
      _replace(visits, (v) => v.id == id, await _api.visit(id));
    } on ApiError catch (error) {
      if (error.status == 403 || error.status == 404) {
        visits.removeWhere((v) => v.id == id);
      }
    }
  }

  void discardConflict(SyncConflict conflict) {
    conflicts.remove(conflict);
    final user = currentUser;
    if (user != null) _persist(user);
    notifyListeners();
  }

  /// Reloads the visits of the ISO week starting at [monday], so visits that
  /// were published, moved or handed to a substitute since login show up.
  Future<void> loadWeekVisits(DateTime monday) async {
    if (!connected) return;
    final sunday = monday.add(const Duration(days: 6));
    await _save('week-visits', () => _api.visitsBetween(monday, sunday), (
      items,
    ) {
      final end = monday.add(const Duration(days: 7));
      visits
        ..removeWhere((v) => !v.start.isBefore(monday) && v.start.isBefore(end))
        ..addAll(items)
        ..sort((first, second) => first.start.compareTo(second.start));
      _overlayQueue();
    });
  }

  /// The visits of [client] from [first] to [last]: asked from the server, or
  /// those of the loaded ones offline.
  Future<List<Visit>> visitsOfClient(
    Client client,
    DateTime first,
    DateTime last,
  ) async => connected
      ? _api.visitsBetween(first, last, clientId: client.id)
      : visits.where((visit) => visit.belongsTo(client)).toList();

  Future<void> loadNewVisits() async {
    if (!connected) return;
    await _save('visits', _api.visits, (items) {
      final knownIds = visits.map((visit) => visit.id).toSet();
      visits.addAll(items.where((visit) => !knownIds.contains(visit.id)));
      visits.sort((first, second) => first.start.compareTo(second.start));
      _overlayQueue();
    });
  }

  /// Saves a new series. Returns the soft-conflict warnings; hard conflicts
  /// surface as an [ApiError].
  Future<List<String>> addAssignment(
    Assignment a, {
    required DateTime validFrom,
    String? secondEmployeeId,
  }) async {
    if (connected) {
      final session = currentUser;
      var warnings = <String>[];
      await _save(
        'schedule',
        () => _api.createAssignment(
          a,
          validFrom,
          secondEmployeeId: secondEmployeeId,
        ),
        (result) => warnings = result.warnings,
      );
      await _refreshSchedule(session, scheduleWeek);
      return warnings;
    }
    if (secondEmployeeId == null) {
      assignments.add(a);
    } else {
      _pairDemoSeries(a, secondEmployeeId);
    }
    notifyListeners();
    return const [];
  }

  /// Gives the series of [slot] a second carer, for a double staffing that
  /// lost one or for a single series. Hard conflicts surface as an [ApiError].
  Future<void> addSecondEmployee(Assignment slot, Employee second) async {
    if (connected) {
      final session = currentUser;
      await _save(
        'schedule',
        () => _api.addSecondEmployee(slot.id, second.id),
        (_) {},
      );
      await _refreshSchedule(session, scheduleWeek);
      return;
    }
    final index = assignments.indexWhere((a) => a.id == slot.id);
    if (index < 0) return;
    assignments.removeAt(index);
    _pairDemoSeries(slot, second.id);
    notifyListeners();
  }

  /// Publishes all draft and changed visits of the week. Returns how many
  /// visits were published for the first time and how many were re-published.
  Future<({int published, int republished})> publishWeek(
    DateTime monday,
  ) async {
    if (!connected) {
      var published = 0;
      var republished = 0;
      for (final a in assignments.where((a) => a.needsPublishing)) {
        a.publishState == 'draft' ? published++ : republished++;
        a.publishState = 'published';
      }
      notifyListeners();
      return (published: published, republished: republished);
    }
    final session = currentUser;
    var counts = (published: 0, republished: 0);
    await _save('schedule', () => _api.publishWeek(monday), (r) => counts = r);
    await _refreshSchedule(session, monday);
    return counts;
  }

  /// Hands the visit behind [slot] to [substitute]. Returns the soft-conflict
  /// warnings and the stored visit; hard conflicts surface as an [ApiError].
  Future<({List<String> warnings, Visit? visit})> substituteVisit(
    Assignment slot,
    Employee substitute,
  ) async {
    if (!connected) {
      slot.originalEmployeeId ??= slot.employeeId;
      slot.employeeId = substitute.id;
      slot.needsSubstitute = false;
      if (slot.originalEmployeeId == substitute.id) {
        slot.originalEmployeeId = null;
      }
      if (slot.publishState == 'published') slot.publishState = 'changed';
      notifyListeners();
      return (warnings: const <String>[], visit: null);
    }
    final session = currentUser;
    var warnings = <String>[];
    Visit? stored;
    await _save(
      'schedule',
      () => _api.substituteVisit(slot.visitId!, substitute.id),
      (result) {
        warnings = result.warnings;
        stored = result.visit;
        _replace(visits, (v) => v.id == slot.visitId, result.visit);
      },
    );
    await _refreshSchedule(session, scheduleWeek);
    return (warnings: warnings, visit: stored);
  }

  /// The ranked substitutes for a visit. The demo ranks the local employees
  /// with the client's wishes, so the dialog behaves the same offline.
  Future<SubstituteSuggestions> substituteSuggestions(Assignment slot) async {
    if (!connected) return _demoSubstituteSuggestions(slot);
    if (slot.visitId == null) {
      return const SubstituteSuggestions(items: []);
    }
    return _api.substituteSuggestions(slot.visitId!);
  }

  SubstituteSuggestions _demoSubstituteSuggestions(Assignment slot) {
    final client = clients
        .where(
          (c) => slot.clientId == null
              ? c.name == slot.clientName
              : c.id == slot.clientId,
        )
        .firstOrNull;
    if (client != null && !client.substituteWanted) {
      return const SubstituteSuggestions(
        items: [],
        hint: 'Kunde wünscht keine Vertretung',
      );
    }
    return _demoRanking(client, exceptEmployeeId: slot.employeeId);
  }

  /// The local employees ranked with the wishes of [client]: preferred first,
  /// excluded ones never. The demo knows no conflicts.
  SubstituteSuggestions _demoRanking(
    Client? client, {
    String? exceptEmployeeId,
  }) {
    final excluded = client?.excludedEmployeeIds ?? const <String>[];
    final preferred = client?.preferredEmployeeIds ?? const <String>[];
    final items = [
      for (final employee in employees)
        if (employee.active &&
            employee.id != exceptEmployeeId &&
            !excluded.contains(employee.id))
          SubstituteSuggestion(
            employeeId: employee.id,
            employeeName: employee.name,
            reasons: [if (preferred.contains(employee.id)) 'bevorzugt'],
          ),
    ];
    items.sort((a, b) {
      final byPreference =
          (preferred.contains(b.employeeId) ? 1 : 0) -
          (preferred.contains(a.employeeId) ? 1 : 0);
      return byPreference != 0
          ? byPreference
          : a.employeeName.compareTo(b.employeeName);
    });
    return SubstituteSuggestions(
      items: items,
      hint: items.isEmpty ? 'Keine Vertretung verfügbar' : '',
    );
  }

  Future<void> updateVisitHint(Assignment slot, String hint) async {
    void apply() {
      if (slot.teamHint != hint && slot.publishState == 'published') {
        slot.publishState = 'changed';
      }
      slot.teamHint = hint;
    }

    if (!connected) {
      apply();
      notifyListeners();
      return;
    }
    final session = currentUser;
    final week = scheduleWeek;
    await _save(
      'schedule',
      () => _api.updateVisitHint(slot.visitId!, hint),
      (_) => apply(),
    );
    await _refreshSchedule(session, week);
  }

  /// Records that the office telephoned the client about a substitute.
  Future<void> markClientInformed(Assignment slot) async {
    if (!connected) {
      slot.clientInformed = true;
      notifyListeners();
      return;
    }
    final session = currentUser;
    await _save(
      'schedule',
      () => _api.markClientInformed(slot.visitId!),
      (_) => slot.clientInformed = true,
    );
    await _refreshSchedule(session, scheduleWeek);
  }

  /// Decides an unplanned holiday visit: `keep` lets it take place, `cancel`
  /// calls it off without a fee. Moving goes through [moveAssignment].
  Future<void> resolveUnplanned(Assignment slot, String action) async {
    if (!connected || slot.visitId == null) return;
    final session = currentUser;
    await _save(
      'schedule',
      () => _api.resolveUnplanned(slot.visitId!, action),
      (_) {
        // The schedule reloaded below carries the decision.
      },
    );
    await _refreshSchedule(session, scheduleWeek);
  }

  /// Moves [slot] to [date], [start]-[end] and [employeeId]: this visit only or
  /// the whole series from now on. A series keeps its rhythm unless [rhythm]
  /// is given. Returns the soft-conflict warnings; hard
  /// conflicts surface as an [ApiError].
  Future<List<String>> moveAssignment(
    Assignment slot, {
    required DateTime date,
    required String start,
    required String end,
    required String employeeId,
    MoveScope scope = MoveScope.visit,
    DateTime? splitFrom,
    SeriesRhythm? rhythm,
  }) async {
    final moved = slot.movedTo(
      weekday: date.weekday,
      start: start,
      end: end,
      employeeId: employeeId,
    );
    if (!connected) {
      final index = assignments.indexOf(slot);
      assignments[index] = moved;
      if (moved.publishState == 'published') moved.publishState = 'changed';
      notifyListeners();
      return const [];
    }
    final session = currentUser;
    var warnings = <String>[];
    if (scope != MoveScope.visit) {
      await _save(
        'schedule',
        () => scope == MoveScope.fromDate
            ? _api.splitAssignment(moved, splitFrom!, rhythm: rhythm)
            : _api.updateAssignment(moved, rhythm: rhythm),
        (result) => warnings = result,
      );
      // The server regenerated the future visits of the series.
      try {
        await loadNewVisits();
      } on Exception {
        // The next visit load picks them up.
      }
    } else {
      await _save(
        'schedule',
        () => _api.rescheduleVisit(
          slot.visitId!,
          date: date,
          start: start,
          end: end,
          employeeId: employeeId,
        ),
        (result) {
          warnings = result.warnings;
          _replace(visits, (v) => v.id == slot.visitId, result.visit);
        },
      );
    }
    await _refreshSchedule(session, scheduleWeek);
    return warnings;
  }

  /// Marks [visit] as `cancelled` by the client or the service, at
  /// [cancelledAt], or as `missed`. A cancellation by the client on the day of
  /// the visit counts as an outage. The API refuses a visit that is done or
  /// already billed with an [ApiError].
  Future<void> cancelVisit(
    Visit visit, {
    required String status,
    required String reason,
    String? cancelledBy,
    DateTime? cancelledAt,
  }) {
    final cancelled = status == 'cancelled';
    return _saveVisit(
      visit,
      () => _api.cancelVisit(
        visit.id,
        status: status,
        reason: reason,
        cancelledBy: cancelled ? cancelledBy : null,
        cancelledAt: cancelled ? cancelledAt : null,
      ),
      visit.copyWith(
        status: status,
        statusReason: reason,
        cancelledBy: cancelled ? cancelledBy : null,
        cancelledAt: cancelled ? cancelledAt : null,
        shortNotice:
            cancelled &&
            cancelledBy == 'client' &&
            cancelledAt != null &&
            apiDate(cancelledAt) == apiDate(visit.start),
      ),
    );
  }

  /// Sets the actual [start] and [end] of [visit], which completes it.
  Future<void> correctVisitTimes(
    Visit visit, {
    required DateTime start,
    required DateTime end,
    required String reason,
    String lockedMonthReason = '',
  }) => _saveVisit(
    visit,
    () => _api.correctVisitTimes(
      visit.id,
      start: start,
      end: end,
      reason: reason,
      lockedMonthReason: lockedMonthReason,
    ),
    visit.copyWith(
      status: 'completed',
      actualStart: start,
      actualEnd: end,
      correctionReason: reason,
    ),
  );

  Future<void> _saveVisit(
    Visit visit,
    Future<Visit> Function() request,
    Visit demoResult,
  ) async {
    if (!connected) {
      _replace(visits, (v) => v.id == visit.id, demoResult);
      notifyListeners();
      return;
    }
    await _save(
      'visit-${visit.id}',
      request,
      (saved) => _replace(visits, (v) => v.id == visit.id, saved),
    );
  }

  /// Adds a completed visit the office enters after the fact.
  Future<void> addVisitAfterTheFact({
    required Client client,
    required Employee employee,
    required ServiceType service,
    required DateTime start,
    required DateTime end,
    required String reason,
  }) async {
    if (!connected) {
      visits.add(
        Visit(
          id: const Uuid().v4(),
          clientId: client.id,
          clientName: client.name,
          address: '${client.street}, ${client.zip} ${client.city}',
          serviceName: service.name,
          employeeName: employee.name,
          start: start,
          end: end,
          actualStart: start,
          actualEnd: end,
          status: 'completed',
          correctionReason: reason,
          manualEntry: true,
        ),
      );
      notifyListeners();
      return;
    }
    await _save(
      'new-visit',
      () => _api.addVisitAfterTheFact(
        clientId: client.id,
        employeeId: employee.id,
        serviceTypeId: service.id,
        start: start,
        end: end,
        reason: reason,
      ),
      visits.add,
    );
  }

  /// Reloads [week] after a mutation already succeeded on the server. It is
  /// skipped when another user signed in meanwhile, and a failing reload only
  /// leaves the list stale instead of making the finished mutation look failed.
  Future<void> _refreshSchedule(Object? session, DateTime? week) async {
    if (week == null || !identical(currentUser, session)) return;
    try {
      await loadSchedule(week);
    } on Exception {
      // The next schedule load replaces the stale list.
    }
  }

  Future<void> addClient(Client c) async {
    if (connected) {
      return _save('new-client', () => _api.createClient(c), clients.add);
    }
    clients.add(c);
    notifyListeners();
  }

  Future<void> updateClient(Client c) async {
    if (connected) {
      final session = currentUser;
      ContractEnd? contractEnd;
      await _save('client-${c.id}', () => _api.updateClient(c), (saved) {
        _replace(clients, (x) => x.id == c.id, saved.client);
        contractEnd = saved.contractEnd;
      });
      // Ended series and removed visits change the loaded week.
      if (contractEnd?.changesPlanning ?? false) {
        await _refreshSchedule(session, scheduleWeek);
      }
      return;
    }
    _replace(clients, (x) => x.id == c.id, c);
    notifyListeners();
  }

  /// Saves the care demand of [client]. Planning logins without the right to
  /// edit clients use the dedicated route; the others save it with the client.
  Future<void> saveCareDemand(Client client, CareDemand? demand) async {
    if (!connected) {
      _replace(
        clients,
        (x) => x.id == client.id,
        client.withCareDemand(demand),
      );
      notifyListeners();
      return;
    }
    if (can('dienstplan.bearbeiten')) {
      await _save(
        'care-demand-${client.id}',
        () => _api.putCareDemand(client.id, demand),
        (saved) {
          _replace(
            clients,
            (x) => x.id == client.id,
            client.withCareDemand(saved),
          );
        },
      );
      return;
    }
    await updateClient(client.withCareDemand(demand));
  }

  /// Adds the Einsatz [slot] to [client] (when its id is empty) or replaces
  /// the stored one, and shows the client with the stored Einsätze.
  Future<void> saveCareSlot(Client client, CareSlot slot) async {
    final isNew = slot.id.isEmpty;
    if (!connected) {
      final stored = isNew
          ? CareSlot(
              id: 'slot${client.slots.length + 1}',
              position: client.slots.length + 1,
              label: slot.label,
              demand: slot.demand,
              timeFrom: slot.timeFrom,
              timeTo: slot.timeTo,
              employeeId: slot.employeeId,
              employeeName: employees
                  .where((e) => e.id == slot.employeeId)
                  .firstOrNull
                  ?.name,
            )
          : slot;
      _replace(
        clients,
        (x) => x.id == client.id,
        client.withCareSlots([
          for (final s in client.slots)
            if (s.id != stored.id) s else stored,
          if (isNew) stored,
        ]),
      );
      notifyListeners();
      return;
    }
    // Without the right to plan, the demand of a client with one Einsatz goes
    // with the client; label, time and carer need the planning right.
    if (!can('dienstplan.bearbeiten') && client.slots.length <= 1) {
      await saveCareDemand(client, slot.demand.isEmpty ? null : slot.demand);
      return;
    }
    await _save(
      'care-slot-${client.id}',
      () => isNew
          ? _api.createCareSlot(client.id, slot)
          : _api.updateCareSlot(client.id, slot),
      (saved) => _replace(
        clients,
        (x) => x.id == client.id,
        client.withCareSlots([
          for (final s in client.slots)
            if (s.id != saved.id) s else saved,
          if (isNew) saved,
        ]),
      ),
    );
  }

  /// Removes the Einsatz [slot] of [client].
  Future<void> deleteCareSlot(Client client, CareSlot slot) async {
    List<CareSlot> rest() => [
      for (final s in client.slots)
        if (s.id != slot.id) s,
    ];
    if (!connected) {
      _replace(clients, (x) => x.id == client.id, client.withCareSlots(rest()));
      notifyListeners();
      return;
    }
    await _save(
      'care-slot-${client.id}',
      () => _api.deleteCareSlot(client.id, slot.id),
      (_) => _replace(
        clients,
        (x) => x.id == client.id,
        client.withCareSlots(rest()),
      ),
    );
  }

  /// The photos fetched in this session, one per client and photo version, so
  /// every avatar of a client shares one request and a new photo gets a new key.
  final Map<String, Future<Uint8List>> _clientPhotos = {};

  /// The photo of a client for an avatar; null when there is none to show or
  /// the app is not connected. A failed fetch is not remembered, so the next
  /// build asks again.
  Future<Uint8List>? clientPhoto(
    String clientId, {
    required bool hasPhoto,
    required String version,
  }) {
    if (!hasPhoto || !connected) return null;
    final key = '$clientId@$version';
    return _clientPhotos.putIfAbsent(key, () {
      final bytes = _api
          .download('/clients/$clientId/photo')
          .then((file) => file.bytes);
      unawaited(bytes.then((_) {}, onError: (_) => _clientPhotos.remove(key)));
      return bytes;
    });
  }

  /// Stores the photo of a client; the office has confirmed the consent.
  Future<void> uploadClientPhoto(
    String clientId,
    String filename,
    Uint8List bytes,
  ) async {
    if (!connected) {
      throw const ApiError(
        'Fotos lassen sich nur mit verbundener API speichern.',
      );
    }
    final saved = await _api.uploadClientPhoto(clientId, filename, bytes);
    _setClientPhoto(clientId, saved.hasPhoto, saved.photoVersion);
  }

  Future<void> removeClientPhoto(String clientId) async {
    if (!connected) {
      throw const ApiError(
        'Fotos lassen sich nur mit verbundener API entfernen.',
      );
    }
    await _api.removeClientPhoto(clientId);
    _setClientPhoto(clientId, false, '');
  }

  void _setClientPhoto(String clientId, bool hasPhoto, String version) {
    final index = clients.indexWhere((c) => c.id == clientId);
    if (index < 0) return;
    clients[index] = clients[index].withPhoto(
      hasPhoto: hasPhoto,
      photoVersion: version,
    );
    notifyListeners();
  }

  /// The client's contract documents; demo mode keeps none.
  Future<List<ClientDocument>> clientDocuments(String clientId) async =>
      connected ? _api.clientDocuments(clientId) : const [];

  Future<void> uploadClientDocument(
    String clientId,
    String kind,
    String filename,
    Uint8List bytes,
  ) async {
    if (!connected) {
      throw const ApiError(
        'Dokumente lassen sich nur mit verbundener API hochladen.',
      );
    }
    await _api.uploadClientDocument(clientId, kind, filename, bytes);
  }

  Future<void> downloadClientDocument(String clientId, String documentId) =>
      download('/clients/$clientId/documents/$documentId');

  /// The documents of an employee; demo mode keeps none.
  Future<List<EmployeeDocument>> employeeDocuments(String employeeId) async =>
      connected ? _api.employeeDocuments(employeeId) : const [];

  /// Files a document and refreshes the employee, whose reminders change with it.
  Future<void> uploadEmployeeDocument(
    String employeeId, {
    required String kind,
    required DateTime checkedOn,
    DateTime? validUntil,
    String note = '',
    required String filename,
    required Uint8List bytes,
  }) async {
    if (!connected) {
      throw const ApiError(
        'Dokumente lassen sich nur mit verbundener API ablegen.',
      );
    }
    await _api.uploadEmployeeDocument(
      employeeId,
      kind: kind,
      checkedOn: checkedOn,
      validUntil: validUntil,
      note: note,
      filename: filename,
      bytes: bytes,
    );
    await refresh();
  }

  Future<void> downloadEmployeeDocument(String employeeId, String id) =>
      download('/employees/$employeeId/documents/$id');

  Future<void> deleteEmployeeDocument(String employeeId, String id) async {
    if (!connected) {
      throw const ApiError('Dokumente lassen sich nur mit API löschen.');
    }
    await _api.deleteEmployeeDocument(employeeId, id);
    await refresh();
  }

  /// How new clients are numbered; demo mode counts on from its own clients.
  Future<ClientNumberFormat> clientNumberFormat() async => connected
      ? _api.clientNumberFormat()
      : ClientNumberFormat(
          nextNumber: clients
              .map((c) => (int.tryParse(c.clientNumber) ?? 0) + 1)
              .fold(const ClientNumberFormat().nextNumber, max),
        );

  Future<void> setClientNumberFormat(ClientNumberFormat format) async {
    if (!connected) {
      throw const ApiError(
        'Kundennummern lassen sich nur mit verbundener API einstellen.',
      );
    }
    await _api.setClientNumberFormat(format);
  }

  /// The review intervals per kind; demo mode shows the defaults.
  Future<List<DocumentInterval>> documentIntervals() async => connected
      ? _api.documentIntervals()
      : [
          for (final kind in employeeDocumentKinds.keys)
            DocumentInterval(
              kind: kind,
              months:
                  kind == 'fuehrerschein' ||
                      kind == 'fuehrungszeugnis' ||
                      kind == 'erste_hilfe'
                  ? 24
                  : null,
              defaultMonths:
                  kind == 'fuehrerschein' ||
                      kind == 'fuehrungszeugnis' ||
                      kind == 'erste_hilfe'
                  ? 24
                  : null,
            ),
        ];

  Future<void> setDocumentInterval(
    String kind, {
    int? months,
    bool reset = false,
  }) async {
    if (!connected) {
      throw const ApiError(
        'Prüfabstände lassen sich nur mit verbundener API ändern.',
      );
    }
    await _api.setDocumentInterval(kind, months: months, reset: reset);
    await refresh();
  }

  /// Saves everything stored about the person as a ZIP (Art. 15 DSGVO).
  Future<void> downloadPersonalData(PersonKind kind, String id) =>
      download('/${kind.path}/$id/export');

  /// What erasing the person would do. Demo mode keeps nothing to erase.
  Future<ErasurePlan> erasurePlan(PersonKind kind, String id) async {
    if (!connected) {
      throw const ApiError('Löschen ist nur mit verbundener API möglich.');
    }
    return _api.erasurePlan(kind, id);
  }

  /// Deletes or archives the person; either way they leave the lists.
  Future<void> erase(PersonKind kind, String id, String confirmName) async {
    await _api.erase(kind, id, confirmName);
    switch (kind) {
      case PersonKind.client:
        clients.removeWhere((c) => c.id == id);
      case PersonKind.employee:
        employees.removeWhere((e) => e.id == id);
    }
    notifyListeners();
  }

  Future<List<Client>> archivedClients() async =>
      connected ? _api.archived(PersonKind.client, clientFromJson) : const [];

  Future<List<Employee>> archivedEmployees() async => connected
      ? _api.archived(PersonKind.employee, employeeFromJson)
      : const [];

  Future<void> setRetentionPeriods(RetentionPeriods periods) async {
    if (!connected) {
      retention = periods;
      notifyListeners();
      return;
    }
    await _save(
      'retention',
      () => _api.setRetentionPeriods(periods),
      (saved) => retention = saved,
    );
  }

  /// What ending [client]'s contract on [endDate] would do to the planning;
  /// null in demo mode, which keeps no series to end.
  Future<ContractEnd?> contractEndPreview(Client client, DateTime endDate) =>
      connected ? _api.contractEndPreview(client.id, endDate) : Future.value();

  /// The places of the postal code [plz]; empty when it is unknown and in
  /// demo mode, which carries no postal code list.
  Future<List<String>> postcodePlaces(String plz) =>
      connected ? _api.postcodePlaces(plz) : Future.value(const []);

  /// Creates [e] when no employee with its id exists, otherwise updates it.
  /// Returns what a set or moved exit date did to the planning, if anything.
  Future<ExitPlanning?> saveEmployee(Employee e) async {
    final create = !employees.any((x) => x.id == e.id);
    void apply(Employee saved) {
      create
          ? employees.add(saved)
          : _replace(employees, (x) => x.id == e.id, saved);
    }

    if (connected) {
      final session = currentUser;
      ExitPlanning? planning;
      await _save(
        'employee-${e.id}',
        () => _api.saveEmployee(e, create: create),
        (saved) {
          apply(saved.employee);
          planning = saved.exitPlanning;
        },
      );
      // Ended series and flagged visits change the loaded week.
      if (planning?.message != null) {
        await _refreshSchedule(session, scheduleWeek);
      }
      return planning;
    }
    apply(e);
    notifyListeners();
    return null;
  }

  /// Stores the personnel record of the employee [employeeId]. The API
  /// validates it; a refusal is thrown as [ApiError].
  Future<void> saveEmployeePersonnel(
    String employeeId,
    Personnel personnel,
  ) async {
    void apply(Employee saved) =>
        _replace(employees, (x) => x.id == employeeId, saved);
    if (!connected) {
      employees.firstWhere((x) => x.id == employeeId).personnel = personnel;
      notifyListeners();
      return;
    }
    await _save(
      'employee-personnel-$employeeId',
      () => _api.saveEmployeePersonnel(employeeId, personnel),
      apply,
    );
  }

  /// Creates [s] when no service type with its id exists, otherwise updates
  /// it; a changed price applies from [validFrom].
  Future<void> saveServiceType(ServiceType s, {DateTime? validFrom}) async {
    final create = !serviceTypes.any((x) => x.id == s.id);
    if (connected) {
      return _save(
        'service-${s.id}',
        () => _api.saveServiceType(s, create: create, validFrom: validFrom),
        (saved) => create
            ? serviceTypes.add(saved)
            : _replace(serviceTypes, (x) => x.id == s.id, saved),
      );
    }
    if (create) {
      serviceTypes.add(s);
    } else {
      final current = serviceTypes.firstWhere((x) => x.id == s.id);
      DateTime dayOf(DateTime d) => DateTime(d.year, d.month, d.day);
      final from = validFrom == null ? null : dayOf(validFrom);
      // Like the API, a price effective in the future leaves the current one
      // in place; edits without a new future price keep the pending one.
      final scheduled =
          from != null &&
          from.isAfter(dayOf(DateTime.now())) &&
          s.priceCents != current.priceCents;
      _replace(
        serviceTypes,
        (x) => x.id == s.id,
        ServiceType(
          s.id,
          s.name,
          s.category,
          scheduled ? current.priceCents : s.priceCents,
          active: s.active,
          code: s.code,
          unit: s.unit,
          nextPriceCents: scheduled ? s.priceCents : current.nextPriceCents,
          nextValidFrom: scheduled ? from : current.nextValidFrom,
          perVisit: s.perVisit,
          addonServiceTypeId: s.addonServiceTypeId,
          addonServiceTypeName: s.addonServiceTypeId == null
              ? null
              : serviceTypes
                    .where((x) => x.id == s.addonServiceTypeId)
                    .map((x) => x.name)
                    .firstOrNull,
        ),
      );
    }
    notifyListeners();
  }

  /// Contacts, budgets and notes of the demo's payers.
  final _demoPayerDetails = <String, PayerDetail>{};

  /// A payer with its contacts, budgets and notes.
  Future<PayerDetail> getPayer(String id) async => connected
      ? await _api.payer(id)
      : _demoPayerDetails[id] ??
            PayerDetail.preset(payers.firstWhere((p) => p.id == id));

  /// Creates a payer without an id and changes one with an id.
  Future<PayerDetail> savePayer(PayerDetail detail) async {
    final id = detail.payer.id;
    if (!connected) {
      final stored = id.isEmpty
          ? detail.withPayer(
              detail.payer.withId('p${DateTime.now().microsecondsSinceEpoch}'),
            )
          : detail;
      _storePayer(stored.payer);
      _demoPayerDetails[stored.payer.id] = stored;
      notifyListeners();
      return stored;
    }
    late PayerDetail stored;
    await _save(
      'payer-$id',
      () => _api.savePayer(detail.toJson(), id: id.isEmpty ? null : id),
      (saved) => _storePayer((stored = saved).payer),
    );
    return stored;
  }

  Future<void> deactivatePayer(Payer p) async {
    final inactive = p.deactivated();
    if (!connected) {
      await savePayer((await getPayer(p.id)).withPayer(inactive));
      return;
    }
    await _save(
      'payer-${p.id}',
      () => _api.savePayer(payerToJson(inactive), id: p.id),
      (saved) => _storePayer(saved.payer),
    );
  }

  void _storePayer(Payer payer) => payers.any((p) => p.id == payer.id)
      ? _replace(payers, (p) => p.id == payer.id, payer)
      : payers.add(payer);

  /// Referenced entries are only deactivated by the server; returns whether
  /// the entry was removed from the catalogue.
  Future<bool> deleteServiceType(ServiceType s) => _removeCatalogEntry(
    'service-types',
    s.id,
    serviceTypes,
    (x) => x.id == s.id,
    _api.serviceTypes,
    deactivated: (x) => x.deactivated(),
  );

  /// Refused with the reason [payerInUse] while clients, invoices or other
  /// payers refer to the payer.
  Future<void> deletePayer(Payer p) async {
    if (!connected) {
      if (clients.any((c) => c.payerId == p.id) ||
          _demoPayerDetails.values.any((d) => d.sendsTo(p.id))) {
        throw const ApiError(
          'Der Kostenträger wird noch verwendet. Du kannst ihn deaktivieren.',
          status: 409,
          reason: payerInUse,
        );
      }
      payers.removeWhere((x) => x.id == p.id);
      _demoPayerDetails.remove(p.id);
      notifyListeners();
      return;
    }
    await _save(
      'payer-${p.id}',
      () => _api.removeCatalogEntry('payers', p.id),
      (_) => payers.removeWhere((x) => x.id == p.id),
    );
  }

  Future<bool> _removeCatalogEntry<T>(
    String collection,
    String id,
    List<T> list,
    bool Function(T) match,
    Future<List<T>> Function() reload, {
    required T Function(T) deactivated,
  }) async {
    if (!connected) {
      list.removeWhere(match);
      notifyListeners();
      return true;
    }
    var removed = false;
    await _save<List<T>?>(
      '$collection-$id',
      () async {
        removed = await _api.removeCatalogEntry(collection, id) == 'deleted';
        if (removed) return null;
        // The server already deactivated the entry; a failing reload must not hide that.
        try {
          return await reload();
        } on Exception {
          return null;
        }
      },
      (reloaded) {
        if (removed) {
          list.removeWhere(match);
        } else if (reloaded != null) {
          _replaceAll(list, reloaded);
        } else {
          _replace(list, match, deactivated(list.firstWhere(match)));
        }
      },
    );
    return removed;
  }

  void setOnline(bool value) {
    online = value;
    notifyListeners();
  }

  void setTenant(String name) {
    tenant = name;
    notifyListeners();
  }
}

/// The state the screens read. Tests replace it with one backed by a fake API.
AppState appState = AppState();
