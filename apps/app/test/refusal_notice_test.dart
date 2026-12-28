import 'package:dio/dio.dart';
import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:nahbar/api_client.dart';
import 'package:nahbar/widgets.dart';

void main() {
  // Story: deutsche-oberflaeche: Urlaub über dem Resturlaub
  testWidgets('the 409 for too little vacation is shown as the API words it', (
    tester,
  ) async {
    const message =
        'Nicht genug Resturlaub: 3 Tage beantragt, 1 Tag verfügbar.';
    final request = RequestOptions(path: '/absences');
    var saved = true;
    await tester.pumpWidget(
      MaterialApp(
        home: Scaffold(
          body: Builder(
            builder: (context) => TextButton(
              onPressed: () async {
                saved = await runApiAction(
                  context,
                  () async => throw ApiError.fromDio(
                    DioException(
                      requestOptions: request,
                      response: Response(
                        requestOptions: request,
                        statusCode: 409,
                        data: {
                          'error': 'insufficient vacation balance: 3.0 requested, 1.0 available',
                          'message': message,
                          'reason': 'insufficient_balance',
                          'requestedDays': 3,
                          'availableDays': 1,
                        },
                      ),
                    ),
                  ),
                );
              },
              child: const Text('Speichern'),
            ),
          ),
        ),
      ),
    );

    await tester.tap(find.text('Speichern'));
    await tester.pump();

    expect(saved, isFalse);
    expect(find.text(message), findsOneWidget);
    expect(find.textContaining('insufficient'), findsNothing);
  });
}
