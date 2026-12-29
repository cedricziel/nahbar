import 'package:dio/dio.dart';
import 'package:nahbar/api_client.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/download.dart';

/// Thrown by a [FakeApi] responder to answer with an HTTP error.
class FakeHttpError implements Exception {
  const FakeHttpError(this.status, [this.body = const {}]);

  final int status;
  final Map<String, dynamic> body;
}

/// Thrown by a [FakeApi] responder for a request that reaches no server.
class FakeOffline implements Exception {
  const FakeOffline();
}

/// An [AppState] whose API answers through [respond]; requests are recorded
/// in [calls] as `METHOD path?query`.
class FakeApi {
  FakeApi(this.respond);

  final Map<String, dynamic> Function(RequestOptions request) respond;
  final calls = <String>[];

  AppState state({FileSaver? saver}) {
    final dio = Dio();
    dio.interceptors.add(
      InterceptorsWrapper(
        onRequest: (request, handler) {
          calls.add('${request.method} ${request.uri.path}${_query(request)}');
          try {
            handler.resolve(
              Response(requestOptions: request, data: respond(request)),
            );
          } on FakeOffline {
            handler.reject(
              DioException(
                requestOptions: request,
                type: DioExceptionType.connectionError,
              ),
            );
          } on FakeHttpError catch (error) {
            handler.reject(
              DioException(
                requestOptions: request,
                response: Response(
                  requestOptions: request,
                  statusCode: error.status,
                  data: error.body,
                ),
                type: DioExceptionType.badResponse,
              ),
            );
          }
        },
      ),
    );
    return AppState(
      saver: saver,
      api: ApiClient(dio: dio, baseUrl: 'http://localhost:8080/api/v1'),
    );
  }

  static String _query(RequestOptions request) =>
      request.queryParameters.isEmpty
      ? ''
      : '?${request.queryParameters.entries.map((e) => '${e.key}=${e.value}').join('&')}';
}
