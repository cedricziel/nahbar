import 'package:nahbar/api_client.dart';
import 'package:nahbar/widgets.dart';
import 'package:widgetbook/widgetbook.dart';

import '../../use_case.dart';

WidgetbookComponent loadError() => component('LoadError', [
  useCase(
    'Fehler',
    (context) => LoadError(
      title: 'Klienten konnten nicht geladen werden.',
      onRetry: tapped(context, 'Erneut versucht'),
    ),
  ),
  useCase(
    'mit Meldung der API',
    (context) => LoadError(
      title: 'Klienten konnten nicht geladen werden.',
      error: const ApiError(
        'Der Dienst ist gerade nicht erreichbar.',
        status: 503,
      ),
      onRetry: tapped(context, 'Erneut versucht'),
    ),
  ),
]);
