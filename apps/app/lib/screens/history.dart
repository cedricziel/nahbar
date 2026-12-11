import 'dart:async';

import 'package:flutter/material.dart';

import '../app_state.dart';
import '../buttons.dart';
import '../changes_model.dart';
import '../models.dart';
import '../theme.dart';
import '../widgets.dart';

/// Adds the "Verlauf" tab to a record's detail page for office and pdl. Other
/// roles get [overview] alone, because the API refuses them the history.
class HistoryTabs extends StatelessWidget {
  const HistoryTabs({
    super.key,
    required this.entity,
    required this.entityId,
    required this.overview,
    this.state,
  });

  final String entity;
  final String entityId;

  /// The page body that shows without the tab.
  final Widget overview;

  /// Defaults to the global app state.
  final AppState? state;

  @override
  Widget build(BuildContext context) {
    if (!(state ?? appState).canViewChangeLog) return overview;
    return DefaultTabController(
      length: 2,
      child: Column(
        children: [
          Container(
            color: context.colors.surface,
            child: TabBar(
              labelColor: context.colors.teal,
              unselectedLabelColor: context.colors.muted,
              indicatorColor: context.colors.teal,
              dividerColor: context.colors.border,
              tabs: [
                Tab(text: 'Übersicht'),
                Tab(text: 'Verlauf'),
              ],
            ),
          ),
          Expanded(
            child: TabBarView(
              // Swiping would fight the horizontal scrolling of wide tables.
              physics: const NeverScrollableScrollPhysics(),
              children: [
                overview,
                SingleChildScrollView(
                  padding: context.pagePadding,
                  child: EntityHistoryView(
                    entity: entity,
                    entityId: entityId,
                    state: state,
                  ),
                ),
              ],
            ),
          ),
        ],
      ),
    );
  }
}

/// Shows [entity]'s history in a dialog, for records without a detail page.
Future<void> showHistoryDialog(
  BuildContext context, {
  required String title,
  required String entity,
  required String entityId,
}) => showDialog<void>(
  context: context,
  builder: (dialogContext) => AlertDialog(
    title: Text(title),
    scrollable: true,
    insetPadding: const EdgeInsets.symmetric(horizontal: 12, vertical: 24),
    contentPadding: const EdgeInsets.fromLTRB(16, 8, 16, 0),
    content: ConstrainedBox(
      constraints: const BoxConstraints(maxWidth: 460),
      child: EntityHistoryView(entity: entity, entityId: entityId),
    ),
    actions: [
      AppButton.tertiary(
        label: 'Schließen',
        onPressed: () => Navigator.pop(dialogContext),
      ),
    ],
  ),
);

/// The versions of one record, newest first. Selecting one shows the fields
/// it changed, with their values before and after.
class EntityHistoryView extends StatefulWidget {
  const EntityHistoryView({
    super.key,
    required this.entity,
    required this.entityId,
    this.state,
  });

  final String entity;
  final String entityId;

  /// Defaults to the global app state.
  final AppState? state;

  @override
  State<EntityHistoryView> createState() => _EntityHistoryViewState();
}

class _EntityHistoryViewState extends State<EntityHistoryView> {
  late final AppState _app = widget.state ?? appState;
  late Future<EntityHistory> _history = _loadHistory();
  final _details = <int, Future<VersionDetail>>{};
  int? _open;

  Future<EntityHistory> _loadHistory() =>
      _app.getEntityHistory(widget.entity, widget.entityId);

  void _reload() => setState(() {
    _details.clear();
    _open = null;
    _history = _loadHistory();
  });

  void _toggle(int version) => setState(() {
    _open = _open == version ? null : version;
    if (_open != null) {
      _details.putIfAbsent(version, () {
        final detail = _app.getEntityVersion(
          widget.entity,
          widget.entityId,
          version,
        );
        // A failed load is dropped, so opening the version again retries it.
        detail.ignore();
        unawaited(
          detail.then<void>((_) {}, onError: (_) => _details.remove(version)),
        );
        return detail;
      });
    }
  });

  @override
  Widget build(BuildContext context) => FutureBuilder<EntityHistory>(
    future: _history,
    builder: (context, snapshot) {
      if (snapshot.hasError) {
        return LoadError(
          title: 'Der Verlauf konnte nicht geladen werden.',
          error: snapshot.error,
          onRetry: _reload,
        );
      }
      final history = snapshot.data;
      if (history == null) return const SoftProgress.loading();
      return Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          if (history.versions.isEmpty)
            const EmptyState(
              icon: Icons.history,
              title: 'Noch kein Verlauf',
              message: 'Für diesen Datensatz liegen noch keine Änderungen vor.',
            )
          else if (!history.complete && history.since != null)
            Padding(
              padding: const EdgeInsets.only(bottom: 10),
              child: Text(
                'Verlauf beginnt am ${dateDe(history.since!)}',
                style: context.smallText,
              ),
            ),
          for (final version in history.versions) ...[
            _VersionTile(
              entry: version,
              open: _open == version.version,
              detail: _details[version.version],
              onTap: () => _toggle(version.version),
            ),
            const SizedBox(height: 8),
          ],
          const SizedBox(height: 16),
          _ViewedBy(history.viewedBy),
        ],
      );
    },
  );
}

/// Who opened the record, one row per person.
class _ViewedBy extends StatelessWidget {
  const _ViewedBy(this.viewers);
  final List<Viewer> viewers;

  @override
  Widget build(BuildContext context) => Column(
    crossAxisAlignment: CrossAxisAlignment.stretch,
    children: [
      const Text('Eingesehen von', style: AppText.h3),
      const SizedBox(height: 8),
      if (viewers.isEmpty)
        Text(
          'Noch niemand hat diesen Datensatz eingesehen.',
          style: context.smallText,
        ),
      for (final viewer in viewers)
        Padding(
          padding: const EdgeInsets.only(bottom: 8),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Text(
                viewer.name,
                style: AppText.body.copyWith(fontWeight: FontWeight.w600),
              ),
              Text(viewer.summary, style: context.smallText),
            ],
          ),
        ),
    ],
  );
}

class _VersionTile extends StatelessWidget {
  const _VersionTile({
    required this.entry,
    required this.open,
    required this.detail,
    required this.onTap,
  });

  final ChangeEntry entry;
  final bool open;
  final Future<VersionDetail>? detail;
  final VoidCallback onTap;

  @override
  Widget build(BuildContext context) => Container(
    decoration: BoxDecoration(
      color: context.colors.surface,
      borderRadius: BorderRadius.circular(14),
      border: Border.all(
        color: open ? context.colors.teal : context.colors.border,
      ),
    ),
    child: Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        InkWell(
          borderRadius: BorderRadius.circular(14),
          onTap: onTap,
          child: Padding(
            padding: const EdgeInsets.all(14),
            child: Row(
              children: [
                Expanded(
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      Text(
                        'Version ${entry.version} · ${changeOpLabels[entry.op] ?? entry.op}',
                        style: AppText.h3,
                      ),
                      const SizedBox(height: 2),
                      Text(entry.byline, style: context.smallText),
                      if (entry.fieldsLabel case final fields?) ...[
                        const SizedBox(height: 4),
                        Text(fields, style: AppText.body),
                      ],
                    ],
                  ),
                ),
                Icon(open ? Icons.expand_less : Icons.expand_more),
              ],
            ),
          ),
        ),
        if (open && detail != null)
          Padding(
            padding: const EdgeInsets.fromLTRB(14, 0, 14, 14),
            child: _Differences(detail!),
          ),
      ],
    ),
  );
}

class _Differences extends StatelessWidget {
  const _Differences(this.detail);
  final Future<VersionDetail> detail;

  @override
  Widget build(BuildContext context) => FutureBuilder<VersionDetail>(
    future: detail,
    builder: (context, snapshot) {
      if (snapshot.hasError) {
        return Text(
          'Die Änderungen konnten nicht geladen werden.',
          style: context.smallText.copyWith(color: context.colors.rose),
        );
      }
      final data = snapshot.data;
      if (data == null) return const SoftProgress.loading();
      final differences = data.differences;
      if (differences.isEmpty) {
        return Text('Keine Feldänderungen.', style: context.smallText);
      }
      return Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          const Divider(height: 1),
          for (final difference in differences) _DifferenceRow(difference),
        ],
      );
    },
  );
}

/// One changed field: its name, then the value before and the value after
/// side by side, so it reads the same on a phone and on a desktop.
class _DifferenceRow extends StatelessWidget {
  const _DifferenceRow(this.difference);
  final FieldDifference difference;

  @override
  Widget build(BuildContext context) {
    Widget value(String caption, Object? value) => Expanded(
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Text(caption, style: context.smallText),
          Text(formatChangeValue(difference.field, value), style: AppText.body),
        ],
      ),
    );
    return Padding(
      padding: const EdgeInsets.symmetric(vertical: 8),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Text(
            difference.label,
            style: AppText.body.copyWith(fontWeight: FontWeight.w600),
          ),
          const SizedBox(height: 2),
          Row(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              value('Vorher', difference.before),
              const SizedBox(width: 12),
              value('Nachher', difference.after),
            ],
          ),
        ],
      ),
    );
  }
}
