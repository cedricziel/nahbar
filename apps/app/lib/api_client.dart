import 'dart:convert';

import 'package:dio/dio.dart';
import 'package:flutter/foundation.dart';

import 'access.dart';
import 'care_demand_model.dart';
import 'device_identity.dart';
import 'api_mapping.dart';
import 'download.dart';
import 'models.dart';
import 'personnel_model.dart';
import 'offline_queue.dart';
import 'payer_model.dart';
import 'telemetry.dart';
import 'dashboard_model.dart';
import 'employee_document_model.dart';
import 'planning_board_model.dart';
import 'two_weeks_model.dart';
import 'utilization_model.dart';
import 'changes_model.dart';
import 'modules_model.dart';
import 'roles_model.dart';
import 'billing_run_model.dart';
import 'client_absence_model.dart';
import 'care_level_model.dart';
import 'client_addon_price_model.dart';
import 'contract_decision_model.dart';
import 'notice_model.dart';
import 'open_demand_model.dart';
import 'care_proof_model.dart';
import 'month_release_model.dart';
import 'visit_review_model.dart';
import 'webhooks_model.dart';
import 'work_day_model.dart';
import 'import_model.dart';

class ApiError implements Exception {
  const ApiError(
    this.message, {
    this.status,
    this.reason,
    this.fields = const {},
    this.fieldTexts = const {},
    this.details = const {},
  });

  final String message;
  final int? status;

  /// Machine-readable error codes per field, sent with 409 and 422 responses.
  final Map<String, String> fields;

  /// German messages per field when the server sends its own wording.
  final Map<String, String> fieldTexts;

  /// German hint for the field, or null when the server found no problem there.
  String? fieldMessage(String field) => switch (fields[field]) {
    null => null,
    _ when (fieldTexts[field] ?? '').isNotEmpty => fieldTexts[field],
    'required' => 'Pflichtfeld',
    'duplicate' => 'Dieser Wert ist bereits vergeben.',
    'out_of_range' => 'Wert außerhalb des erlaubten Bereichs',
    'below_weekly_hours' => maxBelowWeeklyHoursMessage,
    'too_long' => 'Zu lang.',
    'email_missing' => payerEmailMissing,
    'unknown_reference' => 'Eintrag existiert nicht.',
    'inactive' => 'Eintrag ist deaktiviert.',
    'before_start' when field == 'contractEnd' =>
      'Die Befristung darf nicht vor dem Eintritt enden.',
    'before_start' => 'Liegt vor dem Eintrittsdatum.',
    'needs_hourly' =>
      'Die Zulage § 45b gilt nur zusammen mit einem Stundenlohn',
    _ => 'Ungültige Eingabe',
  };

  /// Machine-readable cause of a `409 Conflict`, e.g. `invoiced`.
  final String? reason;

  /// The whole error body, for values that come with a [reason], e.g.
  /// `totalCents` and `budgetCents` with `budget_exceeded`.
  final Map<String, dynamic> details;

  int intDetail(String key) => (details[key] as num?)?.toInt() ?? 0;

  @override
  String toString() => message;

  factory ApiError.fromDio(DioException error) {
    final status = error.response?.statusCode;
    final body = switch (error.response?.data) {
      final Map data => data.cast<String, dynamic>(),
      // A failed file download arrives as undecoded bytes.
      final List<int> bytes => _jsonOf(bytes),
      _ => const <String, dynamic>{},
    };
    Map<String, String> strings(Object? raw) => raw is Map
        ? raw.map((key, value) => MapEntry('$key', '$value'))
        : const {};
    final fields = strings(body['fields']);
    // The API sends English in `error` for developers and the German text
    // for users in `message`.
    final text = body['message'];
    // A reason marks a refusal the server explains itself, even with fields.
    final reason = body['reason'];
    final message = switch (status) {
      401 when error.requestOptions.path.endsWith('/auth/login') =>
        'E-Mail oder Passwort ist falsch.',
      401 => 'Die Sitzung ist abgelaufen. Bitte melde dich erneut an.',
      403
          when error.requestOptions.path.endsWith('/auth/login') &&
              text is String &&
              text.isNotEmpty =>
        text,
      403 => 'Deine Rolle ist für diese Aktion nicht berechtigt.',
      404 when error.requestOptions.path.endsWith('/auth/login') =>
        'Die API ist unter dieser Adresse nicht erreichbar.',
      409 || 422 when fields.isNotEmpty && reason is! String =>
        'Bitte prüfe die markierten Felder.',
      int code when code >= 500 =>
        'Der Server konnte die Anfrage nicht verarbeiten.',
      null when error.error is! FormatException =>
        'Der Server ist nicht erreichbar. Bitte prüfe die Verbindung.',
      _ when text is String && text.isNotEmpty => text,
      404 => 'Der Eintrag wurde nicht gefunden. Vielleicht wurde er gelöscht.',
      409 => 'Das geht im aktuellen Zustand nicht. Bitte neu laden.',
      413 => 'Die Datei ist zu groß.',
      429 => 'Zu viele Anfragen. Bitte kurz warten und erneut versuchen.',
      int code when code >= 400 =>
        'Die Anfrage ist ungültig. Bitte die Eingaben prüfen.',
      _ => 'Die API hat eine unerwartete Antwort gesendet.',
    };
    return ApiError(
      message,
      status: status,
      reason: reason is String ? reason : null,
      fields: fields,
      fieldTexts: strings(body['messages']),
      details: body,
    );
  }
}

Map<String, dynamic> _jsonOf(List<int> bytes) {
  try {
    final body = jsonDecode(utf8.decode(bytes));
    return body is Map ? body.cast<String, dynamic>() : const {};
  } on FormatException {
    return const {};
  }
}

String? _filenameOf(String? disposition) =>
    RegExp(r'filename="?([^";]+)"?').firstMatch(disposition ?? '')?.group(1);

class ApiUser {
  ApiUser.fromJson(Json data)
    : id = data['id'] as String,
      name = data['name'] as String,
      email = data['email'] as String,
      access = Access.fromJson(data),
      tenantId = data['tenantId'] as String,
      tenantName = data['tenantName'] as String,
      team = data['team'] as String,
      employeeId = data['employeeId'] as String?;

  final String id;
  final String name;
  final String email;

  /// Replaced after a module switch, which changes the active modules.
  Access access;
  final String tenantId;
  final String tenantName;
  final String team;
  final String? employeeId;
}

class ApiKey {
  ApiKey.fromJson(Json data)
    : id = data['id'] as String,
      name = data['name'] as String,
      createdAt = DateTime.parse(data['createdAt'] as String).toLocal(),
      lastUsedAt = switch (data['lastUsedAt']) {
        final String at => DateTime.parse(at).toLocal(),
        _ => null,
      },
      allowedCidrs = [
        for (final cidr in data['allowedCidrs'] as List? ?? const [])
          cidr as String,
      ];

  final String id;
  final String name;
  final DateTime createdAt;
  final DateTime? lastUsedAt;
  final List<String> allowedCidrs;
}

/// An MCP app (ChatGPT, Claude, …) a user connected through OAuth. The client
/// name and redirect host are whatever the app said about itself on
/// registration; the server does not verify them.
class ConnectedApp {
  ConnectedApp.fromJson(Json data)
    : id = data['id'] as String,
      clientName = data['clientName'] as String,
      redirectHost = data['redirectHost'] as String,
      userName = data['userName'] as String,
      userRole = data['userRole'] as String,
      userRoles = [
        for (final key in data['userRoles'] as List? ?? const []) key as String,
      ],
      connectedAt = DateTime.parse(data['connectedAt'] as String).toLocal(),
      lastUsedAt = switch (data['lastUsedAt']) {
        final String at => DateTime.parse(at).toLocal(),
        _ => null,
      };

  final String id;
  final String clientName;
  final String redirectHost;
  final String userName;
  final String userRole;
  final List<String> userRoles;
  final DateTime connectedAt;
  final DateTime? lastUsedAt;
}

/// A login of the tenant as office or pdl users manage it.
class UserAccount {
  UserAccount.fromJson(Json data)
    : id = data['id'] as String,
      email = data['email'] as String,
      name = data['name'] as String,
      roles = switch (data) {
        {'roles': final List roles} => [
          for (final r in roles) RoleRef.fromJson(r as Json),
        ],
        // An API before several roles per login sends one legacy `role`.
        {'role': final String role} => [_legacyRole(role)],
        _ => const [],
      },
      employeeId = data['employeeId'] as String?,
      clientId = data['clientId'] as String?,
      active = data['active'] as bool,
      hasPassword = data['hasPassword'] as bool,
      linkExpiresAt = switch (data['linkExpiresAt']) {
        final String at => DateTime.parse(at).toLocal(),
        _ => null,
      },
      manageable = data['manageable'] as bool? ?? false;

  static RoleRef _legacyRole(String role) {
    final key = legacyRoleKeys[role] ?? role;
    return RoleRef(key: key, name: systemRoleNames[key] ?? role, system: true);
  }

  final String id;
  final String email;
  final String name;
  final List<RoleRef> roles;
  final String? employeeId;
  final String? clientId;
  final bool active;
  final bool hasPassword;

  /// Expiry of the open invitation or reset link, if there is one.
  final DateTime? linkExpiresAt;

  /// Whether the signed-in user may change this login.
  final bool manageable;

  /// `kunde` for a login linked to a client, else `personal`.
  String get kind => clientId == null ? 'personal' : 'kunde';
}

/// A one-time link to set a password. The API returns its token only once.
class PasswordLink {
  PasswordLink.fromJson(Json data)
    : token = data['token'] as String,
      purpose = data['purpose'] as String,
      expiresAt = DateTime.parse(data['expiresAt'] as String).toLocal();

  final String token;

  /// `invite` for a new login, `reset` for a forgotten password.
  final String purpose;
  final DateTime expiresAt;

  /// The page of this app where the owner sets the password.
  Uri url(Uri appBase) => appBase.resolveUri(
    Uri(path: '/passwort-festlegen', queryParameters: {'token': token}),
  );
}

enum DeliveryChannel { email, sms }

class InvitationResult {
  InvitationResult.fromJson(Json data, {required Json? fallback})
    : link = fallback == null ? null : PasswordLink.fromJson(fallback),
      delivery = data['delivery'] is Json
          ? {
              for (final channel in DeliveryChannel.values)
                if ((data['delivery'] as Json)[channel.name]
                    case final String status)
                  channel: status,
            }
          : const {};

  final PasswordLink? link;
  final Map<DeliveryChannel, String> delivery;
}

typedef CreatedUser = ({UserAccount user, InvitationResult invitation});

/// What the assistant can do for the signed-in user: whether a language model
/// answers ([llm]) or the built-in keyword router, and the role's tool names.
class AssistantCapabilities {
  const AssistantCapabilities({required this.llm, required this.tools});

  AssistantCapabilities.fromJson(Json data)
    : llm = data['mode'] == 'llm',
      tools = [
        for (final tool in jsonRows(data['tools'])) tool['name'] as String,
      ];

  final bool llm;
  final List<String> tools;
}

const _apiUrl = String.fromEnvironment('API_URL', defaultValue: '/api/v1');

/// The absolute API base URL without a trailing slash. On the web a relative
/// [baseUrl] resolves against the page's origin.
String resolveApiBaseUrl([String baseUrl = _apiUrl]) {
  final origin = kIsWeb ? Uri.base : Uri.parse('http://localhost:8080');
  return origin.resolve(baseUrl).toString().replaceFirst(RegExp(r'/+$'), '');
}

/// How long the API may take for a billing run or a payer's bundle.
const slowRequest = Duration(minutes: 3);

class ApiClient {
  ApiClient({Dio? dio, String baseUrl = _apiUrl}) : _dio = dio ?? Dio() {
    _dio.options = BaseOptions(
      baseUrl: resolveApiBaseUrl(baseUrl),
      connectTimeout: const Duration(seconds: 5),
      receiveTimeout: const Duration(seconds: 10),
      headers: {'Accept': 'application/json'},
    );
    _dio.interceptors.add(
      InterceptorsWrapper(
        onRequest: (request, handler) {
          if (token case final token?) {
            request.headers['Authorization'] = 'Bearer $token';
          }
          handler.next(request);
        },
        onError: (error, handler) =>
            handler.next(error.copyWith(error: ApiError.fromDio(error))),
      ),
    );
    instrumentDio(_dio);
  }

  final Dio _dio;
  String? token;

  Future<Json> _request(
    String path, {
    Object? data,
    Json? query,
    String? method,
    Map<String, String>? headers,
    Duration? receiveTimeout,
    bool emptyOk = false,
  }) async {
    try {
      final response = await _dio.request<Json>(
        path,
        data: data,
        queryParameters: query,
        options: Options(
          method: method ?? (data == null ? 'GET' : 'POST'),
          headers: headers,
          receiveTimeout: receiveTimeout,
        ),
      );
      final body = response.data;
      if (body == null && emptyOk) return {};
      if (body == null) {
        throw const ApiError('Die API hat eine leere Antwort gesendet.');
      }
      return body;
    } on DioException catch (error) {
      throw error.error is ApiError ? error.error! : ApiError.fromDio(error);
    }
  }

  /// Fetches a file such as a PDF or CSV with the session token.
  Future<Download> download(
    String path, {
    Json? query,
    Duration? receiveTimeout,
  }) async {
    try {
      final response = await _dio.get<List<int>>(
        path,
        queryParameters: query,
        options: Options(
          responseType: ResponseType.bytes,
          headers: {'Accept': '*/*'},
          receiveTimeout: receiveTimeout,
        ),
      );
      final mimeType = response.headers.value(Headers.contentTypeHeader) ?? '';
      return Download(
        name:
            _filenameOf(response.headers.value('content-disposition')) ??
            path.split('/').last,
        bytes: Uint8List.fromList(response.data ?? const []),
        mimeType: mimeType.split(';').first.trim(),
      );
    } on DioException catch (error) {
      throw error.error is ApiError ? error.error! : ApiError.fromDio(error);
    }
  }

  Future<List<T>> _list<T>(
    String path,
    T Function(Json) parse, {
    Json? query,
  }) async =>
      jsonRows((await _request(path, query: query))['items'])
          .map(parse)
          .toList();

  Future<String> login(String email, String password) async {
    final data = await _request(
      '/auth/login',
      data: {
        'email': email,
        'password': password,
        ...await DeviceIdentity.fields(),
      },
    );
    return data['token'] as String;
  }

  Future<String> requestPasswordReset(
    String contact,
    DeliveryChannel channel,
  ) async {
    final byPhone = channel == DeliveryChannel.sms && !contact.contains('@');
    final data = await _request(
      '/auth/forgot-password',
      data: {byPhone ? 'phone' : 'email': contact, 'channel': channel.name},
    );
    return data['message'] as String;
  }

  /// Redeems an invitation or reset link; needs no session.
  Future<void> setPasswordWithLink(String token, String password) async {
    try {
      await _dio.post<void>(
        '/auth/set-password',
        data: {
          'token': token,
          'password': password,
          ...await DeviceIdentity.fields(),
        },
      );
    } on DioException catch (error) {
      throw error.error is ApiError ? error.error! : ApiError.fromDio(error);
    }
  }

  /// Changes the own password and switches to the fresh token the API
  /// returns, because the change ends every earlier session.
  Future<void> changePassword(String current, String next) async {
    final data = await _request(
      '/auth/password',
      data: {'currentPassword': current, 'newPassword': next},
    );
    token = data['token'] as String;
  }

  Future<ApiUser> me() async => ApiUser.fromJson(await _request('/me'));
  Future<List<Client>> clients() => _list('/clients', clientFromJson);
  Future<List<Employee>> employees() => _list('/employees', employeeFromJson);

  /// The wage history of an employee, newest first. Needs `verguetung.lesen`.
  Future<List<EmployeeWage>> employeeWages(String employeeId) =>
      _list('/employees/$employeeId/wages', employeeWageFromJson);

  /// Enters a wage; the same day replaces the entry that day has.
  Future<EmployeeWage> saveEmployeeWage(
    String employeeId,
    EmployeeWage wage,
  ) async => employeeWageFromJson(
    await _request(
      '/employees/$employeeId/wages',
      data: {
        'validFrom': apiDate(wage.validFrom),
        'hourlyCents': wage.hourlyCents,
        'allowance45bCents': wage.allowance45bCents,
        'monthlyCents': wage.monthlyCents,
      },
    ),
  );

  /// The employees whose fixed term awaits a decision, soonest end first.
  /// Needs `mitarbeitende.bearbeiten`.
  Future<List<ContractQuestion>> openContractQuestions() =>
      _list('/contract-decisions/open', contractQuestionFromJson);

  /// The decisions about an employee's fixed term, newest first.
  Future<List<ContractDecision>> contractDecisions(String employeeId) async {
    final row = await _request('/employees/$employeeId');
    return jsonRows(row['contractDecisions'])
        .map(contractDecisionFromJson)
        .toList();
  }

  /// Answers the open question about the employee's fixed term and returns
  /// the employee as saved, with what a leaving date did to the planning.
  Future<({Employee employee, ExitPlanning? exitPlanning})> decideContract(
    String employeeId,
    ContractAnswer answer, {
    DateTime? newContractEnd,
    String note = '',
  }) async {
    final row = await _request(
      '/employees/$employeeId/contract-decision',
      data: {
        'decision': answer.key,
        if (newContractEnd != null) 'newContractEnd': apiDate(newContractEnd),
        'note': note,
      },
    );
    return (
      employee: employeeFromJson(row),
      exitPlanning: exitPlanningFromJson(row['exitPlanning']),
    );
  }

  Future<void> deleteEmployeeWage(String employeeId, String wageId) async {
    await _request(
      '/employees/$employeeId/wages/$wageId',
      method: 'DELETE',
      emptyOk: true,
    );
  }

  Future<List<ServiceType>> serviceTypes() =>
      _list('/service-types', serviceTypeFromJson);
  Future<List<Payer>> payers() => _list('/payers', payerFromJson);

  /// The entries of one of the tenant's Erstgespräch lists, deactivated ones
  /// included, in their order.
  Future<List<ChoiceEntry>> clientChoices(ChoiceKind kind) =>
      _list('/settings/client-choices/${kind.key}', choiceEntryFromJson);

  /// Replaces a list: every entry in its new order; one with an id is renamed,
  /// moved or (de)activated, one without is added, one left out is removed.
  Future<List<ChoiceEntry>> saveClientChoices(
    ChoiceKind kind,
    List<ChoiceEntry> entries,
  ) async => jsonRows(
    (await _request(
      '/settings/client-choices/${kind.key}',
      method: 'PUT',
      data: {
        'items': [
          for (final entry in entries)
            {
              if (entry.id.isNotEmpty) 'id': entry.id,
              'label': entry.label,
              'active': entry.active,
            },
        ],
      },
    ))['items'],
  ).map(choiceEntryFromJson).toList();
  Future<List<Absence>> absences() => _list('/absences', absenceFromJson);
  Future<List<Notice>> notices() => _list('/notices', noticeFromJson);

  Future<void> readNotice(String id) => _request('/notices/$id/read', data: {});

  /// The caller's latest work day of today, or null before the first start.
  Future<WorkDay?> todaysWorkDay(String employeeId) async {
    final days = await _list(
      '/work-days',
      workDayFromJson,
      query: {'employeeId': employeeId},
    );
    return days.isEmpty ? null : days.last;
  }

  /// Sends a queued start or end of the caller's work day. Its key makes a
  /// second tap or a retry harmless.
  Future<WorkDay> sendWorkDay(QueuedMutation mutation, DateTime now) async =>
      workDayFromJson(
        await _request(
          mutation.path,
          data: mutation.workDayBody(now),
          headers: {'Idempotency-Key': mutation.key},
        ),
      );

  /// Corrects a work day; times and start place left out keep their value.
  Future<void> correctWorkDay(
    String id, {
    DateTime? startedAt,
    DateTime? endedAt,
    String? startOrt,
    required String reason,
  }) => _request(
    '/work-days/$id',
    method: 'PUT',
    data: {
      if (startedAt != null) 'startedAt': startedAt.toUtc().toIso8601String(),
      if (endedAt != null) 'endedAt': endedAt.toUtc().toIso8601String(),
      'startOrt': ?startOrt,
      'reason': reason,
    },
  );

  Future<List<ClientAbsence>> clientAbsences(String clientId) =>
      _list('/clients/$clientId/absences', clientAbsenceFromJson);

  /// Captures a planned absence of the client; the API suspends the client's
  /// visits in it from tomorrow on.
  Future<ClientAbsenceResult> createClientAbsence(
    String clientId, {
    required DateTime start,
    required DateTime end,
    required String reason,
  }) async => clientAbsenceResultFromJson(
    await _request(
      '/clients/$clientId/absences',
      data: {
        'startDate': apiDate(start),
        'endDate': apiDate(end),
        'reason': reason,
      },
    ),
  );

  /// Changes an absence; the API suspends the visits the new span adds and
  /// plans the ones it no longer covers again.
  Future<ClientAbsenceResult> updateClientAbsence(
    String clientId,
    String id, {
    required DateTime start,
    required DateTime end,
    required String reason,
  }) async => clientAbsenceResultFromJson(
    await _request(
      '/clients/$clientId/absences/$id',
      method: 'PUT',
      data: {
        'startDate': apiDate(start),
        'endDate': apiDate(end),
        'reason': reason,
      },
    ),
  );

  /// Lifts an absence; the API plans its suspended visits again, as far as
  /// they are still ahead.
  Future<ClientAbsenceResult> deleteClientAbsence(
    String clientId,
    String id,
  ) async => clientAbsenceResultFromJson(
    await _request('/clients/$clientId/absences/$id', method: 'DELETE'),
  );

  Future<Client> client(String id) async =>
      clientFromJson(await _request('/clients/$id'));

  Future<List<CareLevelEntry>> careLevels(String clientId) =>
      _list('/clients/$clientId/care-levels', careLevelEntryFromJson);

  /// Adds a Pflegegrad entry, or corrects [id]. A second entry on one day is
  /// refused with an [ApiError] on `validFrom`.
  Future<void> saveCareLevel(
    String clientId, {
    String? id,
    required int careLevel,
    DateTime? validFrom,
  }) => _request(
    ['/clients/$clientId/care-levels', ?id].join('/'),
    method: id == null ? 'POST' : 'PUT',
    data: {
      'careLevel': careLevel,
      'validFrom': validFrom == null ? '' : apiDate(validFrom),
    },
  );

  Future<void> deleteCareLevel(String clientId, String id) =>
      _delete('/clients/$clientId/care-levels/$id');

  Future<List<ClientAddonPrice>> clientAddonPrices(String clientId) =>
      _list('/clients/$clientId/addon-prices', clientAddonPriceFromJson);

  /// Agrees an own amount per visit for a flat add-on of the client. An
  /// overlapping period is refused with an [ApiError] on `validFrom`.
  Future<ClientAddonPrice> createClientAddonPrice(
    String clientId, {
    required String serviceTypeId,
    required int amountCents,
    required DateTime validFrom,
    DateTime? validTo,
    required String note,
  }) async => clientAddonPriceFromJson(
    await _request(
      '/clients/$clientId/addon-prices',
      data: clientAddonPriceToJson(
        serviceTypeId: serviceTypeId,
        amountCents: amountCents,
        validFrom: validFrom,
        validTo: validTo,
        note: note,
      ),
    ),
  );

  Future<ClientAddonPrice> updateClientAddonPrice(
    String clientId,
    String id, {
    required String serviceTypeId,
    required int amountCents,
    required DateTime validFrom,
    DateTime? validTo,
    required String note,
  }) async => clientAddonPriceFromJson(
    await _request(
      '/clients/$clientId/addon-prices/$id',
      method: 'PUT',
      data: clientAddonPriceToJson(
        serviceTypeId: serviceTypeId,
        amountCents: amountCents,
        validFrom: validFrom,
        validTo: validTo,
        note: note,
      ),
    ),
  );

  Future<void> deleteClientAddonPrice(String clientId, String id) =>
      _delete('/clients/$clientId/addon-prices/$id');

  /// The year's vacation figures of one employee (current year by default).
  Future<VacationBalance> vacationBalance(
    String employeeId, {
    int? year,
  }) async => vacationBalanceFromJson(
    await _request(
      '/absences/balance',
      query: {'employeeId': employeeId, 'year': ?year},
    ),
  );

  /// Planned visits of the absent employee that fall into the absence.
  Future<List<AffectedVisit>> affectedVisits(String absenceId) =>
      _list('/absences/$absenceId/affected-visits', affectedVisitFromJson);

  /// NRW public holidays of [year] by ISO date.
  Future<Map<String, String>> holidays(int year) async =>
      holidaysFromJson(await _request('/holidays', query: {'year': year}));

  /// Invoices, narrowed to those with visits of [team] and [location] when set.
  Future<List<Invoice>> invoices({String team = '', String location = ''}) =>
      _list(
        '/invoices',
        invoiceFromJson,
        query: {
          if (team.isNotEmpty) 'team': team,
          if (location.isNotEmpty) 'location': location,
        },
      );

  /// Issued invoices of the dashboard's team and location.
  Future<List<Invoice>> openInvoices(DashboardQuery query) => _list(
    '/invoices',
    invoiceFromJson,
    query: {
      'status': 'issued',
      if (query.team.isNotEmpty) 'team': query.team,
      if (query.location.isNotEmpty) 'location': query.location,
    },
  );

  Future<DashboardSummary> dashboard(DashboardQuery query) async =>
      dashboardSummaryFromJson(
        await _request(
          '/dashboard',
          query: {
            'month': apiMonth(query.month),
            if (query.team.isNotEmpty) 'team': query.team,
            if (query.location.isNotEmpty) 'location': query.location,
          },
        ),
      );

  /// The clients whose series do not cover their care demand in the week of
  /// [monday].
  Future<List<OpenDemand>> openDemand(DateTime monday) => _list(
    '/care-demand/open',
    openDemandFromJson,
    query: {'week': apiDate(monday)},
  );

  /// The carers who can take the weekdays of [choice], ranked.
  Future<SubstituteSuggestions> careCandidates(
    String clientId,
    CareSeriesChoice choice,
  ) async => substituteSuggestionsFromJson(
    await _request(
      '/clients/$clientId/care-demand/candidates',
      query: choice.toQuery(),
    ),
  );

  /// Plans the demand of a client into one series per weekday, all or none.
  /// A conflict throws an [ApiError] whose details list them per weekday.
  Future<({List<Assignment> series, List<String> warnings})> planCareDemand(
    String clientId,
    CareSeriesChoice choice,
  ) async {
    final data = await _request(
      '/clients/$clientId/care-demand/series',
      data: choice.toJson(),
    );
    return (
      series: [
        for (final row in jsonRows(data['items'])) assignmentFromJson(row),
      ],
      warnings: _warningsOf(data),
    );
  }

  Future<UtilizationReport> utilization(UtilizationQuery query) async =>
      utilizationReportFromJson(
        await _request(
          '/utilization',
          query: {
            'month': apiMonth(query.month),
            if (query.to != null) 'to': apiMonth(query.to!),
            if (query.team.isNotEmpty) 'team': query.team,
            if (query.employmentType.isNotEmpty)
              'employmentType': query.employmentType,
            if (query.location.isNotEmpty) 'location': query.location,
          },
        ),
      );

  Future<TwoWeeksReport> twoWeeks(TwoWeeksQuery query) async =>
      twoWeeksReportFromJson(
        await _request(
          '/utilization/two-weeks',
          query: {
            'week': apiDate(query.week),
            if (query.team.isNotEmpty) 'team': query.team,
            if (query.employmentType.isNotEmpty)
              'employmentType': query.employmentType,
            if (query.location.isNotEmpty) 'location': query.location,
          },
        ),
      );

  Future<BoardReport> board(BoardQuery query) async => boardReportFromJson(
    await _request(
      '/utilization/board',
      query: {
        'week': apiDate(query.week),
        if (query.team.isNotEmpty) 'team': query.team,
        if (query.employmentType.isNotEmpty)
          'employmentType': query.employmentType,
        if (query.location.isNotEmpty) 'location': query.location,
      },
    ),
  );

  /// How the cells of the board judge the card of [slotId]: every cell of the
  /// pair of weeks, ranked; or with [cell] only that cell, the way a drop onto
  /// it is judged, for a series of [intervalWeeks] weeks. [start] checks that
  /// start time only.
  Future<List<BoardSuggestion>> boardSuggestions({
    required String slotId,
    required DateTime week,
    ({String employeeId, bool weekA, int weekday})? cell,
    int? intervalWeeks,
    String? start,
  }) async {
    final data = await _request(
      '/utilization/board/suggestions',
      data: {
        'slotId': slotId,
        'week': apiDate(week),
        'start': ?start,
        if (cell != null)
          'cell': {
            'employeeId': cell.employeeId,
            'week': cell.weekA ? 'a' : 'b',
            'weekday': cell.weekday,
          },
        'intervalWeeks': ?intervalWeeks,
      },
    );
    return jsonRows(data['cells']).map(boardSuggestionFromJson).toList();
  }

  /// Lays the card of a client into a series, like [planCareDemand], and
  /// answers with the rows and cards of the board for [board].
  Future<
    ({List<Assignment> series, List<String> warnings, BoardChanges? board})
  >
  dropBoardCard(
    String clientId,
    CareSeriesChoice choice,
    DateTime board,
  ) async {
    final data = await _request(
      '/clients/$clientId/care-demand/series',
      query: {'board': apiDate(board)},
      data: choice.toJson(),
    );
    return (
      series: [
        for (final row in jsonRows(data['items'])) assignmentFromJson(row),
      ],
      warnings: _warningsOf(data),
      board: data['board'] is Map
          ? boardChangesFromJson(data['board'] as Json)
          : null,
    );
  }

  /// Moves the series [assignmentId] from [from] on to [employeeId] and
  /// [weekday], and answers with the rows and cards of the board for [board].
  /// A 14-day series starts again in [anchorWeek].
  Future<({List<String> warnings, BoardChanges? board})> moveBoardSeries(
    String assignmentId, {
    required DateTime from,
    required String employeeId,
    required int weekday,
    required DateTime board,
    int? intervalWeeks,
    DateTime? anchorWeek,
  }) async {
    final data = await _request(
      '/assignments/$assignmentId/split',
      query: {'board': apiDate(board)},
      data: {
        'from': apiDate(from),
        'employeeId': employeeId,
        'weekday': weekday,
        'intervalWeeks': ?intervalWeeks,
        if (anchorWeek != null) 'anchorWeek': apiDate(anchorWeek),
      },
    );
    return (
      warnings: _warningsOf(data),
      board: data['board'] is Map
          ? boardChangesFromJson(data['board'] as Json)
          : null,
    );
  }

  Future<void> deleteAssignment(String id) async =>
      _request('/assignments/$id', method: 'DELETE', emptyOk: true);

  Future<UtilizationDetail> utilizationDetail(
    String id,
    DateTime month,
  ) async => utilizationDetailFromJson(
    await _request('/utilization/$id', query: {'month': apiMonth(month)}),
  );
  Future<List<Visit>> visits() => _list('/visits', visitFromJson);

  /// Visits planned from [first] to [last], both calendar days inclusive.
  Future<List<Visit>> visitsBetween(
    DateTime first,
    DateTime last, {
    String? clientId,
  }) => _list(
    '/visits',
    visitFromJson,
    query: {'from': apiDate(first), 'to': apiDate(last), 'clientId': ?clientId},
  );
  Future<List<Trip>> trips() => _list('/trips', tripFromJson);
  Future<({List<MileageRate> items, int current})> mileageRates() async {
    final body = await _request('/mileage-rates');
    return (
      items: jsonRows(body['items']).map(mileageRateFromJson).toList(),
      current:
          (body['currentRateCents'] as num?)?.toInt() ??
          defaultMileageRateCents,
    );
  }

  Future<void> setMileageRate(DateTime validFrom, int rateCents) => _request(
    '/mileage-rates',
    data: {'validFrom': apiDate(validFrom), 'rateCents': rateCents},
  );

  Future<List<TripCorrection>> tripCorrections(String id) =>
      _list('/trips/$id/corrections', tripCorrectionFromJson);

  Future<Trip> correctTrip(String id, double km, String reason) async =>
      tripFromJson(
        await _request(
          '/trips/$id/correct',
          data: {'distanceKm': km, 'reason': reason},
        ),
      );

  Future<List<TravelStatement>> statements() =>
      _list('/travel-statements', statementFromJson);

  Future<({List<Assignment> assignments, String reminder})> schedule([
    DateTime? monday,
  ]) async {
    final row = await _request(
      '/schedule',
      query: monday == null ? null : {'weekStart': apiDate(monday)},
    );
    return (
      assignments: assignmentsFromSchedule(row),
      reminder: planReminderFromSchedule(row),
    );
  }

  Future<({int published, int republished})> publishWeek(
    DateTime monday,
  ) async {
    final data = await _request(
      '/schedule/publish',
      data: {'weekStart': apiDate(monday)},
    );
    return (
      published: (data['published'] as num).toInt(),
      republished: (data['republished'] as num).toInt(),
    );
  }

  Future<({Visit visit, List<String> warnings})> substituteVisit(
    String visitId,
    String employeeId,
  ) async {
    final data = await _request(
      '/visits/$visitId/substitute',
      data: {'employeeId': employeeId},
    );
    return (
      visit: visitFromJson(data['visit'] as Json),
      warnings: _warningsOf(data),
    );
  }

  /// The ranked substitutes for a visit, with reasons and warnings.
  Future<SubstituteSuggestions> substituteSuggestions(String visitId) async =>
      substituteSuggestionsFromJson(
        await _request('/visits/$visitId/substitute-suggestions'),
      );

  Future<void> updateVisitHint(String visitId, String hint) async {
    await _request(
      '/visits/$visitId/hint',
      method: 'PUT',
      data: {'hint': hint},
    );
  }

  /// Marks a client without app access as informed by phone.
  Future<Visit> markClientInformed(String visitId) async =>
      visitFromJson(await _request('/visits/$visitId/client-informed'));

  /// Resolves an unplanned holiday visit: [action] is `keep` (let it take
  /// place on the holiday) or `cancel`.
  Future<Visit> resolveUnplanned(String visitId, String action) async =>
      visitFromJson(
        await _request(
          '/visits/$visitId/resolve-unplanned',
          data: {'action': action},
        ),
      );

  /// Moves one visit; the series stays as it is.
  Future<({Visit visit, List<String> warnings})> rescheduleVisit(
    String visitId, {
    required DateTime date,
    required String start,
    required String end,
    required String employeeId,
  }) async {
    final data = await _request(
      '/visits/$visitId/reschedule',
      method: 'PUT',
      data: {
        'date': apiDate(date),
        'startTime': start,
        'endTime': end,
        'employeeId': employeeId,
      },
    );
    return (
      visit: visitFromJson(data['visit'] as Json),
      warnings: _warningsOf(data),
    );
  }

  static Json _actualTimes(
    DateTime start,
    DateTime end,
    String reason, {
    String lockedMonthReason = '',
  }) => {
    'actualStart': start.toUtc().toIso8601String(),
    'actualEnd': end.toUtc().toIso8601String(),
    'reason': reason,
    if (lockedMonthReason.isNotEmpty) 'lockedMonthReason': lockedMonthReason,
  };

  /// Marks a planned or running visit as `cancelled` or `missed`. A
  /// cancellation names who cancelled, `client` or `service`, and when; the
  /// API decides from them whether it counts as an outage.
  Future<Visit> cancelVisit(
    String visitId, {
    required String status,
    required String reason,
    String? cancelledBy,
    DateTime? cancelledAt,
  }) async => visitFromJson(
    await _request(
      '/visits/$visitId/cancel',
      data: {
        'status': status,
        'reason': reason,
        'cancelledBy': ?cancelledBy,
        if (cancelledAt != null)
          'cancelledAt': cancelledAt.toUtc().toIso8601String(),
      },
    ),
  );

  /// Sets the actual times of a visit and completes it.
  Future<Visit> correctVisitTimes(
    String visitId, {
    required DateTime start,
    required DateTime end,
    required String reason,
    String lockedMonthReason = '',
  }) async => visitFromJson(
    await _request(
      '/visits/$visitId/actual-times',
      method: 'PUT',
      data: _actualTimes(
        start,
        end,
        reason,
        lockedMonthReason: lockedMonthReason,
      ),
    ),
  );

  /// Adds a completed past visit.
  Future<Visit> addVisitAfterTheFact({
    required String clientId,
    required String employeeId,
    required String serviceTypeId,
    required DateTime start,
    required DateTime end,
    required String reason,
  }) async => visitFromJson(
    await _request(
      '/visits',
      data: {
        'clientId': clientId,
        'employeeId': employeeId,
        'serviceTypeId': serviceTypeId,
        ..._actualTimes(start, end, reason),
      },
    ),
  );

  /// Saves [assignment] over its series and returns the soft warnings.
  Future<List<String>> updateAssignment(
    Assignment assignment, {
    SeriesRhythm? rhythm,
  }) async => _warningsOf(
    await _request(
      '/assignments/${assignment.id}',
      method: 'PUT',
      data: assignmentUpdateToJson(assignment, rhythm: rhythm),
    ),
  );

  /// Ends the series of [assignment] the day before [from] and continues it
  /// from [from] with the employee, weekday and time of [assignment]. Returns
  /// the soft warnings.
  Future<List<String>> splitAssignment(
    Assignment assignment,
    DateTime from, {
    SeriesRhythm? rhythm,
  }) async => _warningsOf(
    await _request(
      '/assignments/${assignment.id}/split',
      data: {
        'from': apiDate(from),
        'employeeId': assignment.employeeId,
        'weekday': assignment.weekday,
        'startTime': assignment.start,
        'endTime': assignment.end,
        if (rhythm != null) ...seriesRhythmToJson(rhythm),
      },
    ),
  );

  static List<String> _warningsOf(Json data) => [
    for (final w in data['warnings'] as List? ?? []) '$w',
  ];

  Future<TravelStatement> generateStatement(
    String employeeId,
    DateTime month,
  ) async => statementFromJson(
    await _request(
      '/travel-statements/generate',
      data: {'employeeId': employeeId, 'month': apiMonth(month)},
    ),
  );

  Future<TravelStatement> submitStatement(String id) async => statementFromJson(
    await _request('/travel-statements/$id/submit', data: {}),
  );

  Future<TravelStatement> approveStatement(String id) async =>
      statementFromJson(
        await _request('/travel-statements/$id/approve', data: {}),
      );

  Future<TravelStatement> rejectStatement(String id, String reason) async =>
      statementFromJson(
        await _request(
          '/travel-statements/$id/reject',
          data: {'reason': reason},
        ),
      );

  Future<Invoice> invoice(String id) async =>
      invoiceFromJson(await _request('/invoices/$id'));

  Future<Absence> decideAbsence(String id, {required bool approve}) async =>
      absenceFromJson(
        await _request(
          '/absences/$id/${approve ? 'approve' : 'reject'}',
          data: {},
        ),
      );

  Future<Absence> createAbsence({
    String? employeeId,
    required String type,
    required DateTime start,
    required DateTime end,
    String note = '',
  }) async => absenceFromJson(
    await _request(
      '/absences',
      data: {
        'employeeId': ?employeeId,
        'type': type,
        'startDate': apiDate(start),
        'endDate': apiDate(end),
        'note': note,
      },
    ),
  );

  Future<Absence> cancelAbsence(String id) async =>
      absenceFromJson(await _request('/absences/$id/cancel', data: {}));

  Future<BillablePreview> billablePreview({
    required String clientId,
    required DateTime start,
    required DateTime end,
  }) async => billablePreviewFromJson(
    await _request(
      '/invoices/billable',
      query: {
        'clientId': clientId,
        'periodStart': apiDate(start),
        'periodEnd': apiDate(end),
      },
    ),
  );

  /// The client signs a completed visit of her own; [signatureData] is a PNG
  /// data URL.
  Future<Visit> signVisit(String visitId, String signatureData) async =>
      visitFromJson(
        await _request(
          '/visits/$visitId/client-signature',
          data: {'signatureData': signatureData},
        ),
      );

  Future<CareProof> careProof(String clientId, DateTime month) async =>
      CareProof.fromJson(
        await _request(
          '/clients/$clientId/care-proof',
          query: {'month': apiMonth(month)},
        ),
      );

  Future<CareProof> signCareProof(
    String clientId,
    DateTime month,
    String signatureData, {
    Assignments? assignments,
  }) async => CareProof.fromJson(
    await _request(
      '/clients/$clientId/care-proof/signature',
      data: {
        'month': apiMonth(month),
        'signatureData': signatureData,
        if (assignments != null)
          'assignments': {
            'entlastung': assignments.entlastung,
            'verhinderung': assignments.verhinderung,
          },
      },
    ),
  );

  /// Sets which assignments are preselected when the client signs a month; an
  /// omitted one stays as it is.
  Future<void> setAssignmentDefaults(
    String clientId, {
    bool? entlastung,
    bool? verhinderung,
  }) => _request(
    '/clients/$clientId/assignment-defaults',
    method: 'PUT',
    data: {'entlastung': ?entlastung, 'verhinderung': ?verhinderung},
  );

  /// The service proofs of [month] the office has to look at.
  Future<ProofsToCheck> proofsToCheck(DateTime month) async {
    final data = await _request(
      '/care-proofs',
      query: {'month': apiMonth(month)},
    );
    List<CareProof> proofs(String key) => [
      for (final p in jsonRows(data[key])) CareProof.fromJson(p),
    ];
    return (
      open: proofs('items'),
      assignmentWithdrawn: proofs('assignmentWithdrawn'),
    );
  }

  /// Notes, or with [paper] false withdraws the note, that the client's
  /// signature is on paper.
  Future<CareProof> setPaperSignature(
    String clientId,
    DateTime month, {
    required bool paper,
  }) async => CareProof.fromJson(
    await _request(
      '/clients/$clientId/care-proof/paper',
      method: paper ? 'PUT' : 'DELETE',
      query: {'month': apiMonth(month)},
    ),
  );

  /// How far [month] is reviewed and signed, and what keeps its release.
  Future<MonthOverview> monthOverview(DateTime month) async =>
      MonthOverview.fromJson(
        await _request(
          '/care-proofs/overview',
          query: {'month': apiMonth(month)},
        ),
      );

  /// Releases [month] for billing and locks every client whose proof is
  /// complete.
  Future<MonthRelease> releaseMonth(DateTime month) async =>
      MonthRelease.fromJson(
        await _request(
          '/care-proofs/release',
          data: {'month': apiMonth(month)},
        ),
      );

  /// The visits of [day] in the caller's team, for the day review.
  Future<ReviewDay> visitReview(DateTime day) async {
    final data = await _request('/visit-review', query: {'date': apiDate(day)});
    return ReviewDay(
      day,
      [for (final v in jsonRows(data['items'])) ReviewVisit.fromJson(v)],
      workDays: [
        for (final w in jsonRows(data['workDays'])) ReviewWorkDay.fromJson(w),
      ],
    );
  }

  /// Releases the visits [ids] to billing, each on its own.
  Future<ReleaseResult> releaseVisits(List<String> ids) async =>
      ReleaseResult.fromJson(
        await _request('/visit-review/release', data: {'visitIds': ids}),
      );

  /// Sets the actual times of a visit in the day review; the release of the
  /// visit is taken back.
  Future<void> correctReviewedTimes(
    String visitId, {
    required DateTime start,
    required DateTime end,
    required String reason,
    String lockedMonthReason = '',
  }) async => _request(
    '/visits/$visitId/review-times',
    method: 'PUT',
    data: _actualTimes(
      start,
      end,
      reason,
      lockedMonthReason: lockedMonthReason,
    ),
  );

  Future<BillingRunPreview> billingRunPreview(DateTime month) async =>
      BillingRunPreview.fromJson(
        await _request(
          '/invoices/billing-run',
          query: {'month': apiMonth(month)},
        ),
      );

  /// Generates and issues the clients' invoices of [month]; a run over many
  /// clients takes longer than an ordinary request.
  Future<BillingRunResult> runBilling(
    DateTime month,
    List<String> clientIds,
  ) async => BillingRunResult.fromJson(
    await _request(
      '/invoices/billing-run',
      data: {'month': apiMonth(month), 'clientIds': clientIds},
      receiveTimeout: slowRequest,
    ),
  );

  Future<Invoice> generateInvoice({
    required String clientId,
    required DateTime start,
    required DateTime end,
  }) async => invoiceFromJson(
    await _request(
      '/invoices/generate',
      data: {
        'clientId': clientId,
        'periodStart': apiDate(start),
        'periodEnd': apiDate(end),
      },
    ),
  );

  /// Cancels an issued invoice; the answer is the credit note.
  Future<Invoice> cancelInvoice(String id, String reason) async =>
      invoiceFromJson(
        await _request('/invoices/$id/cancel', data: {'reason': reason}),
      );

  /// Issues the draft; [confirmUnsigned] accepts visits without signature,
  /// [confirmAssignment] a period the Abtretung does not cover and
  /// [overrideReason] confirms exceeding the client's budget, while
  /// [splitBudget] bills the uncovered part to the client instead.
  Future<Invoice> issueInvoice(
    String id, {
    bool confirmUnsigned = false,
    bool confirmAssignment = false,
    bool splitBudget = false,
    String? overrideReason,
  }) async => invoiceFromJson(
    await _request(
      '/invoices/$id/issue',
      data: {
        if (confirmUnsigned) 'confirmUnsigned': true,
        if (confirmAssignment) 'confirmAssignment': true,
        if (splitBudget) 'splitBudget': true,
        if (overrideReason != null) ...{
          'overrideBudget': true,
          'overrideReason': overrideReason,
        },
      },
    ),
  );

  /// The carry-over and use at other providers entered for [clientId]'s
  /// account of [year].
  Future<List<BudgetAdjustment>> budgetAdjustments(
    String clientId,
    int year,
  ) async => budgetAdjustmentsFromJson(
    await _request('/clients/$clientId/budget-account', query: {'year': year}),
  );

  /// Enters a carry-over, replacing the year's earlier one, or a use at
  /// another provider; answers with the account's adjustments.
  Future<List<BudgetAdjustment>> addBudgetAdjustment(
    String clientId,
    BudgetAdjustment a,
  ) async => budgetAdjustmentsFromJson(
    await _request(
      '/clients/$clientId/budget-adjustments',
      data: {
        'kind': a.kind,
        'fund': a.fund,
        if (a.date case final date?) 'date': apiDate(date) else 'year': a.year,
        'amountCents': a.amountCents,
        'note': a.note,
      },
    ),
  );

  Future<List<BudgetAdjustment>> deleteBudgetAdjustment(
    String clientId,
    String id,
  ) async => budgetAdjustmentsFromJson(
    await _request(
      '/clients/$clientId/budget-adjustments/$id',
      method: 'DELETE',
    ),
  );

  /// Books a payment or a cut and returns the updated invoice.
  Future<Invoice> bookPayment(String invoiceId, InvoicePayment b) async =>
      invoiceFromJson(
        await _request(
          '/invoices/$invoiceId/payments',
          data: {
            'kind': b.kind,
            'date': apiDate(b.date),
            'amountCents': b.amountCents,
            if (b.method.isNotEmpty) 'method': b.method,
            if (b.reference.isNotEmpty) 'reference': b.reference,
            if (b.reason.isNotEmpty) 'reason': b.reason,
          },
        ),
      );

  /// Moves the due date of an issued invoice to an agreed payment date.
  Future<Invoice> moveDueDate(
    String invoiceId,
    DateTime dueDate,
    String note,
  ) async => invoiceFromJson(
    await _request(
      '/invoices/$invoiceId/due-date',
      method: 'PUT',
      data: {'dueDate': apiDate(dueDate), if (note.isNotEmpty) 'note': note},
    ),
  );

  /// Blocks the invoice from dunning, with the reason only staff see.
  Future<Invoice> setDunningBlock(
    String invoiceId,
    String reason,
    DateTime? until,
  ) async => invoiceFromJson(
    await _request(
      '/invoices/$invoiceId/dunning-block',
      method: 'PUT',
      data: {'reason': reason, if (until != null) 'until': apiDate(until)},
    ),
  );

  Future<Invoice> clearDunningBlock(String invoiceId) async => invoiceFromJson(
    await _request('/invoices/$invoiceId/dunning-block', method: 'DELETE'),
  );

  Future<Invoice> deletePayment(String invoiceId, String paymentId) async =>
      invoiceFromJson(
        await _request(
          '/invoices/$invoiceId/payments/$paymentId',
          method: 'DELETE',
        ),
      );

  Future<({List<DunningItem> items, List<int> fees})> dunning() async {
    final body = await _request('/dunning');
    final fees = (body['feeCents'] as List<dynamic>?)?.cast<int>();
    return (
      items: jsonRows(body['items']).map(dunningItemFromJson).toList(),
      fees: fees ?? defaultDunningFees,
    );
  }

  Future<List<ModuleState>> modules() =>
      _list('/modules', ModuleState.fromJson);

  Future<PermissionCatalog> permissions() async =>
      PermissionCatalog.fromJson(await _request('/permissions'));

  Future<List<RoleInfo>> roles() => _list('/roles', RoleInfo.fromJson);

  /// Answers 422 with `fields`, 409 for a taken key and 403 when the role
  /// would grant more than the caller holds.
  Future<RoleInfo> createRole({
    required String key,
    required String name,
    required String kind,
    required List<String> permissions,
  }) async => RoleInfo.fromJson(
    await _request(
      '/roles',
      data: {
        'key': key,
        'name': name,
        'kind': kind,
        'permissions': permissions,
      },
    ),
  );

  Future<RoleInfo> updateRole(
    String key, {
    required String name,
    required List<String> permissions,
  }) async => RoleInfo.fromJson(
    await _request(
      '/roles/$key',
      method: 'PUT',
      data: {'name': name, 'permissions': permissions},
    ),
  );

  /// Answers 409 with reason `role_in_use` while logins hold the role.
  Future<void> deleteRole(String key) => _delete('/roles/$key');

  /// Answers 409 with reason `module_in_use`, `module_prerequisite_inactive`
  /// or `core_module` and the blocking keys in `modules`.
  Future<List<ModuleState>> switchModule(
    String key, {
    required bool enabled,
  }) async => jsonRows(
    (await _request(
      '/modules/$key',
      data: {'enabled': enabled},
      method: 'PUT',
    ))['items'],
  ).map(ModuleState.fromJson).toList();

  Future<DatevSettings> datevSettings() async =>
      datevSettingsFromJson(await _request('/invoices/export/settings'));

  /// Answers 400 with a German message when a number is out of range.
  Future<DatevSettings> setDatevSettings(DatevSettings settings) async =>
      datevSettingsFromJson(
        await _request(
          '/invoices/export/settings',
          data: settings.toJson(),
          method: 'PUT',
        ),
      );

  Future<List<int>> setDunningFees(List<int> fees) async {
    final body = await _request(
      '/dunning/fees',
      data: {'feeCents': fees},
      method: 'PUT',
    );
    return (body['feeCents'] as List<dynamic>).cast<int>();
  }

  /// Escalates from [fromLevel], the level the caller saw. The server answers
  /// 409 when the stored level differs, so a repeated request is harmless.
  Future<void> escalateDunning(
    String invoiceId, {
    required int fromLevel,
    String note = '',
  }) => _request(
    '/invoices/$invoiceId/dunning',
    data: {'fromLevel': fromLevel, 'note': note},
  );

  /// The tenant's master data, invoice details and retention periods, from
  /// one request.
  Future<
    ({
      TenantProfile profile,
      BillingDetails billing,
      RetentionPeriods retention,
    })
  >
  tenantSettings() async {
    final row = await _request('/tenant');
    return (
      profile: tenantProfileFromJson(row),
      billing: billingDetailsFromJson(row),
      retention: retentionFromJson(row),
    );
  }

  /// Sets the weekly hours from which an employee counts as full time.
  Future<TenantProfile> saveFullTimeHours(double hours) async =>
      tenantProfileFromJson(
        await _request(
          '/tenant/full-time-hours',
          method: 'PUT',
          data: {'fullTimeWeeklyHours': hours},
        ),
      );

  /// Sets the day by which carried-over vacation must be taken.
  Future<TenantProfile> saveVacationCarryoverCutoff(int month, int day) async =>
      tenantProfileFromJson(
        await _request(
          '/tenant/vacation-carryover-cutoff',
          method: 'PUT',
          data: {'month': month, 'day': day},
        ),
      );

  Future<TenantProfile> saveTenantProfile(TenantProfile profile) async =>
      tenantProfileFromJson(
        await _request(
          '/tenant/profile',
          method: 'PUT',
          data: {
            'name': profile.name,
            'street': profile.street,
            'zip': profile.zip,
            'city': profile.city,
            'phone': profile.phone,
            'email': profile.email,
          },
        ),
      );

  Future<BillingDetails> saveBillingDetails(BillingDetails details) async =>
      billingDetailsFromJson(
        await _request(
          '/tenant',
          method: 'PUT',
          data: {
            'taxId': details.taxId,
            'ikNumber': details.ikNumber,
            'accountHolder': details.accountHolder,
            'iban': details.iban,
            'bic': details.bic,
            'bankName': details.bankName,
            'invoiceFooter': details.invoiceFooter,
            'paymentTermDays': details.paymentTermDays,
            'payerPaymentTermDays': details.payerPaymentTermDays,
          },
        ),
      );

  Future<Visit> visit(String id) async =>
      visitFromJson(await _request('/visits/$id'));

  /// Sends a queued check-in or check-out. Its key makes a retry harmless.
  Future<Visit> sendVisitMutation(QueuedMutation mutation) async =>
      visitFromJson(
        await _request(
          mutation.path,
          data: mutation.body,
          method: mutation.method,
          headers: {'Idempotency-Key': mutation.key},
        ),
      );

  /// Sends a queued signature of a travel statement. Its key makes a retry
  /// harmless.
  Future<TravelStatement> sendStatementSignature(
    QueuedMutation mutation,
  ) async => statementFromJson(
    await _request(
      mutation.path,
      data: mutation.payload,
      headers: {'Idempotency-Key': mutation.key},
    ),
  );

  /// Sends a queued photo or voice memo as a multipart upload. Like check-in,
  /// its key makes a retry harmless.
  Future<AttachmentInfo> sendAttachment(
    QueuedMutation mutation,
    Uint8List bytes,
  ) async => attachmentFromJson(
    await _request(
      mutation.path,
      data: FormData.fromMap({
        'file': MultipartFile.fromBytes(
          bytes,
          filename: mutation.payload['filename'] as String,
        ),
      }),
      headers: {'Idempotency-Key': mutation.key},
    ),
  );

  Future<List<AttachmentInfo>> attachments(String visitId) =>
      _list('/visits/$visitId/attachments', attachmentFromJson);

  Future<Client> createClient(Client client) async =>
      clientFromJson(await _request('/clients', data: clientToJson(client)));

  /// Saves [client]; a set or moved contract end also reports what that did
  /// to the planning. The Pflegegrad is left out: its history changes it, and a
  /// copy loaded yesterday could undo a level that starts today.
  Future<({Client client, ContractEnd? contractEnd})> updateClient(
    Client client,
  ) async {
    final row = await _request(
      '/clients/${client.id}',
      data: clientToJson(client)
        ..remove('careLevel')
        ..remove('careLevelSince'),
      method: 'PUT',
    );
    return (
      client: clientFromJson(row),
      contractEnd: contractEndFromJson(row['contractEnd']),
    );
  }

  /// Replaces the care demand of a client without touching the other client
  /// data; the answer is what the server stored.
  Future<CareDemand?> putCareDemand(
    String clientId,
    CareDemand? demand,
  ) async => careDemandFromJson(
    (await _request(
      '/clients/$clientId/care-demand',
      data: careDemandToJson(demand),
      method: 'PUT',
    ))['careDemand'],
  );

  /// Adds an Einsatz to the care demand of a client; the answer is what the
  /// server stored. The fifth one is refused with 422.
  Future<CareSlot> createCareSlot(String clientId, CareSlot slot) async =>
      careSlotFromJson(
        await _request(
          '/clients/$clientId/care-demand/slots',
          data: careSlotToJson(slot),
          method: 'POST',
        ),
      );

  /// Replaces an Einsatz; the answer is what the server stored.
  Future<CareSlot> updateCareSlot(String clientId, CareSlot slot) async =>
      careSlotFromJson(
        await _request(
          '/clients/$clientId/care-demand/slots/${slot.id}',
          data: careSlotToJson(slot),
          method: 'PUT',
        ),
      );

  /// Removes an Einsatz; its series stay, without a slot.
  Future<void> deleteCareSlot(String clientId, String slotId) async {
    await _request(
      '/clients/$clientId/care-demand/slots/$slotId',
      method: 'DELETE',
      emptyOk: true,
    );
  }

  Future<List<ClientDocument>> clientDocuments(String clientId) =>
      _list('/clients/$clientId/documents', clientDocumentFromJson);

  /// Stores [bytes] as a contract document of [kind] for the client.
  Future<ClientDocument> uploadClientDocument(
    String clientId,
    String kind,
    String filename,
    Uint8List bytes,
  ) async => clientDocumentFromJson(
    await _request(
      '/clients/$clientId/documents',
      query: {'kind': kind},
      data: FormData.fromMap({
        'file': MultipartFile.fromBytes(bytes, filename: filename),
      }),
    ),
  );

  /// Stores [bytes] as the client's photo, replacing any earlier one. The
  /// office confirms the client's consent with the upload.
  Future<({bool hasPhoto, String photoVersion})> uploadClientPhoto(
    String clientId,
    String filename,
    Uint8List bytes,
  ) async {
    final saved = await _request(
      '/clients/$clientId/photo',
      method: 'PUT',
      data: FormData.fromMap({
        'consent': 'true',
        'photo': MultipartFile.fromBytes(bytes, filename: filename),
      }),
    );
    return (
      hasPhoto: saved['hasPhoto'] == true,
      photoVersion: saved['photoVersion'] as String? ?? '',
    );
  }

  Future<void> removeClientPhoto(String clientId) =>
      _delete('/clients/$clientId/photo');

  Future<List<EmployeeDocument>> employeeDocuments(String employeeId) =>
      _list('/employees/$employeeId/documents', employeeDocumentFromJson);

  /// Files a document of [kind] with its file.
  Future<EmployeeDocument> uploadEmployeeDocument(
    String employeeId, {
    required String kind,
    required DateTime checkedOn,
    DateTime? validUntil,
    String note = '',
    required String filename,
    required Uint8List bytes,
  }) async {
    final fields = {
      'kind': kind,
      'checkedOn': apiDate(checkedOn),
      if (validUntil != null) 'validUntil': apiDate(validUntil),
      'note': note,
    };
    return employeeDocumentFromJson(
      await _request(
        '/employees/$employeeId/documents',
        data: FormData.fromMap({
          ...fields,
          'file': MultipartFile.fromBytes(bytes, filename: filename),
        }),
      ),
    );
  }

  Future<void> deleteEmployeeDocument(String employeeId, String documentId) =>
      _request(
        '/employees/$employeeId/documents/$documentId',
        method: 'DELETE',
        emptyOk: true,
      );

  Future<ClientNumberFormat> clientNumberFormat() async =>
      clientNumberFormatFromJson(await _request('/tenant/client-numbers'));

  Future<void> setClientNumberFormat(ClientNumberFormat format) => _request(
    '/tenant/client-numbers',
    method: 'PUT',
    data: {
      'prefix': format.prefix,
      'nextNumber': format.nextNumber,
      'digits': format.digits,
    },
  );

  Future<List<DocumentInterval>> documentIntervals() =>
      _list('/tenant/document-intervals', documentIntervalFromJson);

  /// Sets the review interval of [kind]: [months], none when null, or the
  /// default again with [reset].
  Future<DocumentInterval> setDocumentInterval(
    String kind, {
    int? months,
    bool reset = false,
  }) async => documentIntervalFromJson(
    await _request(
      '/tenant/document-intervals',
      method: 'PUT',
      data: {'kind': kind, if (reset) 'reset': true else 'months': months},
    ),
  );

  /// What erasing the person would do, without changing anything.
  Future<ErasurePlan> erasurePlan(PersonKind kind, String id) async =>
      erasurePlanFromJson(await _request('/${kind.path}/$id/erasure'));

  /// Deletes or archives the person; [confirmName] must be their full name.
  Future<void> erase(PersonKind kind, String id, String confirmName) =>
      _request(
        '/${kind.path}/$id/erasure',
        method: 'POST',
        data: {'confirmName': confirmName},
      );

  /// Archived records of [kind], for data access requests after archiving.
  Future<List<T>> archived<T>(PersonKind kind, T Function(Json) parse) => _list(
    '/${kind.path}',
    parse,
    query: {'archived': 'true', 'active': 'all'},
  );

  Future<RetentionPeriods> setRetentionPeriods(
    RetentionPeriods periods,
  ) async => retentionFromJson(
    await _request(
      '/tenant/retention',
      method: 'PUT',
      data: {
        'careRecordRetentionYears': periods.careYears,
        'billingRecordRetentionYears': periods.billingYears,
      },
    ),
  );

  /// What a contract end on [endDate] would do, without saving it.
  Future<ContractEnd> contractEndPreview(
    String clientId,
    DateTime endDate,
  ) async => contractEndFromJson(
    await _request(
      '/clients/$clientId/contract-end',
      query: {'endDate': apiDate(endDate)},
    ),
  )!;

  /// The places of a five-digit postal code, empty when it is unknown. The
  /// code goes in the body: addresses end up in access logs, bodies do not.
  Future<List<String>> postcodePlaces(String plz) async {
    final body = await _request('/postcodes/lookup', data: {'plz': plz});
    return [for (final place in body['places'] as List? ?? []) '$place'];
  }

  /// Saves [employee]; an update that set or moved the exit date also
  /// reports what that did to the planning.
  /// Saves only the personnel record of [employeeId] and returns the employee
  /// as the API now holds it. The API refuses it with 403 without
  /// `personalakte.bearbeiten`.
  Future<Employee> saveEmployeePersonnel(
    String employeeId,
    Personnel personnel,
  ) async {
    await _request(
      '/employees/$employeeId',
      method: 'PUT',
      data: {'personnel': personnelToJson(personnel)},
    );
    return employeeFromJson(await _request('/employees/$employeeId'));
  }

  Future<({Employee employee, ExitPlanning? exitPlanning})> saveEmployee(
    Employee employee, {
    required bool create,
  }) async {
    final row = await _request(
      create ? '/employees' : '/employees/${employee.id}',
      data: employeeToJson(employee),
      method: create ? 'POST' : 'PUT',
    );
    return (
      employee: employeeFromJson(row),
      exitPlanning: exitPlanningFromJson(row['exitPlanning']),
    );
  }

  Future<ServiceType> saveServiceType(
    ServiceType service, {
    required bool create,
    DateTime? validFrom,
  }) async => serviceTypeFromJson(
    await _request(
      create ? '/service-types' : '/service-types/${service.id}',
      data: serviceTypeToJson(service, validFrom),
      method: create ? 'POST' : 'PUT',
    ),
  );

  Future<PayerDetail> payer(String id) async =>
      PayerDetail.fromJson(await _request('/payers/$id'));

  /// Notes, contacts, budgets, payment term and status stay when [data] leaves
  /// them out.
  Future<PayerDetail> savePayer(Json data, {String? id}) async =>
      PayerDetail.fromJson(
        await _request(
          id == null ? '/payers' : '/payers/$id',
          data: data,
          method: id == null ? 'POST' : 'PUT',
        ),
      );

  /// Returns `deleted` or `deactivated`; referenced entries are only deactivated.
  Future<String> removeCatalogEntry(String collection, String id) async =>
      (await _request('/$collection/$id', method: 'DELETE'))['result']
          as String;

  /// Creates a series; with [secondEmployeeId] the two series of a double
  /// staffing, of which the first is returned.
  Future<({Assignment assignment, List<String> warnings})> createAssignment(
    Assignment assignment,
    DateTime validFrom, {
    String? secondEmployeeId,
  }) async {
    final data = await _request(
      '/assignments',
      data: assignmentToJson(
        assignment,
        validFrom,
        secondEmployeeId: secondEmployeeId,
      ),
    );
    final pair = jsonRows(data['assignments']);
    return (
      assignment: assignmentFromJson(
        pair.isEmpty ? data : pair.first,
        color: assignment.color,
      ),
      warnings: _warningsOf(data),
    );
  }

  /// Gives the series [id] a second carer: fills the open seat of a double
  /// staffing or makes a single series a double one.
  Future<void> addSecondEmployee(String id, String employeeId) => _request(
    '/assignments/$id/second-employee',
    data: {'employeeId': employeeId},
  );

  Future<Json> chat(String message, List<Json> history) => _request(
    '/assistant/chat',
    data: {'message': message, 'history': history},
  );

  Future<AssistantCapabilities> assistantCapabilities() async =>
      AssistantCapabilities.fromJson(await _request('/assistant/capabilities'));

  Future<Json> confirmAssistantAction(String id) =>
      _request('/assistant/confirm', data: {'id': id});

  Future<List<ApiKey>> apiKeys() => _list('/api-keys', ApiKey.fromJson);

  Future<String> createApiKey(
    String name, {
    List<String> allowedCidrs = const [],
  }) async =>
      (await _request(
            '/api-keys',
            data: {
              'name': name,
              if (allowedCidrs.isNotEmpty) 'allowedCidrs': allowedCidrs,
            },
          ))['key']
          as String;

  /// Connected MCP apps: the caller's own, or the whole tenant's for office
  /// and pdl users.
  Future<List<ConnectedApp>> connectedApps({required bool tenant}) => _list(
    '/oauth/grants',
    ConnectedApp.fromJson,
    query: {if (tenant) 'scope': 'tenant'},
  );

  Future<void> disconnectApp(String id) => _delete('/oauth/grants/$id');

  Future<void> _delete(String path) async {
    try {
      await _dio.delete<void>(path);
    } on DioException catch (error) {
      throw error.error is ApiError ? error.error! : ApiError.fromDio(error);
    }
  }

  Future<void> deleteApiKey(String id) => _delete('/api-keys/$id');

  Future<List<UserAccount>> users() => _list('/users', UserAccount.fromJson);

  /// Creates a login with [roles]. A single system role goes out as its
  /// legacy `role`, which APIs before several roles per login need and
  /// later ones still accept.
  Future<CreatedUser> createUser({
    required String email,
    required List<String> roles,
    String? employeeId,
    String? clientId,
  }) async {
    final legacy = _legacyRoleOf(roles);
    final data = await _request(
      '/users',
      data: {
        'email': email,
        if (legacy != null) 'role': legacy else 'roles': roles,
        'employeeId': ?employeeId,
        'clientId': ?clientId,
      },
    );
    return (
      user: UserAccount.fromJson(data['user'] as Json),
      invitation: InvitationResult.fromJson(
        data,
        fallback: data['link'] as Json?,
      ),
    );
  }

  /// The legacy role name when [roles] is a single system role, else null.
  static String? _legacyRoleOf(List<String> roles) =>
      roles.length == 1 ? _legacyNames[roles.single] : null;

  static final _legacyNames = {
    for (final MapEntry(:key, :value) in legacyRoleKeys.entries) value: key,
  };

  Future<UserAccount> setUserBlocked(
    String id, {
    required bool blocked,
  }) async => UserAccount.fromJson(
    await _request('/users/$id/${blocked ? 'block' : 'unblock'}', data: {}),
  );

  /// Replaces the roles of a login. Answers 409 `last_office`, 400
  /// `role_kind` and 403 beyond the caller's reach. An API without
  /// `PUT /users/{id}/roles` takes a single system role the old way.
  Future<UserAccount> setUserRoles(String id, List<String> roles) async {
    try {
      return UserAccount.fromJson(
        await _request(
          '/users/$id/roles',
          method: 'PUT',
          data: {'roles': roles},
        ),
      );
    } on ApiError catch (error) {
      final legacy = _legacyRoleOf(roles);
      if (error.status != 404 && error.status != 405) rethrow;
      if (legacy == null) {
        throw const ApiError(
          'Der Server kann noch keine mehreren oder eigenen Rollen speichern.',
        );
      }
      return UserAccount.fromJson(
        await _request(
          '/users/$id/role',
          method: 'PUT',
          data: {'role': legacy},
        ),
      );
    }
  }

  Future<PasswordLink> resetUserPassword(String id) async =>
      PasswordLink.fromJson(
        await _request('/users/$id/password-reset', data: {}),
      );

  Future<InvitationResult> resendInvitation(String id) async {
    final data = await _request('/users/$id/invitation', data: {});
    return InvitationResult.fromJson(
      data,
      fallback: data['token'] is String ? data : null,
    );
  }

  /// One page of the tenant's change log, newest first. [cursor] is the
  /// `nextCursor` of the page before.
  Future<ChangeFeed> changes(
    ChangeFilter filter, {
    String? cursor,
    int limit = 50,
  }) async => ChangeFeed.fromJson(
    await _request(
      '/changes',
      query: {...filter.toQuery(), 'cursor': ?cursor, 'limit': limit},
    ),
  );

  /// One page of the tenant's access log, newest first.
  Future<AccessFeed> access(
    AccessFilter filter, {
    String? cursor,
    int limit = 50,
  }) async => AccessFeed.fromJson(
    await _request(
      '/access',
      query: {...filter.toQuery(), 'cursor': ?cursor, 'limit': limit},
    ),
  );

  Future<EntityHistory> entityHistory(String entity, String id) async =>
      EntityHistory.fromJson(await _request('/history/$entity/$id'));

  Future<VersionDetail> entityVersion(
    String entity,
    String id,
    int version,
  ) async =>
      VersionDetail.fromJson(await _request('/history/$entity/$id/$version'));

  Future<List<WebhookSubscription>> webhooks() =>
      _list('/webhooks', WebhookSubscription.fromJson);

  Future<WebhookSubscription> webhook(String id) async =>
      WebhookSubscription.fromJson(await _request('/webhooks/$id'));

  Future<List<WebhookEventType>> webhookEventTypes() =>
      _list('/webhooks/event-types', WebhookEventType.fromJson);

  Future<WebhookWithSecret> createWebhook(
    String url,
    List<String> eventTypes,
  ) async => WebhookWithSecret.fromJson(
    await _request('/webhooks', data: {'url': url, 'eventTypes': eventTypes}),
  );

  /// Changes only the given fields; resuming also clears the failure counter.
  Future<WebhookSubscription> updateWebhook(
    String id, {
    String? url,
    List<String>? eventTypes,
    bool? active,
  }) async => WebhookSubscription.fromJson(
    await _request(
      '/webhooks/$id',
      method: 'PATCH',
      data: {'url': ?url, 'eventTypes': ?eventTypes, 'active': ?active},
    ),
  );

  Future<void> deleteWebhook(String id) => _delete('/webhooks/$id');

  Future<WebhookWithSecret> rotateWebhookSecret(String id) async =>
      WebhookWithSecret.fromJson(
        await _request('/webhooks/$id/rotate-secret', data: {}),
      );

  Future<WebhookDelivery> sendTestWebhook(String id) async =>
      WebhookDelivery.fromJson(await _request('/webhooks/$id/test', data: {}));

  Future<List<WebhookDelivery>> webhookDeliveries(String id) =>
      _list('/webhooks/$id/deliveries', WebhookDelivery.fromJson);

  Future<WebhookDelivery> retryWebhookDelivery(
    String id,
    String deliveryId,
  ) async => WebhookDelivery.fromJson(
    await _request('/webhooks/$id/deliveries/$deliveryId/retry', data: {}),
  );

  Future<ImportPreview> importPreview(
    ImportKind kind, {
    required String fileName,
    required Uint8List bytes,
    Map<String, String> mapping = const {},
    String? presetId,
    String? sheet,
  }) async => ImportPreview.fromJson(
    await _request(
      '/import/${kind.key}/preview',
      data: {
        'fileName': fileName,
        'contentBase64': base64Encode(bytes),
        'mapping': mapping,
        'presetId': ?presetId,
        'sheet': ?sheet,
      },
    ),
  );

  Future<ImportResult> runImport(
    ImportKind kind, {
    required String fileName,
    required Uint8List bytes,
    required Map<String, String> mapping,
    String? presetId,
    String? sheet,
  }) async => ImportResult.fromJson(
    await _request(
      '/import/${kind.key}',
      data: {
        'fileName': fileName,
        'contentBase64': base64Encode(bytes),
        'mapping': mapping,
        'presetId': ?presetId,
        'sheet': ?sheet,
      },
    ),
  );

  Future<List<ImportPreset>> importPresets(ImportKind kind) => _list(
    '/import/presets',
    ImportPreset.fromJson,
    query: {'kind': kind.key},
  );

  Future<ImportPreset> saveImportPreset({
    required ImportKind kind,
    required String name,
    required Map<String, String> mapping,
    bool overwrite = false,
  }) async => ImportPreset.fromJson(
    await _request(
      '/import/presets',
      data: {
        'kind': kind.key,
        'name': name,
        'mapping': mapping,
        'overwrite': overwrite,
      },
    ),
  );

  Future<void> deleteImportPreset(String id) => _delete('/import/presets/$id');
}
