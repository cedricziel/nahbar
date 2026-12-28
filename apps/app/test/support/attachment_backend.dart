import 'package:dio/dio.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:nahbar/api_client.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/device_files.dart';

import 'me.dart';

/// A backend for photo and voice uploads: it can drop off the network, refuse
/// with a conflict, and keeps what it received per Idempotency-Key.
class AttachmentBackend {
  bool up = true;
  String? conflictReason;
  final uploads = <RequestOptions>[];
  final checkouts = <RequestOptions>[];
  final notesPuts = <RequestOptions>[];

  /// The shopping trip requests that arrived and the trips stored per
  /// Idempotency-Key; [loseAnswers] stores a trip but drops the answer.
  final tripPosts = <RequestOptions>[];
  final trips = <String, Map<String, dynamic>>{};
  bool loseAnswers = false;
  String notes = '';
  String status = 'in_progress';
  String signatureData = '';
  final stored = <String, Map<String, dynamic>>{};

  Map<String, dynamic> visit() => {
    'id': 'v1',
    'clientName': 'Anna Müller',
    'clientStreet': 'Weg 1',
    'serviceName': 'Einzelbetreuung',
    'employeeName': 'Sabine Vogt',
    'plannedStart': '2026-12-07T09:00:00Z',
    'plannedEnd': '2026-12-07T10:00:00Z',
    'status': status,
    'signatureData': signatureData,
    'notes': notes,
  };

  void handle(RequestOptions request, RequestInterceptorHandler handler) {
    if (!up) {
      return handler.reject(
        DioException(
          requestOptions: request,
          type: DioExceptionType.connectionError,
        ),
      );
    }
    final isUpload =
        request.method == 'POST' && request.path.endsWith('/attachments');
    Map<String, dynamic> body;
    if (request.path == '/auth/login') {
      body = {'token': 'token'};
    } else if (request.path == '/me') {
      body = {
        'id': 'user-1',
        'name': 'Sabine Vogt',
        'email': 'vogt@example.test',
        ...meAccess('field'),
        'tenantId': 't',
        'tenantName': 'Testbetrieb',
        'team': 'Team A',
        'employeeId': 'e1',
      };
    } else if (request.path == '/visits') {
      body = {
        'items': [visit()],
      };
    } else if (request.path == '/trips') {
      body = {'items': trips.values.toList()};
    } else if (request.path.endsWith('/shopping-trips')) {
      tripPosts.add(request);
      if (conflictReason case final reason?) {
        return handler.reject(
          DioException(
            requestOptions: request,
            response: Response(
              requestOptions: request,
              statusCode: 409,
              data: {'error': 'visit is already reviewed', 'reason': reason},
            ),
            type: DioExceptionType.badResponse,
          ),
        );
      }
      final sent = request.data as Map<String, dynamic>;
      body = trips.putIfAbsent(
        request.headers['Idempotency-Key'] as String,
        () => {
          'id': 'trip-${trips.length + 1}',
          'employeeName': 'Sabine Vogt',
          'tripDate': '2026-12-07',
          'fromLabel': 'Einkaufsfahrt',
          'toLabel': 'Anna Müller',
          ...sent,
          'distanceSource': 'manual',
          'amountCents': 192,
          'status': 'complete',
          'kind': 'shopping',
          'visitId': 'v1',
        },
      );
      if (loseAnswers) {
        return handler.reject(
          DioException(
            requestOptions: request,
            type: DioExceptionType.receiveTimeout,
          ),
        );
      }
    } else if (isUpload) {
      uploads.add(request);
      if (conflictReason case final reason?) {
        return handler.reject(
          DioException(
            requestOptions: request,
            response: Response(
              requestOptions: request,
              statusCode: 409,
              data: {'error': 'visit is already invoiced', 'reason': reason},
            ),
            type: DioExceptionType.badResponse,
          ),
        );
      }
      final file = (request.data as FormData).files.single.value;
      body = stored.putIfAbsent(
        request.headers['Idempotency-Key'] as String,
        () => {
          'id': 'a${stored.length + 1}',
          'visitId': 'v1',
          'kind': file.filename!.endsWith('.m4a') ? 'voice' : 'photo',
          'contentType': file.contentType.toString(),
          'filename': file.filename,
          'sizeBytes': file.length,
          'createdAt': '2026-12-07T09:30:00Z',
        },
      );
    } else if (request.path == '/visits/v1/attachments') {
      body = {'items': stored.values.toList(), 'total': stored.length};
    } else if (request.method == 'PUT' && request.path == '/visits/v1/notes') {
      notesPuts.add(request);
      if (conflictReason case final reason?) {
        return handler.reject(
          DioException(
            requestOptions: request,
            response: Response(
              requestOptions: request,
              statusCode: 409,
              data: {'error': 'visit is already reviewed', 'reason': reason},
            ),
            type: DioExceptionType.badResponse,
          ),
        );
      }
      notes = (request.data as Map<String, dynamic>)['notes'] as String;
      body = visit();
    } else if (request.path == '/visits/v1/checkout') {
      checkouts.add(request);
      status = 'completed';
      notes =
          (request.data as Map<String, dynamic>)['notes'] as String? ?? notes;
      body = visit();
    } else if (request.path == '/visits/v1') {
      body = visit();
    } else {
      body = {'items': []};
    }
    handler.resolve(Response(requestOptions: request, data: body));
  }
}

Future<AppState> signedIn(
  AttachmentBackend backend, {
  DeviceFiles? files,
}) async {
  final dio = Dio()
    ..interceptors.add(InterceptorsWrapper(onRequest: backend.handle));
  final state = AppState(
    api: ApiClient(dio: dio, baseUrl: 'http://localhost:8080/api/v1'),
    files: files,
  );
  addTearDown(state.dispose);
  expect(await state.connect('vogt@example.test', 'secret'), isTrue);
  return state;
}
