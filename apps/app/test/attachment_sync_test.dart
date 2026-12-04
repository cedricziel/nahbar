import 'dart:typed_data';

import 'package:dio/dio.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/api_client.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/models.dart';
import 'package:nahbar/offline_queue.dart';
import 'package:shared_preferences/shared_preferences.dart';

/// A backend for photo and voice uploads: it can drop off the network, refuse
/// with a conflict, and keeps what it received per Idempotency-Key.
class AttachmentBackend {
  bool up = true;
  String? conflictReason;
  final uploads = <RequestOptions>[];
  final stored = <String, Map<String, dynamic>>{};

  Map<String, dynamic> visit() => {
    'id': 'v1',
    'clientName': 'Anna Müller',
    'clientStreet': 'Weg 1',
    'serviceName': 'Einzelbetreuung',
    'employeeName': 'Sabine Vogt',
    'plannedStart': '2026-12-07T09:00:00Z',
    'plannedEnd': '2026-12-07T10:00:00Z',
    'status': 'in_progress',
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
        'role': 'field',
        'tenantId': 't',
        'tenantName': 'Testbetrieb',
        'team': 'Team A',
        'employeeId': 'e1',
      };
    } else if (request.path == '/visits') {
      body = {
        'items': [visit()],
      };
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
    } else if (request.path == '/visits/v1') {
      body = visit();
    } else {
      body = {'items': []};
    }
    handler.resolve(Response(requestOptions: request, data: body));
  }
}

Future<AppState> signedIn(AttachmentBackend backend) async {
  final dio = Dio()
    ..interceptors.add(InterceptorsWrapper(onRequest: backend.handle));
  final state = AppState(
    api: ApiClient(dio: dio, baseUrl: 'http://localhost:8080/api/v1'),
  );
  addTearDown(state.dispose);
  expect(await state.connect('vogt@example.test', 'secret'), isTrue);
  return state;
}

final photo = Uint8List.fromList(List.filled(300, 7));

void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));
  setUp(() => SharedPreferences.setMockInitialValues({}));

  test('a photo taken online is uploaded at once and listed', () async {
    final backend = AttachmentBackend();
    final state = await signedIn(backend);

    await state.attachFile(
      'v1',
      kind: AttachmentKind.photo,
      filename: 'foto.jpg',
      bytes: photo,
    );

    expect(backend.uploads, hasLength(1));
    expect(backend.uploads.single.headers['Idempotency-Key'], isNotEmpty);
    final file = (backend.uploads.single.data as FormData).files.single;
    expect(file.key, 'file');
    expect(file.value.filename, 'foto.jpg');
    expect(file.value.length, 300);
    expect(state.pendingSync, 0);
    final listed = state.attachmentsOf('v1').single;
    expect((listed.kind, listed.filename), (AttachmentKind.photo, 'foto.jpg'));
  });

  test('a voice memo recorded offline survives a restart and is sent once '
      'with its original key', () async {
    final backend = AttachmentBackend();
    final first = await signedIn(backend);
    backend.up = false;
    await first.attachFile(
      'v1',
      kind: AttachmentKind.voice,
      filename: 'memo.m4a',
      bytes: photo,
    );
    final key = first.queue.single.key;
    expect(first.pendingSync, 1);
    expect(first.pendingAttachmentsOf('v1'), 1);

    backend.up = true;
    final restarted = await signedIn(backend);
    expect(restarted.pendingSync, 0);
    expect(backend.uploads, hasLength(1));
    expect(backend.uploads.single.headers['Idempotency-Key'], key);
    expect(
      (backend.uploads.single.data as FormData).files.single.value.length,
      300,
    );

    final prefs = await SharedPreferences.getInstance();
    expect(
      prefs.getKeys().where((k) => k.contains('.file.')),
      isEmpty,
      reason: 'a sent file is removed from the device',
    );
  });

  test('a refused upload becomes a conflict and frees its file', () async {
    final backend = AttachmentBackend()..conflictReason = 'invoiced';
    final state = await signedIn(backend);

    await expectLater(
      state.attachFile(
        'v1',
        kind: AttachmentKind.photo,
        filename: 'foto.jpg',
        bytes: photo,
      ),
      throwsA(isA<ApiError>().having((e) => e.reason, 'reason', 'invoiced')),
    );

    expect(state.pendingSync, 0);
    final prefs = await SharedPreferences.getInstance();
    expect(prefs.getKeys().where((k) => k.contains('.file.')), isEmpty);
  });

  test('queued attachments are labelled for the conflict list', () {
    final mutation = QueuedMutation(
      key: 'k',
      action: VisitAction.attachment,
      visitId: 'v1',
      clientName: 'Anna Müller',
      visitStart: DateTime(2026, 12, 7, 9),
      payload: {'kind': 'voice', 'filename': 'memo.m4a'},
      queuedAt: DateTime(2026, 12, 7, 9),
    );
    expect(mutation.path, '/visits/v1/attachments');
    expect(mutation.actionLabel, 'Sprachmemo senden');
  });

  test('loadAttachments shows what the server holds', () async {
    final backend = AttachmentBackend();
    final state = await signedIn(backend);
    backend.stored['x'] = {
      'id': 'a9',
      'visitId': 'v1',
      'kind': 'photo',
      'contentType': 'image/jpeg',
      'filename': 'alt.jpg',
      'sizeBytes': 10,
      'createdAt': '2026-12-07T09:30:00Z',
    };

    await state.loadAttachments('v1');

    expect(state.attachmentsOf('v1').map((a) => a.filename), ['alt.jpg']);
  });
}
