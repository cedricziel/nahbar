import 'package:material_ui/material_ui.dart';
import 'package:flutter/services.dart';
import 'package:go_router/go_router.dart';

import '../access.dart';
import '../app_state.dart';
import '../filter_bar.dart';
import 'palette_panel.dart';

export 'palette_panel.dart' show openPalette;

const _outsideOffice = {'login', 'passwort-festlegen', 'field', 'betreuung'};

/// The search shortcuts on every page the office roles see: the shell pages
/// and the detail pages alike. ⌘K and Ctrl+K open the palette. “/” (outside
/// text fields) and ⌘F or Ctrl+F focus the [FilterSearchField] of the page;
/// without one, “/” opens the palette and ⌘F stays with the browser.
class PaletteHost extends StatefulWidget {
  const PaletteHost({super.key, required this.router, required this.child});

  final GoRouter router;
  final Widget child;

  @override
  State<PaletteHost> createState() => _PaletteHostState();
}

class _PaletteHostState extends State<PaletteHost> {
  @override
  void initState() {
    super.initState();
    HardwareKeyboard.instance.addHandler(_onKey);
  }

  @override
  void dispose() {
    HardwareKeyboard.instance.removeHandler(_onKey);
    super.dispose();
  }

  bool get _onOfficePage {
    final segments = widget.router.state.uri.pathSegments;
    return segments.isNotEmpty &&
        !_outsideOffice.contains(segments.first) &&
        mayOpen(appState.access, '/dashboard');
  }

  bool get _typing =>
      FocusManager.instance.primaryFocus?.context
          ?.findAncestorWidgetOfExactType<EditableText>() !=
      null;

  bool _onKey(KeyEvent event) {
    if (event is! KeyDownEvent || paletteIsOpen) return false;
    final keyboard = HardwareKeyboard.instance;
    final command = keyboard.isMetaPressed || keyboard.isControlPressed;
    final chord = command && event.logicalKey == LogicalKeyboardKey.keyK;
    final find =
        command &&
        !keyboard.isShiftPressed &&
        !keyboard.isAltPressed &&
        event.logicalKey == LogicalKeyboardKey.keyF;
    final slash =
        (event.logicalKey == LogicalKeyboardKey.slash ||
            event.character == '/') &&
        !command &&
        !keyboard.isAltPressed &&
        !_typing;
    final context = widget.router.routerDelegate.navigatorKey.currentContext;
    if (!(chord || find || slash) || context == null || !_onOfficePage) {
      return false;
    }
    if (find || slash) {
      if (FilterSearchField.focusOnPage()) return true;
      if (find) return false;
    }
    openPalette(context);
    return true;
  }

  @override
  Widget build(BuildContext context) => widget.child;
}
