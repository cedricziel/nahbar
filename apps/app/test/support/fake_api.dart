import 'package:dio/dio.dart';
import 'package:nahbar/api_client.dart';
import 'package:nahbar/app_state.dart';

/// An [AppState] whose API answers through [respond]; requests are recorded
/// in [calls] as `METHOD path?query`.
class FakeApi {
  FakeApi(this.respond);

  final Map<String, dynamic> Function(RequestOptions request) respond;
  final calls = <String>[];

  AppState state() {
    final dio = Dio();
    dio.interceptors.add(
      InterceptorsWrapper(
        onRequest: (request, handler) {
          calls.add('${request.method} ${request.uri.path}${_query(request)}');
          handler.resolve(
            Response(requestOptions: request, data: respond(request)),
          );
        },
      ),
    );
    return AppState(
      api: ApiClient(dio: dio, baseUrl: 'http://localhost:8080/api/v1'),
    );
  }

  static String _query(RequestOptions request) =>
      request.queryParameters.isEmpty
      ? ''
      : '?${request.queryParameters.entries.map((e) => '${e.key}=${e.value}').join('&')}';
}
