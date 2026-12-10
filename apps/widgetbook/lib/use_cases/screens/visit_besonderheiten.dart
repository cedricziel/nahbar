import 'package:nahbar/screens/visit_besonderheiten.dart';
import 'package:widgetbook/widgetbook.dart';

import '../../use_case.dart';

// 'v1' is a visit of the demo data with a carer's note; any other id has none.
WidgetbookComponent visitBesonderheiten() => component('VisitBesonderheiten', [
  useCase(
    'Büro und Betreuungskraft',
    (_) => const VisitBesonderheiten(
      visitId: 'v1',
      officeText: 'Bitte klingeln, Schlüssel beim Nachbarn.',
    ),
  ),
  useCase(
    'nur Büro',
    (_) => const VisitBesonderheiten(
      visitId: 'ohne-eintrag',
      officeText: 'Bitte klingeln, Schlüssel beim Nachbarn.',
    ),
  ),
  useCase(
    'ohne Besonderheit',
    (_) => const VisitBesonderheiten(visitId: 'ohne-eintrag'),
  ),
]);
