import 'package:material_ui/material_ui.dart';
import 'package:nahbar/chat_emoji.dart';
import 'package:widgetbook/widgetbook.dart';

import '../../use_case.dart';

WidgetbookComponent chatEmojiPicker() => component('ChatEmojiPicker', [
  useCase(
    'Standard',
    (context) => Align(
      alignment: Alignment.topLeft,
      child: Material(
        type: MaterialType.transparency,
        child: ChatEmojiPicker(
          onPick: (emoji) => tapped(context, '$emoji gewählt')(),
        ),
      ),
    ),
  ),
]);
