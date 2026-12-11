import 'dart:async';

import 'package:flutter/material.dart';

import 'theme.dart';

/// Returns an identifier of the build the server currently serves, or null
/// when it cannot tell, for example while offline.
typedef BuildProbe = Future<String?> Function();

/// Notices when the server has deployed a build other than the one running.
/// The first build the probe reports counts as the running one.
class AppUpdateWatcher extends ChangeNotifier {
  AppUpdateWatcher(this._probe);

  final BuildProbe _probe;
  String? _running;
  bool _available = false;

  bool get available => _available;

  Future<void> check() async {
    if (_available) return;
    final String? served;
    try {
      served = await _probe();
    } catch (_) {
      return;
    }
    if (served == null) return;
    _running ??= served;
    if (served != _running) {
      _available = true;
      notifyListeners();
    }
  }
}

/// Checks for a new build at start, whenever the app returns to the
/// foreground and every [interval], and then shows a banner offering a reload.
/// An installed web app can stay open for days, so it would otherwise keep
/// running an old build.
class AppUpdateScope extends StatefulWidget {
  const AppUpdateScope({
    super.key,
    required this.watcher,
    required this.onReload,
    required this.child,
    this.interval = const Duration(minutes: 15),
  });

  final AppUpdateWatcher watcher;
  final VoidCallback onReload;
  final Widget child;
  final Duration interval;

  @override
  State<AppUpdateScope> createState() => _AppUpdateScopeState();
}

class _AppUpdateScopeState extends State<AppUpdateScope>
    with WidgetsBindingObserver {
  late final Timer _timer;

  @override
  void initState() {
    super.initState();
    WidgetsBinding.instance.addObserver(this);
    widget.watcher.addListener(_onChanged);
    _timer = Timer.periodic(widget.interval, (_) => widget.watcher.check());
    widget.watcher.check();
  }

  @override
  void dispose() {
    _timer.cancel();
    widget.watcher.removeListener(_onChanged);
    WidgetsBinding.instance.removeObserver(this);
    super.dispose();
  }

  void _onChanged() {
    if (widget.watcher.available) _timer.cancel();
    setState(() {});
  }

  @override
  void didChangeAppLifecycleState(AppLifecycleState lifecycle) {
    if (lifecycle == AppLifecycleState.resumed) widget.watcher.check();
  }

  @override
  Widget build(BuildContext context) {
    if (!widget.watcher.available) return widget.child;
    return Column(
      children: [
        Material(
          color: context.colors.teal,
          child: SafeArea(
            bottom: false,
            child: Padding(
              padding: const EdgeInsets.symmetric(horizontal: 16, vertical: 4),
              child: Row(
                children: [
                  Icon(Icons.system_update_alt, color: context.colors.onAccent),
                  const SizedBox(width: 12),
                  Expanded(
                    child: Text(
                      'Eine neue Version von Nahbar ist da.',
                      style: TextStyle(color: context.colors.onAccent),
                    ),
                  ),
                  TextButton(
                    onPressed: widget.onReload,
                    style: TextButton.styleFrom(
                      foregroundColor: context.colors.onAccent,
                    ),
                    child: const Text('Neu laden'),
                  ),
                ],
              ),
            ),
          ),
        ),
        Expanded(child: widget.child),
      ],
    );
  }
}
