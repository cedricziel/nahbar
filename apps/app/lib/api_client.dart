import 'dart:convert';

import 'package:dio/dio.dart';
import 'package:flutter/foundation.dart';

import 'api_mapping.dart';
import 'download.dart';
import 'models.dart';

class ApiError implements Exception {
  const ApiError(this.message, {this.status});

  final String message;
  final int? status;

  @override
  String toString() => message;

  factory ApiError.fromDio(DioException error) {
    final status = error.response?.statusCode;
    final body = error.response?.data;
    final detail = switch (body) {
      Map() => body['error'],
      // A failed file download arrives as undecoded bytes.
      List<int>() => _errorOf(body),
      _ => null,
    };
    final message = switch (status) {
      401 when error.requestOptions.path.endsWith('/auth/login') =>
        'E-Mail oder Passwort ist falsch.',
      401 => 'Die Sitzung ist abgelaufen. Bitte melde dich erneut an.',
      403 => 'Deine Rolle ist für diese Aktion nicht berechtigt.',
      404 when error.requestOptions.path.endsWith('/auth/login') =>
        'Die API ist unter dieser Adresse nicht erreichbar.',
      int code when code >= 500 =>
        'Der Server konnte die Anfrage nicht verarbeiten.',
      _ when status == null && error.error is! FormatException =>
        'Der Server ist nicht erreichbar. Bitte prüfe die Verbindung.',
      _ =>
        (detail is String ? detail : null) ??
            'Die API hat eine unerwartete Antwort gesendet.',
    };
    return ApiError(message, status: status);
  }
}

Object? _errorOf(List<int> bytes) {
  try {
    final body = jsonDecode(utf8.decode(bytes));
    return body is Map ? body['error'] : null;
  } on FormatException {
    return null;
  }
}

String? _filenameOf(String? disposition) =>
    RegExp(r'filename="?([^";]+)"?').firstMatch(disposition ?? '')?.group(1);

class ApiUser {
  ApiUser.fromJson(Json data)
    : id = data['id'] as String,
      name = data['name'] as String,
      email = data['email'] as String,
      role = data['role'] as String,
      tenantId = data['tenantId'] as String,
      tenantName = data['tenantName'] as String,
      team = data['team'] as String,
      employeeId = data['employeeId'] as String?;

  final String id;
  final String name;
  final String email;
  final String role;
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
      allowedCidrs = [
        for (final cidr in data['allowedCidrs'] as List? ?? const [])
          cidr as String,
      ];

  final String id;
  final String name;
  final DateTime createdAt;
  final List<String> allowedCidrs;
}

class ApiClient {
  ApiClient({
    Dio? dio,
    String baseUrl = const String.fromEnvironment(
      'API_URL',
      defaultValue: '/api/v1',
    ),
  }) : _dio = dio ?? Dio() {
    final origin = kIsWeb ? Uri.base : Uri.parse('http://localhost:8080');
    final base = origin.resolve(baseUrl);
    _dio.options = BaseOptions(
      baseUrl: base.toString().replaceFirst(RegExp(r'/+$'), ''),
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
  }

  final Dio _dio;
  String? token;

  Future<Json> _request(String path, {Json? data, Json? query}) async {
    try {
      final response = data == null
          ? await _dio.get<Json>(path, queryParameters: query)
          : await _dio.post<Json>(path, data: data);
      final body = response.data;
      if (body == null) {
        throw const ApiError('Die API hat eine leere Antwort gesendet.');
      }
      return body;
    } on DioException catch (error) {
      throw error.error is ApiError ? error.error! : ApiError.fromDio(error);
    }
  }

  /// Fetches a file such as a PDF or CSV with the session token.
  Future<Download> download(String path, {Json? query}) async {
    try {
      final response = await _dio.get<List<int>>(
        path,
        queryParameters: query,
        options: Options(
          responseType: ResponseType.bytes,
          headers: {'Accept': '*/*'},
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
      data: {'email': email, 'password': password},
    );
    return data['token'] as String;
  }

  Future<ApiUser> me() async => ApiUser.fromJson(await _request('/me'));
  Future<List<Client>> clients() => _list('/clients', clientFromJson);
  Future<List<Employee>> employees() => _list('/employees', employeeFromJson);
  Future<List<ServiceType>> serviceTypes() =>
      _list('/service-types', serviceTypeFromJson);
  Future<List<Payer>> payers() => _list('/payers', payerFromJson);
  Future<List<Absence>> absences() => _list('/absences', absenceFromJson);
  Future<List<Invoice>> invoices() => _list('/invoices', invoiceFromJson);
  Future<List<Visit>> visits() => _list('/visits', visitFromJson);

  /// Visits planned from [first] to [last], both calendar days inclusive.
  Future<List<Visit>> visitsBetween(DateTime first, DateTime last) => _list(
    '/visits',
    visitFromJson,
    query: {'from': apiDate(first), 'to': apiDate(last)},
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

  Future<List<Assignment>> schedule([DateTime? monday]) async =>
      assignmentsFromSchedule(
        await _request(
          '/schedule',
          query: monday == null ? null : {'weekStart': apiDate(monday)},
        ),
      );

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
      warnings: [for (final w in data['warnings'] as List? ?? []) '$w'],
    );
  }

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

  Future<Invoice> issueInvoice(String id) async =>
      invoiceFromJson(await _request('/invoices/$id/issue', data: {}));

  Future<Invoice> payInvoice(String id) async =>
      invoiceFromJson(await _request('/invoices/$id/pay', data: {}));

  Future<({List<DunningItem> items, List<int> fees})> dunning() async {
    final body = await _request('/dunning');
    final fees = (body['feeCents'] as List<dynamic>?)?.cast<int>();
    return (
      items: jsonRows(body['items']).map(dunningItemFromJson).toList(),
      fees: fees ?? defaultDunningFees,
    );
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

  Future<Visit> startVisit(
    String id, {
    double? lat,
    double? lng,
    double? accuracy,
  }) async => visitFromJson(
    await _request(
      '/visits/$id/checkin',
      data: {
        'timestamp': DateTime.now().toUtc().toIso8601String(),
        'lat': ?lat,
        'lng': ?lng,
        'accuracy': ?accuracy,
      },
    ),
  );

  Future<Visit> completeVisit(
    String id, {
    required String notes,
    String? signatureData,
    double? lat,
    double? lng,
    double? accuracy,
  }) async => visitFromJson(
    await _request(
      '/visits/$id/checkout',
      data: {
        'timestamp': DateTime.now().toUtc().toIso8601String(),
        'lat': ?lat,
        'lng': ?lng,
        'accuracy': ?accuracy,
        'notes': notes,
        'signatureData': ?signatureData,
      },
    ),
  );

  Future<Client> createClient(Client client) async =>
      clientFromJson(await _request('/clients', data: clientToJson(client)));

  Future<({Assignment assignment, List<String> warnings})> createAssignment(
    Assignment assignment,
    DateTime validFrom,
  ) async {
    final data = await _request(
      '/assignments',
      data: assignmentToJson(assignment, validFrom),
    );
    return (
      assignment: assignmentFromJson(data, color: assignment.color),
      warnings: [for (final w in data['warnings'] as List? ?? []) '$w'],
    );
  }

  Future<Json> chat(String message, List<Json> history) => _request(
    '/assistant/chat',
    data: {'message': message, 'history': history},
  );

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

  Future<void> deleteApiKey(String id) async {
    try {
      await _dio.delete<void>('/api-keys/$id');
    } on DioException catch (error) {
      throw error.error is ApiError ? error.error! : ApiError.fromDio(error);
    }
  }
}
