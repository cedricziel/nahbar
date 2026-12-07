import 'package:flutter/material.dart';

import '../api_client.dart';
import '../app_state.dart';
import '../changes_model.dart';
import '../models.dart';
import '../theme.dart';
import '../widgets.dart';
import 'form_dialog.dart';
import '../filter_bar.dart';

/// The tenant's access log for office and pdl: who requested what, newest
/// first, whether or not the request succeeded. It shows the entries the API
/// resolved; it never asks for a name itself.
class AccessLogView extends StatefulWidget {
  const AccessLogView({
    super.key,
    required this.state,
    required this.people,
    this.initialFilter = const AccessFilter(),
  });

  final AccessFilter initialFilter;

  final AppState state;

  /// Person id to name, for the person filter.
  final Map<String, String> people;

  @override
  State<AccessLogView> createState() => _AccessLogViewState();
}

class _AccessLogViewState extends State<AccessLogView> {
  late var _filter = widget.initialFilter;
  final _items = <AccessEntry>[];
  String? _next;
  var _loading = true;
  var _loadingMore = false;
  ApiError? _error;

  /// Counts filter changes, so a slow answer to an old filter is dropped.
  var _generation = 0;

  @override
  void initState() {
    super.initState();
    _load();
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
    AccessFeed? feed;
    ApiError? error;
    try {
      feed = await widget.state.getAccess(_filter, cursor: cursor);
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

  void _filterBy(AccessFilter filter) {
    _filter = filter;
    _load();
  }

  @override
  Widget build(BuildContext context) => Column(
    crossAxisAlignment: CrossAxisAlignment.stretch,
    children: [
      _AccessFilters(
        filter: _filter,
        people: widget.people,
        onChanged: _filterBy,
      ),
      const SizedBox(height: 16),
      ..._body(),
    ],
  );

  List<Widget> _body() {
    if (_loading) return const [LinearProgressIndicator()];
    if (_error case final error?) {
      return [
        LoadError(
          title: 'Das Zugriffsprotokoll konnte nicht geladen werden.',
          error: error,
          onRetry: _load,
        ),
      ];
    }
    if (_items.isEmpty) {
      return [
        EmptyState(
          icon: Icons.visibility_outlined,
          title: 'Keine Zugriffe',
          message: _filter.isEmpty
              ? 'Sobald jemand etwas aufruft, erscheint es hier.'
              : 'Mit diesen Filtern gibt es keine Zugriffe.',
        ),
      ];
    }
    return [
      for (final entry in _items) ...[
        _AccessCard(entry),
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

class _AccessFilters extends StatefulWidget {
  const _AccessFilters({
    required this.filter,
    required this.people,
    required this.onChanged,
  });

  final AccessFilter filter;
  final Map<String, String> people;
  final ValueChanged<AccessFilter> onChanged;

  @override
  State<_AccessFilters> createState() => _AccessFiltersState();
}

class _AccessFiltersState extends State<_AccessFilters> {
  late final _route = TextEditingController(text: widget.filter.route);
  late final _entityId = TextEditingController(text: widget.filter.entityId);
  String? _entityIdProblem;

  @override
  void dispose() {
    _route.dispose();
    _entityId.dispose();
    super.dispose();
  }

  void _applyRoute(String text) =>
      widget.onChanged(widget.filter.copyWith(route: text.trim()));

  void _applyEntityId(String text) {
    final id = text.trim();
    if (id.isNotEmpty && !isUuid(id)) {
      setState(
        () => _entityIdProblem = 'Bitte eine Datensatz-ID wie 1111… eingeben.',
      );
      return;
    }
    setState(() => _entityIdProblem = null);
    widget.onChanged(widget.filter.copyWith(entityId: id));
  }

  void _reset() {
    _route.clear();
    _entityId.clear();
    setState(() => _entityIdProblem = null);
    widget.onChanged(const AccessFilter());
  }

  @override
  Widget build(BuildContext context) {
    final filter = widget.filter;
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
    Widget text(
      String label,
      TextEditingController controller,
      ValueChanged<String> apply, {
      String? error,
    }) => SizedBox(
      width: 220,
      child: TextField(
        controller: controller,
        decoration: InputDecoration(
          labelText: label,
          errorText: error,
          isDense: true,
          border: OutlineInputBorder(borderRadius: BorderRadius.circular(10)),
        ),
        textInputAction: TextInputAction.done,
        onSubmitted: apply,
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
          (day) => widget.onChanged(filter.copyWith(from: () => day)),
        ),
        date(
          'Bis',
          filter.to,
          (day) => widget.onChanged(filter.copyWith(to: () => day)),
        ),
        FilterSearchSelect(
          label: 'Person',
          value: filter.userId,
          options: widget.people,
          onChanged: (value) =>
              widget.onChanged(filter.copyWith(userId: value)),
        ),
        FilterSearchSelect(
          label: 'Status',
          value: filter.status,
          options: accessStatusLabels,
          onChanged: (value) =>
              widget.onChanged(filter.copyWith(status: value)),
        ),
        text('Route', _route, _applyRoute),
        text(
          'Datensatz-ID',
          _entityId,
          _applyEntityId,
          error: _entityIdProblem,
        ),
        if (!filter.isEmpty || _entityIdProblem != null)
          TextButton(
            onPressed: _reset,
            child: const Text('Filter zurücksetzen'),
          ),
      ],
    );
  }
}

class _AccessCard extends StatelessWidget {
  const _AccessCard(this.entry);
  final AccessEntry entry;

  @override
  Widget build(BuildContext context) {
    final details = [
      channelLabel(entry.channel),
      dateTimeDe(entry.at),
      ?entry.recordsLabel,
      if (entry.tool case final tool?) 'Werkzeug $tool',
      ?entry.clientIp,
    ].join(' · ');
    return EntryCard(
      children: [
        Row(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Expanded(
              child: Text(
                entry.roleLabel.isEmpty
                    ? entry.who
                    : '${entry.who} · ${entry.roleLabel}',
                style: AppText.h3,
              ),
            ),
            const SizedBox(width: 8),
            Text(
              '${entry.status}',
              style: AppText.body.copyWith(
                fontWeight: FontWeight.w700,
                color: entry.failed ? NahbarColors.rose : NahbarColors.ink,
              ),
            ),
          ],
        ),
        const SizedBox(height: 2),
        Text(entry.request, style: AppText.body),
        const SizedBox(height: 2),
        Text(details, style: AppText.small),
      ],
    );
  }
}
