import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:nahbar/buttons.dart';
import 'package:nahbar/theme.dart';

const _widths = [320.0, 1280.0];

NahbarPalette _palette(Brightness brightness) =>
    brightness == Brightness.dark ? NahbarPalette.dark : NahbarPalette.light;

Future<void> _pump(
  WidgetTester tester,
  Widget child,
  double width, {
  bool settle = true,
  Brightness brightness = Brightness.light,
}) async {
  tester.view.physicalSize = Size(width, 800);
  tester.view.devicePixelRatio = 1;
  addTearDown(tester.view.reset);
  await tester.pumpWidget(
    MaterialApp(
      theme: buildNahbarTheme(brightness),
      home: Scaffold(body: Center(child: child)),
    ),
  );
  // A spinner animates for ever, so a busy button pumps one frame.
  settle ? await tester.pumpAndSettle() : await tester.pump();
}

/// The painted button, without the invisible padding that makes up the
/// 48 px touch target on mobile platforms.
Size _painted(WidgetTester tester, Finder button) => tester.getSize(
  find.descendant(of: button, matching: find.byType(Material)).first,
);

Color? _labelColour(WidgetTester tester) => tester
    .widget<DefaultTextStyle>(
      find
          .descendant(
            of: find.bySubtype<ButtonStyleButton>(),
            matching: find.byType(DefaultTextStyle),
          )
          .first,
    )
    .style
    .color;

Material _material(WidgetTester tester, Finder button) => tester.widget(
  find.descendant(of: button, matching: find.byType(Material)).first,
);

AppButton _button(
  _Kind kind, {
  ButtonSize size = ButtonSize.medium,
  ButtonTone tone = ButtonTone.normal,
  VoidCallback? onPressed,
  IconData? icon,
  bool busy = false,
  bool expand = false,
}) => switch (kind) {
  _Kind.primary => AppButton.primary(
    label: 'Speichern',
    onPressed: onPressed,
    size: size,
    tone: tone,
    icon: icon,
    busy: busy,
    expand: expand,
  ),
  _Kind.secondary => AppButton.secondary(
    label: 'Speichern',
    onPressed: onPressed,
    size: size,
    tone: tone,
    icon: icon,
    busy: busy,
    expand: expand,
  ),
  _Kind.tertiary => AppButton.tertiary(
    label: 'Speichern',
    onPressed: onPressed,
    size: size,
    tone: tone,
    icon: icon,
    busy: busy,
    expand: expand,
  ),
};

enum _Kind { primary, secondary, tertiary }

void main() {
  for (final width in _widths) {
    group('at ${width.toInt()} px', () {
      testWidgets('each kind renders its Material button', (tester) async {
        for (final (kind, type) in [
          (_Kind.primary, FilledButton),
          (_Kind.secondary, OutlinedButton),
          (_Kind.tertiary, TextButton),
        ]) {
          await _pump(tester, _button(kind, onPressed: () {}), width);
          expect(find.byType(type), findsOneWidget, reason: '$kind');
          expect(find.widgetWithText(type, 'Speichern'), findsOneWidget);
        }
      });

      testWidgets('each size sets the height of every kind', (tester) async {
        for (final kind in _Kind.values) {
          for (final (size, height) in [
            (ButtonSize.small, 32.0),
            (ButtonSize.medium, 40.0),
            (ButtonSize.large, 48.0),
          ]) {
            await _pump(
              tester,
              _button(kind, size: size, onPressed: () {}),
              width,
            );
            expect(
              _painted(tester, find.bySubtype<ButtonStyleButton>()).height,
              height,
              reason: '$kind $size',
            );
          }
        }
      });

      testWidgets('a button is a touch target of 48 px on a phone', (
        tester,
      ) async {
        await _pump(
          tester,
          _button(_Kind.secondary, size: ButtonSize.small, onPressed: () {}),
          width,
        );
        expect(
          tester.getSize(find.byType(OutlinedButton)).height,
          greaterThanOrEqualTo(48),
        );
      });

      testWidgets('expand fills the width', (tester) async {
        await _pump(
          tester,
          SizedBox(
            width: 300,
            child: _button(
              _Kind.primary,
              size: ButtonSize.large,
              onPressed: () {},
              expand: true,
            ),
          ),
          width,
        );
        expect(tester.getSize(find.byType(FilledButton)).width, 300);
      });

      testWidgets('tones colour the primary button in both themes', (
        tester,
      ) async {
        for (final brightness in Brightness.values) {
          final colors = _palette(brightness);
          for (final (tone, background, foreground) in [
            (ButtonTone.normal, colors.teal, colors.onAccent),
            (ButtonTone.destructive, colors.rose, colors.onAccent),
            (ButtonTone.warning, colors.amber, colors.onAccent),
            (ButtonTone.onDark, colors.onSidebarStrong, colors.sidebar),
            (ButtonTone.onAccent, colors.onAccent, colors.teal),
          ]) {
            await _pump(
              tester,
              _button(_Kind.primary, tone: tone, onPressed: () {}),
              width,
              brightness: brightness,
            );
            expect(
              _material(tester, find.byType(FilledButton)).color,
              background,
              reason: '$brightness $tone',
            );
            expect(
              _labelColour(tester),
              foreground,
              reason: '$brightness $tone',
            );
          }
        }
      });

      testWidgets('tones colour the label of secondary and tertiary', (
        tester,
      ) async {
        for (final brightness in Brightness.values) {
          final colors = _palette(brightness);
          for (final kind in [_Kind.secondary, _Kind.tertiary]) {
            for (final (tone, colour) in [
              (ButtonTone.destructive, colors.rose),
              (ButtonTone.onDark, colors.onSidebarStrong),
              (ButtonTone.onAccent, colors.onAccent),
            ]) {
              await _pump(
                tester,
                _button(kind, tone: tone, onPressed: () {}),
                width,
                brightness: brightness,
              );
              expect(
                _labelColour(tester),
                colour,
                reason: '$brightness $kind $tone',
              );
            }
          }
        }
      });

      testWidgets('an outlined button on a dark surface has a pale line', (
        tester,
      ) async {
        await _pump(
          tester,
          _button(_Kind.secondary, tone: ButtonTone.onDark, onPressed: () {}),
          width,
        );
        final shape =
            _material(tester, find.byType(OutlinedButton)).shape
                as RoundedRectangleBorder;
        expect(shape.side.color, NahbarPalette.light.onSidebarFaint);
      });

      testWidgets('without a callback the button is disabled', (tester) async {
        for (final kind in _Kind.values) {
          await _pump(tester, _button(kind), width);
          expect(
            tester
                .widget<ButtonStyleButton>(find.bySubtype<ButtonStyleButton>())
                .onPressed,
            isNull,
            reason: '$kind',
          );
        }
      });

      testWidgets('an icon shows next to the label', (tester) async {
        await _pump(
          tester,
          _button(_Kind.primary, icon: Icons.add, onPressed: () {}),
          width,
        );
        expect(find.byIcon(Icons.add), findsOneWidget);
        expect(find.byType(FilledButton), findsOneWidget);
        expect(
          tester.widget<Icon>(find.byIcon(Icons.add)).size,
          AppButtonSize.medium.iconSize,
        );
      });

      testWidgets('busy shows a spinner and blocks taps', (tester) async {
        var taps = 0;
        await _pump(
          tester,
          _button(
            _Kind.primary,
            icon: Icons.add,
            busy: true,
            onPressed: () => taps++,
          ),
          width,
          settle: false,
        );
        expect(find.byType(CircularProgressIndicator), findsOneWidget);
        expect(find.byIcon(Icons.add), findsNothing);
        expect(find.text('Speichern'), findsOneWidget);
        expect(
          tester.widget<FilledButton>(find.byType(FilledButton)).onPressed,
          isNull,
        );
        await tester.tap(find.byType(FilledButton), warnIfMissed: false);
        expect(taps, 0);
      });

      testWidgets('a tap reaches the callback and the key', (tester) async {
        var taps = 0;
        await _pump(
          tester,
          AppButton.primary(
            key: const Key('save'),
            label: 'Speichern',
            onPressed: () => taps++,
          ),
          width,
        );
        expect(
          tester.widget<FilledButton>(find.byKey(const Key('save'))),
          isA<FilledButton>(),
        );
        await tester.tap(find.byKey(const Key('save')));
        expect(taps, 1);
      });

      testWidgets('a long label shortens instead of overflowing', (
        tester,
      ) async {
        await _pump(
          tester,
          SizedBox(
            width: 120,
            child: AppButton.secondary(
              label: 'Ein sehr langer Name einer Aktion',
              icon: Icons.add,
              onPressed: () {},
            ),
          ),
          width,
        );
        expect(tester.takeException(), isNull);
      });

      testWidgets('an icon button has the size, tooltip and tone', (
        tester,
      ) async {
        for (final (size, box) in [
          (ButtonSize.small, 32.0),
          (ButtonSize.medium, 40.0),
          (ButtonSize.large, 48.0),
        ]) {
          await _pump(
            tester,
            AppIconButton(
              icon: Icons.chevron_left,
              tooltip: 'Zurück',
              onPressed: () {},
              size: size,
            ),
            width,
          );
          expect(_painted(tester, find.byType(IconButton)), Size.square(box));
          expect(find.byTooltip('Zurück'), findsOneWidget);
        }
        await _pump(
          tester,
          AppIconButton(
            icon: Icons.delete,
            tooltip: 'Löschen',
            onPressed: () {},
            tone: ButtonTone.destructive,
          ),
          width,
        );
        expect(
          tester.widget<Icon>(find.byIcon(Icons.delete)).size,
          AppButtonSize.medium.glyphSize,
        );
        final colour = IconTheme.of(tester.element(find.byIcon(Icons.delete)))
            .color;
        expect(colour, NahbarPalette.light.rose);
      });

      testWidgets('a filled icon button fills with the tone', (tester) async {
        await _pump(
          tester,
          AppIconButton.filled(
            key: const Key('send'),
            icon: Icons.arrow_upward,
            tooltip: 'Senden',
            onPressed: () {},
          ),
          width,
        );
        expect(
          tester.widget<IconButton>(find.byKey(const Key('send'))),
          isA<IconButton>(),
        );
        expect(
          _material(tester, find.byKey(const Key('send'))).color,
          NahbarPalette.light.teal,
        );
        await _pump(
          tester,
          const AppIconButton.filled(
            icon: Icons.arrow_upward,
            tooltip: 'Senden',
            onPressed: null,
          ),
          width,
        );
        expect(
          tester.widget<IconButton>(find.byType(IconButton)).onPressed,
          isNull,
        );
      });
    });
  }

  testWidgets('the theme gives a raw button the medium measurements', (
    tester,
  ) async {
    await _pump(
      tester,
      FilledButton(onPressed: () {}, child: const Text('Speichern')),
      1280,
    );
    final raw = _painted(tester, find.byType(FilledButton));
    await _pump(
      tester,
      AppButton.primary(label: 'Speichern', onPressed: () {}),
      1280,
    );
    expect(raw.height, 40);
    expect(_painted(tester, find.byType(FilledButton)), raw);
  });
}
