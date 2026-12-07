import 'package:flutter/material.dart';
import 'package:go_router/go_router.dart';

import '../api_client.dart';
import '../app_state.dart';
import '../changes_model.dart';
import '../filter_bar.dart';
import '../models.dart';
import '../theme.dart';
import '../widgets.dart';
import 'access_log.dart';
import 'form_dialog.dart';

/// The tenant's change log for office and pdl: business events with the data
/// changes of their transaction under them, newest first. A second view lists
/// the requests that were made, whether or not they changed anything.
class ChangeLogPage extends StatefulWidget {
  const ChangeLogPage({
    super.key,
    this.state,
    this.accessFilter,
    this.onViewChanged,
  });

  static const path = '/settings/changes';
  static const accessPath = '$path/access';

  final AccessFilter? accessFilter;
  final ValueChanged<bool>? onViewChanged;

  /// Defaults to the global app state.
  final AppState? state;

  @override
  State<ChangeLogPage> createState() => _ChangeLogPageState();
}

class _ChangeLogPageState extends State<ChangeLogPage> {
  late final AppState _app = widget.state ?? appState;
  var _filter = const ChangeFilter();
  final _items = <ChangeLogItem>[];
  String? _next;
  var _loading = true;
  var _loadingMore = false;
  ApiError? _error;
  var _people = const <String, String>{};
  late var _wantsAccess = widget.accessFilter != null;

  /// The access view needs the permission, which a session can lose while the
  /// page is open.
  bool get _showAccess => _wantsAccess && _app.canViewChangeLog;

  /// Counts filter changes, so a slow answer to an old filter is dropped.
  var _generation = 0;

  @override
  void initState() {
    super.initState();
    if (!_showAccess) _load();
    _loadPeople();
  }

  Future<void> _loadPeople() async {
    try {
      final users = await _app.getUsers();
      if (!mounted) return;
      setState(() => _people = {for (final user in users) user.id: user.name});
    } on ApiError {
      // The person filter then offers "Alle" only.
    }
  }

  Future<void> _load() {
    final generation = ++_generation;
    setState(() {
      _loading = true;
      _error = null;
      _items.clear();
      _next = null;
    });
    return _fetch(generation, null);
  }

  Future<void> _more() {
    setState(() => _loadingMore = true);
    return _fetch(_generation, _next);
  }

  Future<void> _fetch(int generation, String? cursor) async {
    ChangeFeed? feed;
    ApiError? error;
    try {
      feed = await _app.getChanges(_filter, cursor: cursor);
    } on ApiError catch (caught) {
      error = caught;
    }
    if (!mounted || generation != _generation) return;
    setState(() {
      _loading = false;
      _loadingMore = false;
      _error = error;
      if (feed != null) {
        _items.addAll(feed.items);
        _next = feed.nextCursor;
      }
    });
  }

  void _filterBy(ChangeFilter filter) {
    _filter = filter;
    _load();
  }

  @override
  Widget build(BuildContext context) {
    // The page's parent passes the same child on every rebuild, so the page
    // listens itself: a session that loses the permission must stop showing
    // the access entries at once.
    return ListenableBuilder(listenable: _app, builder: _build);
  }

  Widget _build(BuildContext context, Widget? _) {
    return SingleChildScrollView(
      padding: const EdgeInsets.all(24),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          PageHeader(
            title: 'Änderungsprotokoll',
            subtitle: _showAccess
                ? 'Wer wann was aufgerufen hat – auch abgelehnte Anfragen'
                : 'Wer wann was geändert hat – Vorgänge mit den Datenänderungen darunter',
            actions: [
              TextButton.icon(
                onPressed: () => context.go('/settings'),
                icon: const Icon(Icons.arrow_back, size: 16),
                label: const Text('Einstellungen'),
              ),
            ],
          ),
          const SizedBox(height: 18),
          if (_app.canViewChangeLog) ...[
            _ViewSwitch(
              showAccess: _showAccess,
              onChanged:
                  widget.onViewChanged ??
                  (value) => setState(() => _wantsAccess = value),
            ),
            const SizedBox(height: 16),
          ],
          if (_showAccess)
            AccessLogView(
              state: _app,
              people: _people,
              initialFilter: widget.accessFilter ?? const AccessFilter(),
            )
          else ...[
            _Filters(filter: _filter, people: _people, onChanged: _filterBy),
            const SizedBox(height: 16),
            ..._body(),
          ],
        ],
      ),
    );
  }

  List<Widget> _body() {
    if (_loading) return const [LinearProgressIndicator()];
    if (_error case final error?) {
      return [
        LoadError(
          title: 'Das Änderungsprotokoll konnte nicht geladen werden.',
          error: error,
          onRetry: _load,
        ),
      ];
    }
    if (_items.isEmpty) {
      return [
        EmptyState(
          icon: Icons.history,
          title: 'Keine Einträge',
          message: _filter.isEmpty
              ? 'Sobald etwas geändert wird, erscheint es hier.'
              : 'Mit diesen Filtern gibt es keine Einträge.',
        ),
      ];
    }
    return [
      for (final item in _items) ...[
        switch (item) {
          ChangeEvent() => _EventCard(item),
          ChangeLogStandalone(:final change) => _ChangeCard(change),
        },
        const SizedBox(height: 10),
      ],
      if (_loadingMore)
        const LinearProgressIndicator()
      else if (_next != null)
        Align(
          alignment: Alignment.center,
          child: OutlinedButton(
            onPressed: _more,
            child: const Text('Mehr laden'),
          ),
        ),
    ];
  }
}

/// Switches between what changed and what was requested.
class _ViewSwitch extends StatelessWidget {
  const _ViewSwitch({required this.showAccess, required this.onChanged});

  final bool showAccess;
  final ValueChanged<bool> onChanged;

  @override
  Widget build(BuildContext context) => Align(
    alignment: Alignment.centerLeft,
    child: SegmentedButton<bool>(
      showSelectedIcon: false,
      segments: const [
        ButtonSegment(value: false, label: Text('Änderungen')),
        ButtonSegment(value: true, label: Text('Zugriffe')),
      ],
      selected: {showAccess},
      onSelectionChanged: (selection) => onChanged(selection.single),
    ),
  );
}

class _Filters extends StatelessWidget {
  const _Filters({
    required this.filter,
    required this.people,
    required this.onChanged,
  });

  final ChangeFilter filter;
  final Map<String, String> people;
  final ValueChanged<ChangeFilter> onChanged;

  @override
  Widget build(BuildContext context) {
    Widget date(String label, DateTime? value, ValueChanged<DateTime?> pick) =>
        SizedBox(
          width: 220,
          child: OptionalDateField(
            value: value,
            label: label,
            valueText: dateDe,
            icon: Icons.event_outlined,
            onChanged: pick,
          ),
        );
    return Wrap(
      spacing: 10,
      runSpacing: 10,
      crossAxisAlignment: WrapCrossAlignment.center,
      children: [
        date(
          'Von',
          filter.from,
          (day) => onChanged(filter.copyWith(from: () => day)),
        ),
        date(
          'Bis',
          filter.to,
          (day) => onChanged(filter.copyWith(to: () => day)),
        ),
        FilterSearchSelect(
          label: 'Datensatz',
          value: filter.entity,
          options: changeEntityOptions,
          onChanged: (value) => onChanged(filter.copyWith(entity: value)),
        ),
        FilterSearchSelect(
          label: 'Person',
          value: filter.actorUserId,
          options: people,
          onChanged: (value) => onChanged(filter.copyWith(actorUserId: value)),
        ),
        FilterDropdown(
          label: 'Vorgang',
          value: filter.op,
          options: changeOpLabels,
          onChanged: (value) => onChanged(filter.copyWith(op: value)),
        ),
        FilterDropdown(
          label: 'Kanal',
          value: filter.channel,
          options: changeChannelLabels,
          onChanged: (value) => onChanged(filter.copyWith(channel: value)),
        ),
        if (!filter.isEmpty)
          TextButton(
            onPressed: () => onChanged(const ChangeFilter()),
            child: const Text('Filter zurücksetzen'),
          ),
      ],
    );
  }
}

class _EventCard extends StatelessWidget {
  const _EventCard(this.event);
  final ChangeEvent event;

  @override
  Widget build(BuildContext context) => EntryCard(
    children: [
      Text(event.title, style: AppText.h3),
      const SizedBox(height: 2),
      Text(event.byline, style: AppText.small),
      if (event.reason case final reason?) ...[
        const SizedBox(height: 6),
        Text('Begründung: $reason', style: AppText.body),
      ],
      if (event.changes.isNotEmpty) ...[
        const SizedBox(height: 10),
        Container(
          padding: const EdgeInsets.only(left: 12),
          decoration: const BoxDecoration(
            border: Border(
              left: BorderSide(color: NahbarColors.border, width: 2),
            ),
          ),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              for (final change in event.changes) _NestedChange(change),
              if (event.hiddenChanges > 0)
                Text(
                  '… und ${event.hiddenChanges} weitere Änderungen',
                  style: AppText.small,
                ),
            ],
          ),
        ),
      ],
    ],
  );
}

/// A row change shown under its event.
class _NestedChange extends StatelessWidget {
  const _NestedChange(this.change);
  final ChangeEntry change;

  @override
  Widget build(BuildContext context) => Padding(
    padding: const EdgeInsets.only(bottom: 8),
    child: Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Text(
          change.title,
          style: AppText.body.copyWith(fontWeight: FontWeight.w600),
        ),
        if (change.fieldsLabel case final fields?)
          Text(fields, style: AppText.small),
      ],
    ),
  );
}

/// A data change that belongs to no event.
class _ChangeCard extends StatelessWidget {
  const _ChangeCard(this.change);
  final ChangeEntry change;

  @override
  Widget build(BuildContext context) => EntryCard(
    children: [
      Text(change.title, style: AppText.h3),
      const SizedBox(height: 2),
      Text(change.byline, style: AppText.small),
      if (change.fieldsLabel case final fields?) ...[
        const SizedBox(height: 6),
        Text(fields, style: AppText.body),
      ],
    ],
  );
}
