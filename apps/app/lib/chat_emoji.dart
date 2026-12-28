import 'package:material_ui/material_ui.dart';

import 'chat_models.dart';
import 'theme.dart';

/// The offered emoji ([chatReactions]) in a grid, for reacting to a message and
/// for writing one.
class ChatEmojiPicker extends StatelessWidget {
  const ChatEmojiPicker({super.key, required this.onPick});

  final ValueChanged<String> onPick;

  /// Five buttons of 48 px in a row.
  static const _width = 240.0;

  @override
  Widget build(BuildContext context) => SizedBox(
    width: _width,
    child: Wrap(
      children: [
        for (final emoji in chatReactions)
          Tooltip(
            message: emoji,
            child: InkWell(
              onTap: () => onPick(emoji),
              borderRadius: AppRadius.md,
              child: SizedBox.square(
                dimension: _width / 5,
                child: Center(
                  child: Text(
                    emoji,
                    style: AppText.chatEmoji,
                    textScaler: TextScaler.noScaling,
                  ),
                ),
              ),
            ),
          ),
      ],
    ),
  );
}
