import 'package:nahbar/widgets.dart';
import 'package:widgetbook/widgetbook.dart';

import '../../use_case.dart';

const _long =
    'Wünscht Besuche vormittags, nur mit der Stammkraft und mit Rücksicht '
    'auf den Hund im Haus';

WidgetbookComponent ellipsisText() => component('EllipsisText', [
  useCase('passt', (_) => capped(const EllipsisText('Anna Berger'))),
  useCase('gekürzt mit Tooltip', (_) => capped(const EllipsisText(_long))),
  useCase(
    'Kurzform',
    (_) => capped(
      const EllipsisText(
        'WOCHENSTUNDEN',
        shortText: 'STD./WOCHE',
        tooltip: 'Wochenstunden',
      ),
      maxWidth: 90,
    ),
  ),
]);
