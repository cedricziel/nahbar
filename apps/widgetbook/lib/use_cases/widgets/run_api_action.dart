import 'package:nahbar/api_client.dart';
import 'package:nahbar/widgets.dart';
import 'package:widgetbook/widgetbook.dart';

import '../../use_case.dart';

WidgetbookComponent runApiActionComponent() => component('runApiAction', [
  useCase(
    'gelingt',
    (_) => trigger('Monat freigeben', (context) async {
      final done = await runApiAction(context, () async {
        await Future<void>.delayed(const Duration(seconds: 1));
      });
      if (context.mounted && done) {
        showNotice(context, 'Monat freigegeben', kind: NoticeKind.success);
      }
    }),
  ),
  useCase(
    'scheitert',
    (_) => trigger('Monat freigeben', (context) async {
      await runApiAction(context, () async {
        await Future<void>.delayed(const Duration(seconds: 1));
        throw const ApiError('Der Monat hat noch offene Einsätze.');
      });
    }),
  ),
]);
