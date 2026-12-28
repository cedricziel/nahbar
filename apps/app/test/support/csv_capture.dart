import 'dart:convert';

import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:nahbar/access.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/download.dart';
import 'package:nahbar/theme.dart';

/// Replaces the global [appState] with a demo session for system [role] whose
/// saver keeps the files in [saved]. Restore [original] in a tearDown.
({AppState original, List<Download> saved}) demoSavingFiles({
  String role = 'buero',
}) {
  final original = appState;
  final saved = <Download>[];
  appState = AppState(saver: (file) async => saved.add(file))
    ..openDemo(
      name: 'Test Person',
      demoRole: role,
      access: Access.systemRole(role),
    );
  return (original: original, saved: saved);
}

/// The rows of a CSV [file], without the byte order mark or blank lines.
List<String> csvLines(Download file) => utf8
    .decode(file.bytes.skip(3).toList())
    .split('\r\n')
    .where((line) => line.isNotEmpty)
    .toList();

/// Pumps [page] on a desktop-sized screen. The test font is wider than the
/// app's, so the text is scaled down to keep stat tiles from overflowing.
Future<void> pumpDesktopPage(WidgetTester tester, Widget page) async {
  tester.view.physicalSize = const Size(1400, 1000);
  tester.view.devicePixelRatio = 1;
  addTearDown(tester.view.reset);
  tester.platformDispatcher.textScaleFactorTestValue = 0.6;
  addTearDown(tester.platformDispatcher.clearAllTestValues);
  await tester.pumpWidget(
    MaterialApp(
      theme: buildNahbarTheme(),
      home: Scaffold(body: page),
    ),
  );
  await tester.pumpAndSettle();
}
