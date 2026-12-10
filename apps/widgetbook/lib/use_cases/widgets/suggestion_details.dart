import 'package:nahbar/models.dart';
import 'package:nahbar/widgets.dart';
import 'package:widgetbook/widgetbook.dart';

import '../../fixtures.dart';
import '../../use_case.dart';

WidgetbookComponent suggestionDetails() => component('SuggestionDetails', [
  useCase(
    'Standard',
    (_) => SuggestionDetails(
      suggestion: SubstituteSuggestion(
        employeeId: 'e2',
        employeeName: thomasKlein.name,
        reasons: const ['kennt den Klienten', 'wohnt in der Nähe'],
      ),
    ),
  ),
  useCase(
    'mit Warnungen',
    (_) => SuggestionDetails(
      suggestion: SubstituteSuggestion(
        employeeId: 'e2',
        employeeName: thomasKlein.name,
        reasons: const ['kennt den Klienten'],
        warnings: const ['9 Stunden an diesem Tag', 'Fahrzeit knapp'],
      ),
    ),
  ),
  useCase(
    'nur Name',
    (_) => SuggestionDetails(
      suggestion: SubstituteSuggestion(
        employeeId: 'e2',
        employeeName: thomasKlein.name,
      ),
    ),
  ),
]);
