import 'package:dart_otel_instrumentation_dio/dart_otel_instrumentation_dio.dart';
import 'package:dio/dio.dart';
import 'package:flutter/foundation.dart';
import 'package:flutter/widgets.dart';
import 'package:flutter_otel/flutter_otel.dart';

/// Telemetry is on unless the build passes `--dart-define=OTEL=false`.
const telemetryEnabled = bool.fromEnvironment('OTEL', defaultValue: true);

const _scope = 'nahbar';

/// The API relays OTLP exports to the collector, so the app needs neither the
/// collector address nor its credentials. Exporters append `/v1/<signal>`.
Uri telemetryEndpoint(String apiBaseUrl) => Uri.parse('$apiBaseUrl/telemetry');

/// Starts logs, traces and metrics and records uncaught errors. Never throws:
/// the app runs without telemetry rather than not at all.
Future<void> initTelemetry(String apiBaseUrl) async {
  if (!telemetryEnabled) return;
  try {
    final otel = await OTelSdk.initialize(
      OTelSdkConfig(
        resource: OTelResource(
          serviceName: 'nahbar-app',
          deploymentEnvironment: kReleaseMode ? 'production' : 'development',
          attributes: {
            'app.platform': kIsWeb ? 'web' : defaultTargetPlatform.name,
          },
        ),
        otlpEndpoint: telemetryEndpoint(apiBaseUrl),
        redactor: PatternRedactor(),
      ),
    );
    installUncaughtErrorLogging(otel.getLogger(name: _scope));
  } catch (error) {
    debugPrint('telemetry disabled: ${error.runtimeType}');
  }
}

/// Adds a CLIENT span per request and sends its `traceparent`, so the API's
/// server span joins the app's trace. A no-op until [initTelemetry] ran.
void instrumentDio(Dio dio) {
  final otel = OTelSdk.maybeInstance;
  if (otel == null) return;
  dio.interceptors.add(
    DioOTelInterceptor(
      otel.getLogger(name: _scope),
      tracer: otel.getTracer(name: _scope),
    ),
  );
}

/// Records screen changes by route pattern (`/clients/:id`), never by the
/// concrete location. Dialogs and other unnamed routes are left out.
List<NavigatorObserver> telemetryNavigatorObservers() {
  final otel = OTelSdk.maybeInstance;
  if (otel == null) return const [];
  return [
    OTelNavigatorObserver(
      logEvent: appEventLogger(otel.getLogger(name: _scope)),
      unnamedRoutePolicy: UnnamedRoutePolicy.skip,
    ),
  ];
}
