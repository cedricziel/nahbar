import 'package:flutter_test/flutter_test.dart';
import 'package:nahbar_widgetbook/addons.dart';
import 'package:nahbar_widgetbook/catalog.dart';

import 'harness.dart';

void main() {
  setUpAll(initCatalogTests);

  for (final theme in catalogThemes) {
    for (final component in componentsOf(catalog)) {
      for (final useCase in component.useCases) {
        for (final viewport in catalogViewports) {
          testWidgets(
            '${component.name} › ${useCase.name} at ${viewport.width.toInt()} px '
            'in ${theme.name}',
            (tester) async {
              await pumpUseCase(
                tester,
                useCase,
                size: viewport.size,
                brightness: theme.data.brightness,
              );

              expect(tester.takeException(), isNull);
            },
          );
        }
      }
    }
  }
}
