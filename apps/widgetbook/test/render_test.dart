import 'package:flutter_test/flutter_test.dart';
import 'package:nahbar_widgetbook/addons.dart';
import 'package:nahbar_widgetbook/catalog.dart';

import 'harness.dart';

void main() {
  setUpAll(initCatalogTests);

  for (final component in componentsOf(catalog)) {
    for (final useCase in component.useCases) {
      for (final viewport in catalogViewports) {
        testWidgets(
          '${component.name} › ${useCase.name} at ${viewport.width.toInt()} px',
          (tester) async {
            await pumpUseCase(tester, useCase, size: viewport.size);

            expect(tester.takeException(), isNull);
          },
        );
      }
    }
  }
}
