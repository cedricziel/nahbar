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
