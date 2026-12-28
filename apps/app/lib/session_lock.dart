import 'dart:async';

import 'package:material_ui/material_ui.dart';
import 'package:flutter/services.dart';

import 'app_state.dart';
import 'palette/palette_recents.dart';

/// How long a signed-in device may sit untouched before the app signs out.
const sessionInactivityLimit = Duration(minutes: 15);

/// Signs the user out after [limit] without a touch or key press. Phones and
/// private tablets get lost or lent out, so patient data must not stay open
/// behind a forgotten screen. Unsent captures stay on the device and are sent
/// after the next sign-in.
class SessionLockScope extends StatefulWidget {
  const SessionLockScope({
    super.key,
    required this.child,
    required this.onExpired,
    this.state,
    this.limit = sessionInactivityLimit,
  });

  final Widget child;

  /// Called after the sign-out, so the app can show the login screen.
  final VoidCallback onExpired;
  final AppState? state;
  final Duration limit;

  @override
  State<SessionLockScope> createState() => _SessionLockScopeState();
}

class _SessionLockScopeState extends State<SessionLockScope>
    with WidgetsBindingObserver {
  Timer? _timer;
  DateTime _lastActivity = DateTime.now();

  AppState get _state => widget.state ?? appState;

  @override
  void initState() {
    super.initState();
    WidgetsBinding.instance.addObserver(this);
    HardwareKeyboard.instance.addHandler(_onKey);
    _state.addListener(_onStateChanged);
    _onStateChanged();
  }

  @override
  void dispose() {
    _timer?.cancel();
    _state.removeListener(_onStateChanged);
    HardwareKeyboard.instance.removeHandler(_onKey);
    WidgetsBinding.instance.removeObserver(this);
    super.dispose();
  }

  bool _onKey(KeyEvent event) {
    _touch();
    return false;
  }

  void _onStateChanged() {
    if (_state.connected) {
      if (_timer == null) _touch();
    } else {
      _timer?.cancel();
      _timer = null;
    }
  }

  void _touch() {
    _lastActivity = DateTime.now();
    if (!_state.connected) return;
    _timer?.cancel();
    _timer = Timer(widget.limit, _expire);
  }

  /// Timers stop while a phone sleeps or a tab is in the background, so the
  /// wall clock decides when the app comes back.
  @override
  void didChangeAppLifecycleState(AppLifecycleState lifecycle) {
    if (lifecycle == AppLifecycleState.resumed &&
        _state.connected &&
        DateTime.now().difference(_lastActivity) >= widget.limit) {
      _expire();
    }
  }

  void _expire() {
    _timer = null;
    if (!_state.connected) return;
    _state.expireSession(
      'Aus Sicherheitsgründen wurdest du nach ${widget.limit.inMinutes} Minuten '
      'ohne Eingabe abgemeldet. Bitte melde dich erneut an.',
    );
    unawaited(paletteRecents.clearAll());
    widget.onExpired();
  }

  @override
  Widget build(BuildContext context) =>
      Listener(onPointerDown: (_) => _touch(), child: widget.child);
}
