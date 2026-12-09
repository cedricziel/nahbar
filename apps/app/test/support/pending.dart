import 'package:flutter_test/flutter_test.dart';

/// Registers a skipped widget story whose scenario is specified but not built
/// yet. `make score` counts the scenario as open until the call is replaced.
void pending(String description, String why) =>
    testWidgets('$description (pending: $why)', (_) async {}, skip: true);
