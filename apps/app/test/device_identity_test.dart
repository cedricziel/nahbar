import 'package:dio/dio.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:nahbar/api_client.dart';
import 'package:nahbar/device_identity.dart';
import 'package:shared_preferences/shared_preferences.dart';

void main() {
  setUp(() {
    SharedPreferences.setMockInitialValues({});
    DeviceIdentity.reset();
  });

  test('the device key is created once and kept', () async {
    final first = await DeviceIdentity.id();
    DeviceIdentity.reset();
    expect(await DeviceIdentity.id(), first);
    expect(first.length, 32);
  });

  test('sign-in and invitation send the device key and name', () async {
    final sent = <String, Map>{};
    final dio = Dio();
    final client = ApiClient(dio: dio, baseUrl: 'http://localhost:8080/api/v1');
    dio.interceptors.add(
      InterceptorsWrapper(
        onRequest: (request, handler) {
          sent[request.path] = request.data as Map;
          handler.resolve(
            Response(requestOptions: request, data: {'token': 'token'}),
          );
        },
      ),
    );
    await client.login('petra@matthias.de', 'geheim');
    await client.setPasswordWithLink('link', 'geheim');
    final id = await DeviceIdentity.id();
    for (final path in ['/auth/login', '/auth/set-password']) {
      expect(sent[path]!['deviceId'], id, reason: path);
      expect(sent[path]!['deviceName'], isNotEmpty, reason: path);
    }
  });

  test('a sign-in on a device awaiting approval says so', () {
    final options = RequestOptions(path: '/auth/login');
    final error = ApiError.fromDio(
      DioException(
        requestOptions: options,
        response: Response(
          requestOptions: options,
          statusCode: 403,
          data: {
            'error': 'device awaits approval',
            'reason': 'device_pending',
            'message': 'Gerät wartet auf Freigabe.',
          },
        ),
      ),
    );
    expect(error.message, 'Gerät wartet auf Freigabe.');
  });
}
