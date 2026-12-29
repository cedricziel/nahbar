import 'package:go_router/go_router.dart';
import 'package:material_ui/material_ui.dart';

import '../api_client.dart';
import '../app_state.dart';
import '../buttons.dart';
import '../models.dart';
import '../theme.dart';
import '../widgets.dart';

/// Opens the privacy search of the chat for [term]. The term travels beside
/// the route, so a name stays out of the address bar.
void _openChatSearch(
  BuildContext context,
  String name,
  ValueChanged<String>? onSearchChat,
) {
  // The last name finds more than the full name does, unless it is shorter
  // than a search may be.
  final last = name.trim().split(RegExp(r'\s+')).last;
  final term = last.length < 3 ? name.trim() : last;
  if (onSearchChat != null) return onSearchChat(term);
  GoRouter.of(context).go('/settings/privacy', extra: term);
}

enum _ExportChoice { download, searchChat }

/// Downloads the data access export of a person. Before that it says what the
/// chat holds: an employee's messages can name third parties, and what was
/// written about a client is only found by searching.
Future<void> exportPersonalData(
  BuildContext context, {
  required PersonKind kind,
  required String id,
  required String name,
  AppState? state,
  ValueChanged<String>? onSearchChat,
}) async {
  final app = state ?? appState;
  final client = kind == PersonKind.client;
  final choice = await showDialog<_ExportChoice>(
    context: context,
    builder: (dialog) => AlertDialog(
      title: const Text('Datenauskunft'),
      content: SizedBox(
        width: 460,
        child: Text(
          client
              ? 'Nachrichten im Chat sind nicht mit Kundinnen und Kunden '
                    'verknüpft und stehen nicht in der Auskunft. Durchsuche '
                    'den Chat nach dem Namen.'
              : 'Die Auskunft enthält die Chatnachrichten der Person. Sie '
                    'können Angaben über Dritte enthalten. Prüfe sie, bevor '
                    'du die Auskunft herausgibst.',
        ),
      ),
      actions: [
        AppButton.tertiary(
          onPressed: () => Navigator.pop(dialog),
          label: 'Abbrechen',
        ),
        if (client && app.can('datenschutz.verwalten'))
          AppButton.secondary(
            onPressed: () => Navigator.pop(dialog, _ExportChoice.searchChat),
            label: 'Chat durchsuchen',
          ),
        AppButton.primary(
          onPressed: () => Navigator.pop(dialog, _ExportChoice.download),
          label: 'Herunterladen',
        ),
      ],
    ),
  );
  if (!context.mounted) return;
  switch (choice) {
    case _ExportChoice.download:
      await runApiAction(context, () => app.downloadPersonalData(kind, id));
    case _ExportChoice.searchChat:
      _openChatSearch(context, name, onSearchChat);
    case null:
  }
}

/// Shows what erasing the person would do and runs it once the user typed
/// the full name. Returns true when the person was deleted or archived.
Future<bool> showErasureDialog(
  BuildContext context, {
  required PersonKind kind,
  required String id,
  AppState? state,
}) async =>
    await showDialog<bool>(
      context: context,
      builder: (_) => ErasureDialog(kind: kind, id: id, state: state),
    ) ??
    false;

class ErasureDialog extends StatefulWidget {
  const ErasureDialog({
    super.key,
    required this.kind,
    required this.id,
    this.state,
    this.onSearchChat,
  });

  final PersonKind kind;
  final String id;

  /// Defaults to the global app state.
  final AppState? state;

  /// Replaces the way to the chat search, for tests.
  final ValueChanged<String>? onSearchChat;

  @override
  State<ErasureDialog> createState() => _ErasureDialogState();
}

class _ErasureDialogState extends State<ErasureDialog> {
  late final AppState _app = widget.state ?? appState;
  late final Future<ErasurePlan> _plan = _app.erasurePlan(
    widget.kind,
    widget.id,
  );
  final _confirm = TextEditingController();
  bool _busy = false;

  @override
  void initState() {
    super.initState();
    _confirm.addListener(() => setState(() {}));
  }

  @override
  void dispose() {
    _confirm.dispose();
    super.dispose();
  }

  void _searchChat(String name) {
    // The dialog's context is gone once it closed, the navigator's is not.
    final navigator = Navigator.of(context);
    final outside = navigator.context;
    if (navigator.canPop()) navigator.pop(false);
    _openChatSearch(outside, name, widget.onSearchChat);
  }

  Future<void> _run() async {
    setState(() => _busy = true);
    final done = await runApiAction(
      context,
      () => _app.erase(widget.kind, widget.id, _confirm.text),
    );
    if (!mounted) return;
    if (done) {
      Navigator.pop(context, true);
    } else {
      setState(() => _busy = false);
    }
  }

  @override
  Widget build(BuildContext context) {
    return FutureBuilder<ErasurePlan>(
      future: _plan,
      builder: (context, snapshot) {
        final plan = snapshot.data;
        final title = plan == null
            ? 'Daten löschen'
            : plan.archive
            ? '${widget.kind.label} archivieren'
            : '${widget.kind.label} endgültig löschen';
        return AlertDialog(
          title: Text(title),
          content: SizedBox(
            width: 460,
            child: SingleChildScrollView(
              child: switch (snapshot) {
                AsyncSnapshot(hasError: true, :final error) => Text(
                  error is ApiError
                      ? error.message
                      : 'Die Vorschau konnte nicht geladen werden.',
                ),
                _ when plan == null => const SoftProgress.loading(),
                _ => _PlanDetails(
                  plan: plan,
                  confirm: _confirm,
                  enabled: !_busy,
                  onSearchChat:
                      widget.kind == PersonKind.client &&
                          _app.can('datenschutz.verwalten')
                      ? () => _searchChat(plan.name)
                      : null,
                ),
              },
            ),
          ),
          actions: [
            AppButton.tertiary(
              label: 'Abbrechen',
              onPressed: _busy ? null : () => Navigator.pop(context, false),
            ),
            AppButton.primary(
              label: plan?.archive ?? false
                  ? 'Archivieren'
                  : 'Endgültig löschen',
              onPressed:
                  plan != null &&
                      plan.blockers.isEmpty &&
                      confirmsName(_confirm.text, plan.name)
                  ? _run
                  : null,
              tone: ButtonTone.destructive,
              busy: _busy,
            ),
          ],
        );
      },
    );
  }
}

class _PlanDetails extends StatelessWidget {
  const _PlanDetails({
    required this.plan,
    required this.confirm,
    required this.enabled,
    required this.onSearchChat,
  });

  final ErasurePlan plan;
  final VoidCallback? onSearchChat;
  final TextEditingController confirm;
  final bool enabled;

  @override
  Widget build(BuildContext context) {
    final care = plan.careRecordsUntil;
    final billing = plan.billingRecordsUntil;
    return Column(
      mainAxisSize: MainAxisSize.min,
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        if (plan.archive) ...[
          Text(
            'Für ${plan.name} gibt es Belege, die aufbewahrt werden müssen. '
            'Telefon, E-Mail, Notizen und Kontakte werden sofort gelöscht, '
            'der Zugang wird gesperrt. Der Datensatz verschwindet aus Listen '
            'und Planung und ist nur noch lesbar. Rechnungen bleiben unverändert.',
          ),
          const SizedBox(height: 10),
          if (care != null)
            InfoRow(
              label: 'Pflegedokumentation bis',
              value: dateDe(care),
              icon: Icons.notes_outlined,
            ),
          if (billing != null)
            InfoRow(
              label: 'Abrechnungsunterlagen bis',
              value: dateDe(billing),
              icon: Icons.receipt_long_outlined,
            ),
          Text(
            'Nach Ablauf aller Fristen wird der Datensatz automatisch '
            'anonymisiert.',
            style: context.smallText,
          ),
        ] else
          Text(
            'Für ${plan.name} gibt es keine Rechnungen und keine '
            'dokumentierte Arbeit. Der Datensatz wird mit allen Daten '
            'endgültig gelöscht, der Zugang gesperrt.',
          ),
        if (onSearchChat != null) ...[
          const SizedBox(height: 10),
          WarningNotice(
            'Nachrichten im Chat, die den Namen nennen, werden nicht '
            'mitgelöscht. Durchsuche den Chat vorher.',
            tone: NoticeTone.info,
            action: AppButton.secondary(
              onPressed: onSearchChat,
              label: 'Chat durchsuchen',
              size: ButtonSize.small,
            ),
          ),
        ],
        for (final text in plan.blockerTexts) ...[
          const SizedBox(height: 10),
          WarningNotice(text),
        ],
        if (plan.blockers.isEmpty) ...[
          const SizedBox(height: 14),
          Text(
            'Das lässt sich nicht rückgängig machen. Gib zur Bestätigung den '
            'vollständigen Namen ein: ${plan.name}',
            style: const TextStyle(fontWeight: FontWeight.w600),
          ),
          const SizedBox(height: 8),
          TextField(
            key: const ValueKey('erasure-confirm'),
            controller: confirm,
            enabled: enabled,
            autocorrect: false,
            decoration: const InputDecoration(labelText: 'Vollständiger Name'),
          ),
        ],
      ],
    );
  }
}

/// Lists the archived records of [kind] with their data access export.
Future<void> showArchiveDialog(
  BuildContext context,
  PersonKind kind, {
  AppState? state,
}) => showDialog<void>(
  context: context,
  builder: (_) => ArchiveDialog(kind: kind, state: state),
);

class ArchiveDialog extends StatelessWidget {
  const ArchiveDialog({super.key, required this.kind, this.state});

  final PersonKind kind;
  final AppState? state;

  @override
  Widget build(BuildContext context) {
    final app = state ?? appState;
    final Future<List<({String id, String name})>> archived = switch (kind) {
      PersonKind.client => app.archivedClients().then(
        (items) => [for (final c in items) (id: c.id, name: c.name)],
      ),
      PersonKind.employee => app.archivedEmployees().then(
        (items) => [for (final e in items) (id: e.id, name: e.name)],
      ),
    };
    return AlertDialog(
      title: const Text('Archiv'),
      content: SizedBox(
        width: 460,
        child: FutureBuilder(
          future: archived,
          builder: (context, snapshot) {
            if (snapshot.hasError) {
              return const Text('Das Archiv konnte nicht geladen werden.');
            }
            final items = snapshot.data;
            if (items == null) return const SoftProgress.loading();
            if (items.isEmpty) {
              return const Text('Keine archivierten Datensätze.');
            }
            return Material(
              type: MaterialType.transparency,
              child: ListView(
                shrinkWrap: true,
                children: [
                  for (final item in items)
                    ListTile(
                      contentPadding: EdgeInsets.zero,
                      title: Text(
                        item.name,
                        maxLines: 1,
                        overflow: TextOverflow.ellipsis,
                      ),
                      trailing: AppIconButton(
                        tooltip: 'Datenauskunft (ZIP)',
                        icon: Icons.folder_zip_outlined,
                        size: ButtonSize.small,
                        onPressed: () => exportPersonalData(
                          context,
                          kind: kind,
                          id: item.id,
                          name: item.name,
                          state: app,
                        ),
                      ),
                    ),
                ],
              ),
            );
          },
        ),
      ),
      actions: [
        AppButton.tertiary(
          onPressed: () => Navigator.pop(context),
          label: 'Schließen',
        ),
      ],
    );
  }
}

/// The tenant's retention periods. Office staff edit them; billing records
/// are kept at least eight years (§ 147 AO, § 257 HGB).
class RetentionCard extends StatefulWidget {
  const RetentionCard({super.key, this.state});

  /// Defaults to the global app state.
  final AppState? state;

  @override
  State<RetentionCard> createState() => _RetentionCardState();
}

class _RetentionCardState extends State<RetentionCard> {
  late final AppState _app = widget.state ?? appState;
  final _care = TextEditingController();
  final _billing = TextEditingController();
  RetentionPeriods? _shown;
  String? _careError, _billingError, _failure;
  bool _saving = false, _saved = false;

  bool get _canEdit => !_app.connected || _app.can('mandant.verwalten');

  @override
  void initState() {
    super.initState();
    _app.addListener(_sync);
    _sync();
  }

  @override
  void dispose() {
    _app.removeListener(_sync);
    _care.dispose();
    _billing.dispose();
    super.dispose();
  }

  void _sync() {
    final periods = _app.retention;
    if (periods == _shown) return;
    _shown = periods;
    _care.text = '${periods.careYears}';
    _billing.text = '${periods.billingYears}';
  }

  int? _years(TextEditingController c, int min) {
    final years = int.tryParse(c.text.trim());
    return years == null || years < min || years > 30 ? null : years;
  }

  Future<void> _save() async {
    final care = _years(_care, 1), billing = _years(_billing, 8);
    setState(() {
      _saved = false;
      _failure = null;
      _careError = care == null ? 'Bitte 1 bis 30 Jahre angeben.' : null;
      _billingError = billing == null
          ? 'Mindestens 8, höchstens 30 Jahre.'
          : null;
    });
    if (care == null || billing == null) return;
    setState(() => _saving = true);
    try {
      await _app.setRetentionPeriods((careYears: care, billingYears: billing));
      if (mounted) setState(() => _saved = true);
    } on ApiError catch (error) {
      if (mounted) setState(() => _failure = error.message);
    } finally {
      if (mounted) setState(() => _saving = false);
    }
  }

  @override
  Widget build(BuildContext context) {
    return SectionCard(
      title: 'Aufbewahrungsfristen',
      subtitle:
          'Jahre ab Ende des Jahres des letzten Belegs. Danach löscht oder '
          'anonymisiert Nahbar archivierte Kunden und Mitarbeitende.',
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          TextField(
            key: const ValueKey('retention-care'),
            controller: _care,
            enabled: _canEdit && !_saving,
            keyboardType: TextInputType.number,
            decoration: InputDecoration(
              labelText: 'Pflegedokumentation',
              helperText: 'Notizen, Unterschriften, Fotos, Sprachmemos',
              suffixText: 'Jahre',
              errorText: _careError,
            ),
          ),
          const SizedBox(height: 10),
          TextField(
            key: const ValueKey('retention-billing'),
            controller: _billing,
            enabled: _canEdit && !_saving,
            keyboardType: TextInputType.number,
            decoration: InputDecoration(
              labelText: 'Abrechnungsunterlagen',
              helperText: '§ 147 AO, § 257 HGB',
              suffixText: 'Jahre',
              errorText: _billingError,
            ),
          ),
          if (_failure != null) ...[
            const SizedBox(height: 10),
            WarningNotice(_failure!),
          ],
          if (_canEdit) ...[
            const SizedBox(height: 14),
            Row(
              children: [
                AppButton.primary(
                  onPressed: _save,
                  label: 'Speichern',
                  busy: _saving,
                ),
                if (_saved) ...[
                  const SizedBox(width: 12),
                  Flexible(
                    child: Text('Gespeichert.', style: context.smallText),
                  ),
                ],
              ],
            ),
          ],
        ],
      ),
    );
  }
}

/// Menu entries for the data subject requests on a detail page.
const personDataMenuItems = [
  PopupMenuItem(value: 'export', child: Text('Datenauskunft (ZIP)')),
  PopupMenuItem(value: 'erase', child: Text('Löschen / Archivieren')),
];

/// Runs a [personDataMenuItems] entry. After an erasure the record is gone
/// from the lists, so [backToList] leaves the detail page.
Future<void> runPersonDataAction(
  BuildContext context,
  String action, {
  required PersonKind kind,
  required String id,
  required String name,
  required void Function() backToList,
}) async {
  switch (action) {
    case 'export':
      await exportPersonalData(context, kind: kind, id: id, name: name);
    case 'erase':
      if (await showErasureDialog(context, kind: kind, id: id) &&
          context.mounted) {
        showNotice(
          context,
          '${kind.label} gelöscht bzw. archiviert.',
          kind: NoticeKind.success,
        );
        backToList();
      }
  }
}
