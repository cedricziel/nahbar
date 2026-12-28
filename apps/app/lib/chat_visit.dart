import 'package:material_ui/material_ui.dart';

import 'buttons.dart';
import 'chat_models.dart';
import 'models.dart';
import 'theme.dart';
import 'widgets.dart';

/// Lets a person choose a visit to link to a message. [load] returns the
/// published visits they may open themselves. Returns null when cancelled.
Future<ChatVisitView?> showChatVisitPicker(
  BuildContext context, {
  required Future<List<ChatVisitView>> Function() load,
}) => showDialog<ChatVisitView>(
  context: context,
  builder: (_) => _VisitPicker(load),
);

class _VisitPicker extends StatefulWidget {
  const _VisitPicker(this.load);

  final Future<List<ChatVisitView>> Function() load;

  @override
  State<_VisitPicker> createState() => _VisitPickerState();
}

class _VisitPickerState extends State<_VisitPicker> {
  late var _visits = widget.load();

  static String _label(ChatVisitView visit) => [
    weekdayDateShort(visit.start),
    '${timeDe(visit.start)}–${timeDe(visit.end)}',
    visit.service,
    ?visit.client,
  ].join(' · ');

  Widget _choices(List<ChatVisitView> visits) => visits.isEmpty
      ? const EmptyState(
          icon: Icons.event_busy_outlined,
          title: 'Keine Einsätze',
          message: 'Es gibt keinen veröffentlichten Einsatz zum Verknüpfen.',
        )
      : SearchSelect<String>(
          label: 'Einsatz',
          value: null,
          options: {for (final visit in visits) visit.id: _label(visit)},
          onChanged: (id) {
            if (id == null) return;
            Navigator.pop(context, visits.firstWhere((v) => v.id == id));
          },
        );

  @override
  Widget build(BuildContext context) => AlertDialog(
    title: const Text('Einsatz verknüpfen'),
    scrollable: true,
    content: SizedBox(
      width: 420,
      child: FutureBuilder(
        future: _visits,
        builder: (context, snapshot) {
          if (snapshot.connectionState != ConnectionState.done) {
            return const LoadingState();
          }
          if (snapshot.hasError) {
            return LoadError(
              title: 'Einsätze konnten nicht geladen werden',
              error: snapshot.error,
              onRetry: () => setState(() {
                _visits = widget.load();
              }),
            );
          }
          return _choices(snapshot.requireData);
        },
      ),
    ),
    actions: [
      AppButton.tertiary(
        label: 'Abbrechen',
        onPressed: () => Navigator.pop(context),
      ),
    ],
  );
}

/// A linked visit: day, time and service for every member of the room, the
/// client only when the data holds one. [onOpen] makes the card a link, for a
/// person who sees the client; [onRemove] is for the visit attached to a
/// message still being written.
class ChatVisitCard extends StatelessWidget {
  const ChatVisitCard({
    super.key,
    required this.visit,
    this.onOpen,
    this.onRemove,
  });

  final ChatVisitView visit;
  final VoidCallback? onOpen;
  final VoidCallback? onRemove;

  static const _restricted = 'Kunde nur für Zuständige sichtbar';

  String get _day => weekdayDateShort(visit.start);

  String get _semanticsLabel => [
    'Einsatz $_day',
    '${timeDe(visit.start)} bis ${timeDe(visit.end)} Uhr',
    visit.service,
    if (visit.client case final client?) ...[
      client,
      ?visit.address,
    ] else
      _restricted,
  ].join(', ');

  @override
  Widget build(BuildContext context) {
    final colors = context.colors;
    final open = visit.client == null ? null : onOpen;
    Widget details = Padding(
      padding: const EdgeInsets.all(AppSpacing.md),
      child: Row(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Icon(Icons.event_outlined, size: AppIconSize.md, color: colors.teal),
          const SizedBox(width: AppSpacing.md),
          Expanded(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Text(
                  '$_day · ${timeDe(visit.start)} – ${timeDe(visit.end)}',
                  style: AppText.infoValue,
                ),
                Text(visit.service, style: context.smallText),
                if (visit.client case final client?) ...[
                  Text(client, style: AppText.infoValue),
                  if (visit.address case final address?)
                    Text(address, style: context.smallText),
                ] else
                  Row(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      Icon(
                        Icons.shield_outlined,
                        size: AppIconSize.sm,
                        color: colors.muted,
                      ),
                      const SizedBox(width: AppSpacing.xs),
                      Expanded(
                        child: Text(_restricted, style: context.smallText),
                      ),
                    ],
                  ),
              ],
            ),
          ),
        ],
      ),
    );
    details = Semantics(
      container: true,
      button: open != null,
      label: _semanticsLabel,
      onTap: open,
      excludeSemantics: true,
      child: open == null
          ? details
          : Tooltip(
              message: 'Einsatz öffnen',
              child: InkWell(onTap: open, child: details),
            ),
    );
    return ConstrainedBox(
      constraints: const BoxConstraints(maxWidth: 360),
      child: Material(
        color: colors.paper,
        clipBehavior: Clip.antiAlias,
        shape: RoundedRectangleBorder(
          borderRadius: AppRadius.lg,
          side: BorderSide(color: colors.border),
        ),
        child: onRemove == null
            ? details
            : Row(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Expanded(child: details),
                  AppIconButton(
                    icon: Icons.close,
                    tooltip: 'Einsatzverweis entfernen',
                    size: ButtonSize.small,
                    onPressed: onRemove,
                  ),
                ],
              ),
      ),
    );
  }
}
