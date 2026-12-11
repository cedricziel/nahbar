import 'dart:convert';
import 'dart:ui' as ui;

import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/access.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/screens/shell.dart';
import 'package:nahbar/screens/signature_dialog.dart';
import 'package:nahbar/theme.dart';
import 'package:shared_preferences/shared_preferences.dart';
import 'package:signature/signature.dart';

Future<void> pumpIn(WidgetTester tester, ThemeMode mode, Widget home) async {
  tester.view.physicalSize = const Size(1280, 800);
  tester.view.devicePixelRatio = 1;
  addTearDown(tester.view.reset);
  await tester.pumpWidget(
    MaterialApp(
      theme: buildNahbarTheme(),
      darkTheme: buildNahbarTheme(Brightness.dark),
      themeMode: mode,
      home: home,
    ),
  );
  await tester.pumpAndSettle();
}

void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));
  setUp(() => SharedPreferences.setMockInitialValues({}));

  late AppState original;
  setUp(() {
    original = appState;
    appState = AppState()
      ..openDemo(
        name: 'Nicole Test',
        demoRole: 'Admin',
        access: Access.fromJson({
          'kind': 'personal',
          'permissions': permissionModules.keys.toList(),
          'modules': allModules.toList(),
        }),
      );
  });
  tearDown(() => appState = original);

  // Spec: Seitenleiste bleibt dunkel
  testWidgets('the sidebar stays dark with light entries in the dark theme, '
      'only the content area changes', (tester) async {
    Color sidebarColor() =>
        tester.widget<Container>(find.byKey(const Key('sidebar'))).color!;
    Color contentColor() =>
        tester.widget<Scaffold>(find.byType(Scaffold).first).backgroundColor ??
        Theme.of(tester.element(find.byType(Scaffold).first))
            .scaffoldBackgroundColor;
    Color entryColor() => tester
        .widget<Text>(
          find.descendant(
            of: find.byKey(const Key('sidebar')),
            matching: find.text('Kunden'),
          ),
        )
        .style!
        .color!;

    await pumpIn(
      tester,
      ThemeMode.light,
      const AdminShell(location: '/dashboard', child: SizedBox()),
    );
    final lightSidebar = sidebarColor();
    final lightContent = contentColor();

    await pumpIn(
      tester,
      ThemeMode.dark,
      const AdminShell(location: '/dashboard', child: SizedBox()),
    );

    expect(sidebarColor(), lightSidebar);
    expect(
      ThemeData.estimateBrightnessForColor(sidebarColor()),
      Brightness.dark,
    );
    expect(
      ThemeData.estimateBrightnessForColor(entryColor()),
      Brightness.light,
    );
    expect(contentColor(), isNot(lightContent));
  });

  // Spec: Unterschrift im dunklen Thema
  testWidgets('a signature given in the dark theme is dark ink on a light '
      'pad and is stored as dark strokes', (tester) async {
    String? stored;
    await pumpIn(
      tester,
      ThemeMode.dark,
      Builder(
        builder: (context) => Scaffold(
          body: TextButton(
            onPressed: () async => stored = await showSignatureDialog(
              context,
              title: 'Einsatz bestätigen',
              message: 'Bitte hier unterschreiben.',
            ),
            child: const Text('Öffnen'),
          ),
        ),
      ),
    );
    await tester.tap(find.text('Öffnen'));
    await tester.pumpAndSettle();

    final pad =
        tester
                .widget<Container>(
                  find.ancestor(
                    of: find.byType(Signature),
                    matching: find.byType(Container),
                  ),
                )
                .decoration!
            as BoxDecoration;
    expect(pad.color, SignaturePalette.paper);

    await tester.drag(find.byType(Signature), const Offset(100, 30));
    await tester.pump();
    await tester.tap(
      find.descendant(
        of: find.byType(AlertDialog),
        matching: find.text('Unterschreiben'),
      ),
    );
    await tester.runAsync(
      () => Future<void>.delayed(const Duration(seconds: 1)),
    );
    await tester.pumpAndSettle();

    expect(stored, startsWith('data:image/png;base64,'));
    final inked = (await tester.runAsync(() async {
      final codec = await ui.instantiateImageCodec(
        base64Decode(stored!.split(',').last),
      );
      final image = (await codec.getNextFrame()).image;
      final pixels = (await image.toByteData())!.buffer.asUint8List();
      final strokes = <Color>[];
      for (var i = 0; i < pixels.length; i += 4) {
        if (pixels[i + 3] > 0) {
          strokes.add(
            Color.fromARGB(
              pixels[i + 3],
              pixels[i],
              pixels[i + 1],
              pixels[i + 2],
            ),
          );
        }
      }
      return strokes;
    }))!;

    expect(inked, isNotEmpty, reason: 'the stroke is in the PNG');
    expect(
      inked.every(
        (c) => ThemeData.estimateBrightnessForColor(c) == Brightness.dark,
      ),
      isTrue,
      reason: 'every drawn pixel is dark',
    );
  });
}
