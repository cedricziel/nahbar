import 'package:dio/dio.dart';
import 'package:flutter_otel/flutter_otel.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:nahbar/api_client.dart';
import 'package:nahbar/telemetry.dart';

class _DropSpans implements SpanExporter {
  @override
  Future<ExportResult> export(
    List<SpanData> spans,
    OTelResource resource,
  ) async => const ExportResult.success();

  @override
  Future<void> shutdown() async {}
}

class _DropLogs implements LogRecordExporter {
  @override
  Future<ExportResult> export(
    List<LogRecord> records,
    OTelResource resource,
  ) async => const ExportResult.success();

  @override
  Future<void> shutdown() async {}
}

/// Sends every request to [seen] and answers it with an empty user.
ApiClient _client(List<RequestOptions> seen) {
  final dio = Dio();
  final client = ApiClient(dio: dio, baseUrl: 'http://localhost:8080/api/v1');
  dio.interceptors.add(
    InterceptorsWrapper(
      onRequest: (request, handler) {
        seen.add(request);
        handler.resolve(
          Response(
            requestOptions: request,
            statusCode: 200,
            data: <String, Object?>{},
          ),
        );
      },
    ),
  );
  return client;
}

void main() {
  tearDown(OTelSdk.reset);

  test('the app exports through the API relay', () {
    expect(
      telemetryEndpoint('https://nahbar.example/api/v1').toString(),
      'https://nahbar.example/api/v1/telemetry',
    );
  });

  test('API requests carry no trace context without telemetry', () async {
    final seen = <RequestOptions>[];
    await _client(seen).me().then((_) {}, onError: (_) {});
    expect(seen.single.headers.containsKey('traceparent'), isFalse);
  });

  test('API requests join the app trace once telemetry runs', () async {
    await OTelSdk.initialize(
      OTelSdkConfig(
        resource: OTelResource(serviceName: 'nahbar-app-test'),
        spanExporter: _DropSpans(),
        logExporter: _DropLogs(),
        sessionTrackingEnabled: false,
      ),
    );
    final seen = <RequestOptions>[];
    await _client(seen).me().then((_) {}, onError: (_) {});
    expect(
      seen.single.headers['traceparent'],
      matches(RegExp(r'^00-[0-9a-f]{32}-[0-9a-f]{16}-0[01]$')),
    );
  });

  test('screen changes are recorded once telemetry runs', () async {
    expect(telemetryNavigatorObservers(), isEmpty);
    await OTelSdk.initialize(
      OTelSdkConfig(
        resource: OTelResource(serviceName: 'nahbar-app-test'),
        spanExporter: _DropSpans(),
        logExporter: _DropLogs(),
        sessionTrackingEnabled: false,
      ),
    );
    expect(telemetryNavigatorObservers().single, isA<OTelNavigatorObserver>());
  });
}
