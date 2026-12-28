import 'package:material_ui/material_ui.dart';
import 'package:nahbar/buttons.dart';
import 'package:nahbar/theme.dart';
import 'package:widgetbook/widgetbook.dart';

import '../../use_case.dart';

const _toneLabels = {
  ButtonTone.normal: 'Normal',
  ButtonTone.destructive: 'Löschen',
  ButtonTone.warning: 'Beenden',
  ButtonTone.onDark: 'Öffnen',
  ButtonTone.onAccent: 'Neu laden',
};

typedef _Make = Widget Function({
  required String label,
  required VoidCallback? onPressed,
  IconData? icon,
  ButtonSize size,
  ButtonTone tone,
  bool busy,
  bool expand,
});

const _kinds = <(String, _Make)>[
  ('Primär', AppButton.primary),
  ('Sekundär', AppButton.secondary),
  ('Tertiär', AppButton.tertiary),
];

/// The tap callback of a button, or null for a disabled one.
VoidCallback? _handler(BuildContext context, {required bool enabled}) =>
    enabled ? tapped(context) : null;

/// One button of [make] per tone, each on the surface its tone is made for.
Widget _tones(BuildContext context, _Make make) => wrapped([
  for (final tone in ButtonTone.values)
    _Surface(
      tone: tone,
      child: make(
        label: _toneLabels[tone]!,
        onPressed: tapped(context),
        tone: tone,
      ),
    ),
]);

/// One button of every kind in [size].
Widget _sizes(BuildContext context, ButtonSize size) => wrapped([
  for (final (_, make) in _kinds)
    make(label: 'Speichern', onPressed: tapped(context), size: size),
]);

WidgetbookComponent appButton() => component('AppButton', [
  for (final (name, make) in _kinds)
    useCase(name, (context) => _tones(context, make)),
  useCase('klein', (context) => _sizes(context, ButtonSize.small)),
  useCase('mittel', (context) => _sizes(context, ButtonSize.medium)),
  useCase('groß', (context) => _sizes(context, ButtonSize.large)),
  useCase(
    'groß, volle Breite',
    (context) => AppButton.primary(
      label: 'Einsatz starten',
      icon: Icons.play_arrow,
      size: ButtonSize.large,
      expand: true,
      onPressed: tapped(context),
    ),
  ),
  useCase(
    'mit Icon',
    (context) => wrapped([
      for (final (_, make) in _kinds)
        make(label: 'Hinzufügen', icon: Icons.add, onPressed: tapped(context)),
    ]),
  ),
  useCase(
    'deaktiviert',
    (context) => wrapped([
      for (final (_, make) in _kinds)
        make(label: 'Speichern', onPressed: _handler(context, enabled: false)),
    ]),
  ),
  useCase(
    'lädt',
    (context) => wrapped([
      for (final (_, make) in _kinds)
        make(label: 'Speichern', busy: true, onPressed: tapped(context)),
    ]),
  ),
  useCase(
    'auf dunklem Grund',
    (context) => _Surface(
      tone: ButtonTone.onDark,
      child: wrapped([
        for (final (_, make) in _kinds)
          make(
            label: 'Öffnen',
            tone: ButtonTone.onDark,
            onPressed: tapped(context),
          ),
      ]),
    ),
  ),
]);

WidgetbookComponent appIconButton() => component('AppIconButton', [
  useCase(
    'Umschalter',
    (context) => wrapped([
      for (final selected in [false, true])
        AppIconButton.toggle(
          icon: selected ? Icons.filter_alt : Icons.filter_alt_outlined,
          tooltip: 'Filtern',
          selected: selected,
          onPressed: _handler(context, enabled: true),
        ),
    ]),
  ),
  useCase(
    'Standard',
    (context) => wrapped([
      for (final tone in ButtonTone.values)
        _Surface(
          tone: tone,
          child: AppIconButton(
            icon: Icons.edit_outlined,
            tooltip: 'Bearbeiten',
            tone: tone,
            onPressed: tapped(context),
          ),
        ),
    ]),
  ),
  useCase(
    'Größen',
    (context) => wrapped([
      for (final size in ButtonSize.values)
        AppIconButton(
          icon: Icons.chevron_right,
          tooltip: 'Weiter',
          size: size,
          onPressed: tapped(context),
        ),
    ]),
  ),
  useCase(
    'gefüllt',
    (context) => wrapped([
      for (final size in ButtonSize.values)
        AppIconButton.filled(
          icon: Icons.arrow_upward,
          tooltip: 'Senden',
          size: size,
          onPressed: tapped(context),
        ),
    ]),
  ),
  useCase(
    'deaktiviert',
    (context) => wrapped([
      AppIconButton(
        icon: Icons.delete_outline,
        tooltip: 'Löschen',
        onPressed: _handler(context, enabled: false),
      ),
      AppIconButton.filled(
        icon: Icons.arrow_upward,
        tooltip: 'Senden',
        onPressed: _handler(context, enabled: false),
      ),
    ]),
  ),
  useCase(
    'auf dunklem Grund',
    (context) => _Surface(
      tone: ButtonTone.onDark,
      child: wrapped([
        AppIconButton(
          icon: Icons.close,
          tooltip: 'Schließen',
          tone: ButtonTone.onDark,
          onPressed: tapped(context),
        ),
        AppIconButton.filled(
          icon: Icons.arrow_upward,
          tooltip: 'Senden',
          tone: ButtonTone.onDark,
          onPressed: tapped(context),
        ),
      ]),
    ),
  ),
]);

/// The surface a button of [tone] is made for: dark teal for `onDark`, the
/// accent fill for `onAccent`, the page for the others.
class _Surface extends StatelessWidget {
  const _Surface({required this.tone, required this.child});

  final ButtonTone tone;
  final Widget child;

  @override
  Widget build(BuildContext context) {
    final colors = context.colors;
    final fill = switch (tone) {
      ButtonTone.onDark => colors.sidebar,
      ButtonTone.onAccent => colors.teal,
      _ => null,
    };
    if (fill == null) return child;
    return DecoratedBox(
      decoration: BoxDecoration(color: fill, borderRadius: AppRadius.lg),
      child: Padding(
        padding: const EdgeInsets.all(AppSpacing.md),
        child: child,
      ),
    );
  }
}
