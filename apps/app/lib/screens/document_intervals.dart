import 'package:flutter/material.dart';

import '../app_state.dart';
import '../employee_document_model.dart';
import '../theme.dart';
import '../widgets.dart';
import '../form_dialog.dart';

/// The review interval per kind of employee document, in months. Without an
/// own setting the default applies: 24 months for licence, police certificate
/// and first aid, none for the rest. Whoever may manage the tenant edits them.
class DocumentIntervalsCard extends StatefulWidget {
  const DocumentIntervalsCard({super.key, this.state});

  /// Defaults to the global app state.
  final AppState? state;

  @override
  State<DocumentIntervalsCard> createState() => _DocumentIntervalsCardState();
}

class _DocumentIntervalsCardState extends State<DocumentIntervalsCard> {
  late final AppState _app = widget.state ?? appState;
  late Future<List<DocumentInterval>> _intervals = _app.documentIntervals();

  bool get _canEdit => _app.can('mandant.verwalten');

  Future<void> _edit(DocumentInterval interval) async {
    final saved = await showDialog<bool>(
      context: context,
      builder: (_) => _IntervalDialog(state: _app, interval: interval),
    );
    if (saved == true && mounted) {
      setState(() {
        _intervals = _app.documentIntervals();
      });
    }
  }

  @override
  Widget build(BuildContext context) => SectionCard(
    title: 'Prüfabstände für Dokumente',
    subtitle:
        'Nach diesem Abstand kommt ein Dokument zur Wiedervorlage. Ein '
        'eingetragenes „gültig bis“ geht vor.',
    child: FutureBuilder<List<DocumentInterval>>(
      future: _intervals,
      builder: (context, snapshot) {
        if (snapshot.hasError) {
          return const Text(
            'Die Prüfabstände konnten nicht geladen werden.',
            style: AppText.small,
          );
        }
        final intervals = snapshot.data;
        if (intervals == null) return const SoftProgress.loading();
        return Material(
          type: MaterialType.transparency,
          child: Column(
            children: [
              for (final interval in intervals)
                ListTile(
                  key: Key('interval-${interval.kind}'),
                  contentPadding: EdgeInsets.zero,
                  title: Text(interval.kindLabel),
                  subtitle: Text(
                    interval.custom
                        ? '${interval.label} · eigene Einstellung'
                        : '${interval.label} · Vorgabe',
                  ),
                  trailing: _canEdit
                      ? IconButton(
                          tooltip: 'Prüfabstand ändern',
                          icon: const Icon(
                            Icons.edit_outlined,
                            size: AppIconSize.md,
                          ),
                          onPressed: () => _edit(interval),
                        )
                      : null,
                ),
            ],
          ),
        );
      },
    ),
  );
}

class _IntervalDialog extends StatefulWidget {
  const _IntervalDialog({required this.state, required this.interval});

  final AppState state;
  final DocumentInterval interval;

  @override
  State<_IntervalDialog> createState() => _IntervalDialogState();
}

class _IntervalDialogState extends State<_IntervalDialog>
    with SaveFlow<_IntervalDialog> {
  late final months = TextEditingController(
    text: '${widget.interval.months ?? ''}',
  );
  late bool none = widget.interval.months == null;

  @override
  void dispose() {
    months.dispose();
    super.dispose();
  }

  int? get value => int.tryParse(months.text.trim());

  Future<void> save() => submit(
    {
      if (!none && (value == null || value! < 1 || value! > 120))
        'months': 'Gib ganze Monate von 1 bis 120 an.',
    },
    () => widget.state.setDocumentInterval(
      widget.interval.kind,
      months: none ? null : value,
    ),
  );

  Future<void> reset() => submit(
    const {},
    () => widget.state.setDocumentInterval(widget.interval.kind, reset: true),
  );

  @override
  Widget build(BuildContext context) => FormDialog(
    title: 'Prüfabstand: ${widget.interval.kindLabel}',
    saveLabel: 'Speichern',
    saving: saving,
    onSave: save,
    error: error,
    children: [
      SwitchListTile(
        contentPadding: EdgeInsets.zero,
        title: const Text('Kein Prüfabstand'),
        value: none,
        onChanged: (v) => setState(() => none = v),
      ),
      if (!none)
        textField(
          months,
          'Monate',
          errorText: fieldError('months'),
          keyboard: TextInputType.number,
        ),
      if (widget.interval.custom)
        Align(
          alignment: Alignment.centerLeft,
          child: TextButton(
            onPressed: saving ? null : reset,
            child: Text(
              widget.interval.defaultMonths == null
                  ? 'Auf Vorgabe zurücksetzen (kein Prüfabstand)'
                  : 'Auf Vorgabe zurücksetzen '
                        '(${widget.interval.defaultMonths} Monate)',
            ),
          ),
        ),
    ],
  );
}
