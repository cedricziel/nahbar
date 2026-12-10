import 'package:nahbar/api_client.dart';
import 'package:nahbar/widgets.dart';
import 'package:widgetbook/widgetbook.dart';

import '../../use_case.dart';

WidgetbookComponent loadError() => component('LoadError', [
  useCase(
    'Fehler',
    (context) => LoadError(
      title: 'Verbindung zum Server fehlgeschlagen.',
      onRetry: tapped(context, 'Erneut versucht'),
    ),
  ),
  useCase(
    'mit Meldung der API',
    (context) => LoadError(
      title: 'Klienten konnten nicht geladen werden.',
      error: const ApiError(
        'Für diese Auswertung fehlt die Berechtigung.',
        status: 403,
      ),
      onRetry: tapped(context, 'Erneut versucht'),
    ),
  ),
]);
