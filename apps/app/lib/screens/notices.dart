import 'package:material_ui/material_ui.dart';

import '../app_state.dart';
import '../buttons.dart';
import '../models.dart';
import '../notice_model.dart';
import '../theme.dart';
import '../widgets.dart';

/// The unread hints of the signed-in person, e.g. that a visit was cancelled
/// or suspended, each with a button that marks it as read. Empty when there
/// is none.
class NoticeList extends StatelessWidget {
  const NoticeList({super.key});

  @override
  Widget build(BuildContext context) => ListenableBuilder(
    listenable: appState,
    builder: (context, _) {
      final unread = appState.unreadNotices;
      if (unread.isEmpty) return const SizedBox.shrink();
      return Padding(
        padding: const EdgeInsets.only(bottom: 14),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            for (final notice in unread) ...[
              NoticeCard(notice),
              const SizedBox(height: 8),
            ],
          ],
        ),
      );
    },
  );
}

class NoticeCard extends StatelessWidget {
  const NoticeCard(this.notice, {super.key});
  final Notice notice;

  @override
  Widget build(BuildContext context) {
    return Container(
      padding: const EdgeInsets.fromLTRB(12, 10, 4, 10),
      decoration: BoxDecoration(
        color: context.colors.amberSoft,
        borderRadius: BorderRadius.circular(12),
        border: Border.all(color: context.colors.amber),
      ),
      child: Row(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Padding(
            padding: EdgeInsets.only(top: 2),
            child: Icon(
              Icons.event_busy_outlined,
              size: 18,
              color: context.colors.amber,
            ),
          ),
          const SizedBox(width: 10),
          Expanded(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Text(notice.text, style: AppText.body),
                const SizedBox(height: 2),
                Text(dateTimeDe(notice.createdAt), style: context.smallText),
              ],
            ),
          ),
          AppIconButton(
            icon: Icons.check,
            tooltip: 'Als gelesen markieren',
            onPressed: appState.saving('notice-${notice.id}')
                ? null
                : () =>
                      runApiAction(context, () => appState.readNotice(notice)),
            size: ButtonSize.small,
          ),
        ],
      ),
    );
  }
}
