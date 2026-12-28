import 'package:material_ui/material_ui.dart';

import 'chat_models.dart';
import 'models.dart';
import 'theme.dart';
import 'widgets.dart';

/// How much a [ChatRoomList] says per room.
enum ChatRoomListStyle {
  /// One line per room, for the column beside an open room in the office.
  compact,

  /// A card with the last message and its time, for the phone.
  roomy,
}

/// The rooms in the order given: they never move when something is written, so
/// a room is always in the same place. A room the person has not joined does
/// not open. Does not scroll by itself.
class ChatRoomList extends StatelessWidget {
  const ChatRoomList({
    super.key,
    required List<ChatRoomView> this.rooms,
    required ValueChanged<ChatRoomView> this.onSelect,
    this.selectedId,
    this.style = ChatRoomListStyle.compact,
    this.now,
  }) : onRetry = null,
       error = null;

  const ChatRoomList.loading({super.key})
    : rooms = null,
      onSelect = null,
      selectedId = null,
      style = ChatRoomListStyle.compact,
      now = null,
      onRetry = null,
      error = null;

  const ChatRoomList.failed({
    super.key,
    required VoidCallback this.onRetry,
    this.error,
  }) : rooms = null,
       onSelect = null,
       selectedId = null,
       style = ChatRoomListStyle.compact,
       now = null;

  final List<ChatRoomView>? rooms;
  final ValueChanged<ChatRoomView>? onSelect;

  /// The room that is open beside the list.
  final String? selectedId;
  final ChatRoomListStyle style;

  /// The moment the times are read against; now when omitted.
  final DateTime? now;
  final VoidCallback? onRetry;
  final Object? error;

  @override
  Widget build(BuildContext context) {
    if (onRetry case final retry?) {
      return LoadError(
        title: 'Räume konnten nicht geladen werden.',
        error: error,
        onRetry: retry,
      );
    }
    final rooms = this.rooms;
    if (rooms == null) return const LoadingState(label: 'Räume werden geladen');
    if (rooms.isEmpty) {
      return const EmptyState(
        icon: Icons.forum_outlined,
        title: 'Keine Räume',
        message: 'Du bist noch in keinem Raum.',
      );
    }
    final now = this.now ?? DateTime.now();
    final roomy = style == ChatRoomListStyle.roomy;
    final entries = [
      for (final room in rooms)
        ChatRoomEntry(
          key: ValueKey(room.id),
          room: room,
          style: style,
          selected: room.id == selectedId,
          now: now,
          onTap: room.joined ? () => onSelect!(room) : null,
        ),
    ];
    if (!roomy) {
      return Column(mainAxisSize: MainAxisSize.min, children: entries);
    }
    return Material(
      color: context.colors.surface,
      clipBehavior: Clip.antiAlias,
      shape: RoundedRectangleBorder(
        borderRadius: AppRadius.xl,
        side: BorderSide(color: context.colors.border),
      ),
      child: Column(
        mainAxisSize: MainAxisSize.min,
        children: [
          for (final (index, entry) in entries.indexed) ...[
            if (index > 0) Divider(height: 1, color: context.colors.border),
            entry,
          ],
        ],
      ),
    );
  }
}

/// One room: its name, whether something is new, and whether it is muted or
/// archived. A room the person has not joined shows who is in it instead and
/// has no [onTap].
class ChatRoomEntry extends StatelessWidget {
  const ChatRoomEntry({
    super.key,
    required this.room,
    this.onTap,
    required this.now,
    this.style = ChatRoomListStyle.compact,
    this.selected = false,
  });

  final ChatRoomView room;
  final VoidCallback? onTap;
  final DateTime now;
  final ChatRoomListStyle style;
  final bool selected;

  bool get _isNew => room.unread || room.mentions > 0;

  String get _mentionLabel => room.mentions == 1
      ? '1 Erwähnung oder Antwort'
      : '${room.mentions} Erwähnungen und Antworten';

  String get _members {
    final count = room.memberCount!;
    return count == 1 ? '1 Person' : '$count Personen';
  }

  String get _semanticsLabel => [
    'Raum ${room.name}',
    if (room.mentions > 0)
      _mentionLabel
    else if (room.unread)
      'neue Nachrichten',
    if (room.muted) 'stummgeschaltet',
    if (room.archived) 'archiviert',
    if (!room.joined) ...[
      room.membership!.label,
      _members,
      'du bist nicht dabei',
    ] else if (style == ChatRoomListStyle.roomy) ...[
      ?room.preview,
      if (room.lastAt case final at?) chatTimeDe(at, now),
    ],
  ].join(', ');

  @override
  Widget build(BuildContext context) {
    final colors = context.colors;
    final compact = style == ChatRoomListStyle.compact;
    final name = EllipsisText(
      room.name,
      style: (_isNew ? AppText.chatRoomNew : AppText.chatRoom).copyWith(
        color: selected
            ? colors.tealInk
            : _isNew || !compact
            ? colors.ink
            : colors.muted,
      ),
    );
    final marks = [
      if (room.muted)
        const _Mark(Icons.notifications_off_outlined, 'Stummgeschaltet'),
      if (room.archived) const _Mark(Icons.archive_outlined, 'Archiviert'),
      if (room.mentions > 0)
        _Count(room.mentions, _mentionLabel)
      else if (room.unread)
        _Dot(muted: room.muted),
    ];
    final members = room.joined
        ? null
        : Text(
            '${room.membership!.label} · $_members',
            style: context.smallText,
          );
    final icon = room.joined ? Icons.tag : Icons.lock_outline;
    return Semantics(
      container: true,
      button: room.joined,
      selected: selected,
      label: _semanticsLabel,
      onTap: onTap,
      excludeSemantics: true,
      child: Material(
        color: selected ? colors.tealSoft : Colors.transparent,
        borderRadius: compact ? AppRadius.md : null,
        child: InkWell(
          onTap: onTap,
          borderRadius: compact ? AppRadius.md : null,
          child: ConstrainedBox(
            constraints: const BoxConstraints(minHeight: 48),
            child: Padding(
              padding: const EdgeInsets.symmetric(
                horizontal: AppSpacing.md,
                vertical: AppSpacing.sm,
              ),
              child: compact
                  ? Row(
                      children: [
                        Icon(
                          icon,
                          size: AppIconSize.md,
                          color: selected ? colors.tealInk : colors.muted,
                        ),
                        const SizedBox(width: AppSpacing.md),
                        Expanded(
                          child: members == null
                              ? name
                              : Column(
                                  crossAxisAlignment: CrossAxisAlignment.start,
                                  children: [name, members],
                                ),
                        ),
                        ...marks,
                      ],
                    )
                  : _roomy(context, icon, name, members, marks),
            ),
          ),
        ),
      ),
    );
  }

  Widget _roomy(
    BuildContext context,
    IconData icon,
    Widget name,
    Widget? members,
    List<Widget> marks,
  ) {
    final colors = context.colors;
    return Row(
      children: [
        Container(
          width: AppIconSize.tile,
          height: AppIconSize.tile,
          decoration: BoxDecoration(
            color: _isNew ? colors.tealSoft : colors.sand,
            borderRadius: AppRadius.lg,
          ),
          child: Icon(
            icon,
            size: AppIconSize.lg,
            color: _isNew ? colors.tealInk : colors.muted,
          ),
        ),
        const SizedBox(width: AppSpacing.md),
        Expanded(
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              // With large text the time moves below instead of cutting the
              // name off.
              SizedBox(
                width: double.infinity,
                child: Wrap(
                  alignment: WrapAlignment.spaceBetween,
                  crossAxisAlignment: WrapCrossAlignment.center,
                  spacing: AppSpacing.sm,
                  children: [
                    name,
                    if (room.lastAt case final at?)
                      Text(chatTimeDe(at, now), style: context.smallText),
                  ],
                ),
              ),
              Row(
                children: [
                  Expanded(
                    child:
                        members ??
                        EllipsisText(
                          room.preview ?? 'Noch keine Nachrichten',
                          style: context.smallText,
                        ),
                  ),
                  ...marks,
                ],
              ),
            ],
          ),
        ),
      ],
    );
  }
}

/// A small state icon at the end of a room's line.
class _Mark extends StatelessWidget {
  const _Mark(this.icon, this.label);

  final IconData icon;
  final String label;

  @override
  Widget build(BuildContext context) => Padding(
    padding: const EdgeInsets.only(left: AppSpacing.sm),
    child: Tooltip(
      message: label,
      child: Icon(icon, size: AppIconSize.sm, color: context.colors.muted),
    ),
  );
}

/// The number of mentions and replies, muted rooms included: it is what the
/// chat area's counter adds up.
class _Count extends StatelessWidget {
  const _Count(this.count, this.label);

  final int count;
  final String label;

  @override
  Widget build(BuildContext context) => Padding(
    padding: const EdgeInsets.only(left: AppSpacing.sm),
    child: Tooltip(
      message: label,
      child: Container(
        // As wide as it is high at any text size, so one digit stays round.
        constraints: BoxConstraints(
          minWidth: MediaQuery.textScalerOf(context).scale(AppIconSize.md),
        ),
        padding: const EdgeInsets.symmetric(horizontal: AppSpacing.xs),
        alignment: Alignment.center,
        decoration: BoxDecoration(
          color: context.colors.amber,
          borderRadius: AppRadius.pill,
        ),
        child: Text(
          count > 99 ? '99+' : '$count',
          style: AppText.chatCount.copyWith(color: context.colors.onAccent),
        ),
      ),
    ),
  );
}

class _Dot extends StatelessWidget {
  const _Dot({required this.muted});

  final bool muted;

  @override
  Widget build(BuildContext context) => Padding(
    padding: const EdgeInsets.only(left: AppSpacing.sm),
    child: Tooltip(
      message: 'Neue Nachrichten',
      child: Container(
        width: AppSpacing.sm,
        height: AppSpacing.sm,
        decoration: BoxDecoration(
          color: muted ? context.colors.muted : context.colors.amber,
          shape: BoxShape.circle,
        ),
      ),
    ),
  );
}
