import 'package:material_ui/material_ui.dart';

import 'chat_store.dart';

/// Keeps the chat counters fresh while [child] is shown and the app is on
/// screen. A shell puts it around its pages; a null [store] is a session
/// without chat.
class ChatPolling extends StatefulWidget {
  const ChatPolling({super.key, required this.store, required this.child});

  final ChatStore? store;
  final Widget child;

  @override
  State<ChatPolling> createState() => _ChatPollingState();
}

class _ChatPollingState extends State<ChatPolling> {
  late final AppLifecycleListener _lifecycle;

  @override
  void initState() {
    super.initState();
    _lifecycle = AppLifecycleListener(
      onShow: () => widget.store?.foreground = true,
      onHide: () => widget.store?.foreground = false,
    );
    widget.store?.start();
  }

  @override
  void didUpdateWidget(ChatPolling oldWidget) {
    super.didUpdateWidget(oldWidget);
    if (oldWidget.store == widget.store) return;
    oldWidget.store?.stop();
    widget.store?.start();
  }

  @override
  void dispose() {
    _lifecycle.dispose();
    widget.store?.stop();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) => widget.child;
}

/// Tells the [store] that the room list in [child] is on screen, which it is
/// not while another page or tab covers it.
class ChatRoomsOnScreen extends StatefulWidget {
  const ChatRoomsOnScreen({
    super.key,
    required this.store,
    required this.child,
  });

  final ChatStore store;
  final Widget child;

  @override
  State<ChatRoomsOnScreen> createState() => _ChatRoomsOnScreenState();
}

class _ChatRoomsOnScreenState extends State<ChatRoomsOnScreen> {
  /// The store that counts this list.
  ChatStore? _shownIn;
  var _visible = false;

  @override
  void didChangeDependencies() {
    super.didChangeDependencies();
    _visible = TickerMode.valuesOf(context).enabled;
    _tell();
  }

  @override
  void didUpdateWidget(ChatRoomsOnScreen oldWidget) {
    super.didUpdateWidget(oldWidget);
    _tell();
  }

  @override
  void dispose() {
    _visible = false;
    _tell();
    super.dispose();
  }

  void _tell() {
    final store = _visible ? widget.store : null;
    if (identical(store, _shownIn)) return;
    _shownIn?.hideRooms();
    store?.showRooms();
    _shownIn = store;
  }

  @override
  Widget build(BuildContext context) => widget.child;
}
