import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:nahbar/theme.dart';

void main() {
  group('buildNahbarTheme', () {
    test('carries the light palette in the light theme', () {
      final theme = buildNahbarTheme(Brightness.light);
      expect(theme.brightness, Brightness.light);
      expect(theme.extension<NahbarPalette>(), NahbarPalette.light);
    });

    test('carries the dark palette in the dark theme', () {
      final theme = buildNahbarTheme(Brightness.dark);
      expect(theme.brightness, Brightness.dark);
      expect(theme.extension<NahbarPalette>(), NahbarPalette.dark);
    });

    test('defaults to the light theme', () {
      expect(buildNahbarTheme().brightness, Brightness.light);
    });

    test('dark palette has the starting values of the design', () {
      const dark = NahbarPalette.dark;
      expect(dark.sand, const Color(0xFF111816));
      expect(dark.surface, const Color(0xFF1A2321));
      expect(dark.ink, const Color(0xFFE6ECE9));
      expect(dark.muted, const Color(0xFF9AA8A1));
      expect(dark.teal, const Color(0xFF5EC4B6));
      expect(dark.amber, const Color(0xFFF5A35B));
      expect(dark.rose, const Color(0xFFFB7190));
      expect(dark.blue, const Color(0xFF82A8F8));
      expect(dark.green, const Color(0xFF5CCB86));
      expect(dark.violet, const Color(0xFFB79CF7));
      expect(dark.tealSoft, const Color(0xFF153A35));
      expect(dark.amberSoft, const Color(0xFF3F2A12));
      expect(dark.roseSoft, const Color(0xFF45182A));
      expect(dark.blueSoft, const Color(0xFF1B2A4F));
      expect(dark.greenSoft, const Color(0xFF163A24));
      expect(dark.onAccent, const Color(0xFF0B1F1C));
      expect(dark.chatBubble, const Color(0xFF1F2A27));
      expect(dark.tableStripe, const Color(0xFF1D2725));
      expect(dark.tableSummary, const Color(0xFF232E2B));
    });

    test(
      'light palette keeps the colours of the app, sharpened where weak',
      () {
        const light = NahbarPalette.light;
        expect(light.sand, const Color(0xFFF7F5F0));
        expect(light.surface, Colors.white);
        expect(light.onAccent, Colors.white);
        expect(light.amber, const Color(0xFFA14A06));
        expect(light.green, const Color(0xFF137238));
        expect(light.muted, const Color(0xFF5F6C66));
        expect(light.chatBubble, const Color(0xFFF4F2EC));
      },
    );

    test(
      'sidebar, field frame and brand roles are the same in both themes',
      () {
        const light = NahbarPalette.light;
        const dark = NahbarPalette.dark;
        expect(dark.sidebar, light.sidebar);
        expect(dark.onSidebar, light.onSidebar);
        expect(dark.onSidebarMuted, light.onSidebarMuted);
        expect(dark.onSidebarFaint, light.onSidebarFaint);
        expect(dark.sidebarAccent, const Color(0xFF9FE3D6));
        expect(dark.fieldFrame, const Color(0xFF0B3B36));
        expect(dark.fieldFrameEdge, const Color(0xFF082B27));
        expect(dark.brandGradient, light.brandGradient);
      },
    );

    test('both palettes define the same number of chart series', () {
      expect(
        NahbarPalette.dark.chartSeries.length,
        NahbarPalette.light.chartSeries.length,
      );
      expect(NahbarPalette.light.chartSeries.length, 4);
    });

    test('inputs and buttons take their colours from the palette', () {
      for (final brightness in Brightness.values) {
        final palette = brightness == Brightness.light
            ? NahbarPalette.light
            : NahbarPalette.dark;
        final theme = buildNahbarTheme(brightness);
        expect(theme.inputDecorationTheme.fillColor, palette.surface);
        expect(theme.scaffoldBackgroundColor, palette.sand);
        expect(theme.dividerColor, palette.border);
        final filled = theme.filledButtonTheme.style!;
        expect(filled.foregroundColor!.resolve({}), palette.onAccent);
        expect(filled.backgroundColor!.resolve({}), palette.teal);
        expect(theme.colorScheme.surface, palette.surface);
        expect(theme.colorScheme.error, palette.rose);
        expect(theme.snackBarTheme.backgroundColor, palette.sidebar);
      }
    });
  });

  group('context.colors', () {
    for (final brightness in Brightness.values) {
      testWidgets('reads the palette of the $brightness theme', (tester) async {
        late NahbarPalette seen;
        await tester.pumpWidget(
          MaterialApp(
            theme: buildNahbarTheme(brightness),
            home: Builder(
              builder: (context) {
                seen = context.colors;
                return const SizedBox();
              },
            ),
          ),
        );
        expect(
          seen,
          brightness == Brightness.light
              ? NahbarPalette.light
              : NahbarPalette.dark,
        );
      });
    }

    for (final brightness in Brightness.values) {
      testWidgets(
        'falls back to the ${brightness.name} palette on a plain theme',
        (tester) async {
          late NahbarPalette seen;
          await tester.pumpWidget(
            MaterialApp(
              theme: ThemeData(brightness: brightness),
              home: Builder(
                builder: (context) {
                  seen = context.colors;
                  return const SizedBox();
                },
              ),
            ),
          );
          expect(
            seen,
            brightness == Brightness.light
                ? NahbarPalette.light
                : NahbarPalette.dark,
          );
        },
      );
    }

    testWidgets('lerps between the palettes without losing a role', (
      tester,
    ) async {
      final halfway = NahbarPalette.light.lerp(NahbarPalette.dark, 0.5);
      expect(
        halfway.teal,
        Color.lerp(NahbarPalette.light.teal, NahbarPalette.dark.teal, 0.5),
      );
      expect(halfway.chartSeries.length, 4);
      expect(
        NahbarPalette.light.lerp(NahbarPalette.dark, 0),
        NahbarPalette.light,
      );
    });
  });

  group('SignaturePalette', () {
    test('stays dark ink on light paper whatever the theme', () {
      expect(SignaturePalette.ink, const Color(0xFF17211F));
      expect(SignaturePalette.paper, const Color(0xFFFBFAF7));
    });
  });
}
