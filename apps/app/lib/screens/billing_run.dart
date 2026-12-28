import 'package:material_ui/material_ui.dart';

import '../api_client.dart';
import '../app_state.dart';
import '../billing_run_model.dart';
import '../buttons.dart';
import '../filter_bar.dart';
import '../models.dart';
import '../theme.dart';
import '../widgets.dart';

/// Bills a whole month: the clients with billable visits by payer, with what
/// would stop their invoices, a run that generates and issues them, and the
/// bundle per payer for print or upload.
class BillingRunPage extends StatefulWidget {
  const BillingRunPage({super.key, this.state, this.initialMonth});

  /// Defaults to the global app state.
  final AppState? state;

  /// Defaults to the previous month, the one usually billed.
  final DateTime? initialMonth;

  @override
  State<BillingRunPage> createState() => _BillingRunPageState();
}

class _BillingRunPageState extends State<BillingRunPage> {
  late final AppState _app = widget.state ?? appState;
  late DateTime _month = widget.initialMonth ?? _previousMonth();
  BillingRunPreview? _preview;
  Object? _error;
  int _loads = 0;
  final _selected = <String>{};
  BillingRunResult? _result;
  bool _running = false;

  static DateTime _previousMonth() {
    final now = DateTime.now();
    return DateTime(now.year, now.month - 1);
  }

  @override
  void initState() {
    super.initState();
    _load();
  }

  /// Loads the preview; an answer overtaken by a later month is dropped.
  Future<void> _load() async {
    final load = ++_loads;
    setState(() {
      _preview = null;
      _error = null;
    });
    try {
      final preview = await _app.billingRunPreview(_month);
      if (!mounted || load != _loads) return;
      setState(() {
        _preview = preview;
        _selected
          ..clear()
          ..addAll([
            for (final g in preview.groups)
              for (final c in g.clients)
                if (c.blockers.isEmpty) c.clientId,
          ]);
      });
    } on ApiError catch (error) {
      if (mounted && load == _loads) setState(() => _error = error);
    }
  }

  void _setMonth(DateTime month) {
    _month = month;
    _result = null;
    _load();
  }

  Future<void> _run() async {
    final ids = [
      for (final g in _preview?.groups ?? const <BillingRunGroup>[])
        for (final c in g.clients)
          if (_selected.contains(c.clientId)) c.clientId,
    ];
    final confirmed = await confirmAction(
      context,
      title: 'Monat abrechnen',
      message:
          'Für ${ids.length} Kunden werden Rechnungen für '
          '${monthDe(_month)} erzeugt und ausgestellt, soweit '
          'nichts dagegen spricht. Die übrigen bleiben als Entwurf.',
      confirmLabel: 'Ausstellen',
    );
    if (!confirmed || !mounted) return;
    setState(() => _running = true);
    await runApiAction(context, () async {
      final result = await _app.runBilling(_month, ids);
      if (mounted) setState(() => _result = result);
    });
    if (!mounted) return;
    setState(() => _running = false);
    await _load();
  }

  Future<void> _download(String payerKey, {required bool zip}) => runApiAction(
    context,
    () => _app.downloadBillingBundle(_month, payerKey, zip: zip),
  );

  @override
  Widget build(BuildContext context) {
    final groups = _preview?.groups;
    return SingleChildScrollView(
      padding: context.pagePadding,
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          PageHeader(
            title: 'Monatsabrechnung',
            subtitle: 'Alle Kunden eines Monats je Kostenträger abrechnen',
            actions: [
              MonthStepper(month: _month, onChanged: _setMonth),
              if (_app.canRunBilling)
                AppButton.primary(
                  onPressed: _selected.isEmpty ? null : _run,
                  icon: Icons.play_arrow,
                  label: 'Abrechnung starten (${_selected.length})',
                  busy: _running,
                ),
            ],
          ),
          const SizedBox(height: 18),
          if (_result case final result?) ...[
            _ResultCard(result: result),
            const SizedBox(height: 18),
          ],
          if (_error case final error?)
            LoadError(
              title: 'Die Vorschau konnte nicht geladen werden.',
              error: error,
              onRetry: _load,
            )
          else if (groups == null)
            const LoadingState()
          else if (groups.isEmpty)
            const EmptyState(
              icon: Icons.task_alt,
              title: 'Nichts offen',
              message: 'In diesem Monat gibt es keine offenen abrechenbaren Einsätze.',
            )
          else
            for (final g in groups) ...[
              _GroupCard(
                group: g,
                selected: _selected,
                onToggle: _running
                    ? null
                    : (id, on) => setState(
                        () => on ? _selected.add(id) : _selected.remove(id),
                      ),
              ),
              const SizedBox(height: 14),
            ],
          const SizedBox(height: 4),
          if (_preview case final preview?) ...[
            _SignedProofsCard(
              preview: preview,
              onDownload: () => runApiAction(
                context,
                () => _app.downloadSignedProofs(_month),
              ),
            ),
            const SizedBox(height: 14),
          ],
          _BundleCard(
            payers: _bundlePayers(groups ?? const []),
            onDownload: _download,
          ),
        ],
      ),
    );
  }

  /// The payers of the preview and all active payers, then the self-payers.
  List<(String, String)> _bundlePayers(List<BillingRunGroup> groups) {
    final named = <String, String>{
      for (final g in groups)
        if (g.payerKey != 'private') g.payerKey: g.payerName,
      for (final p in _app.payers)
        if (p.active) p.id: p.name,
    };
    final sorted = named.entries.toList()
      ..sort((a, b) => a.value.toLowerCase().compareTo(b.value.toLowerCase()));
    return [
      for (final e in sorted) (e.key, e.value),
      ('private', 'Selbstzahler'),
    ];
  }
}

class _GroupCard extends StatelessWidget {
  const _GroupCard({
    required this.group,
    required this.selected,
    required this.onToggle,
  });

  final BillingRunGroup group;
  final Set<String> selected;
  final void Function(String clientId, bool on)? onToggle;

  @override
  Widget build(BuildContext context) => SectionCard(
    title: group.payerName,
    subtitle:
        '${kunden(group.clients.length)} · ${euro(group.totalCents, precise: true)}',
    padding: const EdgeInsets.fromLTRB(8, 4, 12, 8),
    child: Column(
      children: [
        for (final c in group.clients)
          _ClientRow(
            client: c,
            selected: selected.contains(c.clientId),
            onToggle: onToggle,
          ),
      ],
    ),
  );
}

class _ClientRow extends StatelessWidget {
  const _ClientRow({
    required this.client,
    required this.selected,
    required this.onToggle,
  });

  final BillingRunClient client;
  final bool selected;
  final void Function(String clientId, bool on)? onToggle;

  @override
  Widget build(BuildContext context) => Padding(
    padding: const EdgeInsets.symmetric(vertical: 4),
    child: Row(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Tooltip(
          message: '${client.clientName} abrechnen',
          child: Checkbox(
            value: selected,
            onChanged: onToggle == null
                ? null
                : (on) => onToggle!(client.clientId, on ?? false),
          ),
        ),
        Expanded(
          child: Padding(
            padding: const EdgeInsets.only(top: 12),
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Wrap(
                  spacing: 8,
                  children: [
                    Text(client.clientName, style: AppText.h3),
                    Text(
                      '${einsaetze(client.visitCount)} · ${euro(client.totalCents, precise: true)}',
                      style: context.smallText,
                    ),
                  ],
                ),
                for (final b in client.blockers)
                  Padding(
                    padding: const EdgeInsets.only(top: 4),
                    child: Text(
                      b.message,
                      style: context.smallText.copyWith(
                        color: context.colors.rose,
                      ),
                    ),
                  ),
              ],
            ),
          ),
        ),
      ],
    ),
  );
}

class _ResultCard extends StatelessWidget {
  const _ResultCard({required this.result});

  final BillingRunResult result;

  @override
  Widget build(BuildContext context) {
    final labels = {
      'issued': ('Ausgestellt', context.colors.green),
      'draft': ('Entwurf', context.colors.amber),
      'failed': ('Fehlgeschlagen', context.colors.rose),
    };
    return _card(context, labels);
  }

  Widget _card(BuildContext context, Map<String, (String, Color)> labels) =>
      SectionCard(
        title: 'Ergebnis des Laufs',
        subtitle:
            '${result.issued} ausgestellt · '
            '${result.drafts} ${result.drafts == 1 ? 'Entwurf' : 'Entwürfe'} · '
            '${result.failed} fehlgeschlagen',
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            for (final item in result.items)
              Padding(
                padding: const EdgeInsets.symmetric(vertical: 4),
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Wrap(
                      spacing: 8,
                      crossAxisAlignment: WrapCrossAlignment.center,
                      children: [
                        Text(item.clientName, style: AppText.h3),
                        if (labels[item.outcome] ??
                                (item.outcome, context.colors.muted)
                            case (final label, final color))
                          StatusChip(label, color),
                        if (item.number.isNotEmpty)
                          Text(item.number, style: context.smallText),
                      ],
                    ),
                    if (item.message.isNotEmpty)
                      Text(item.message, style: context.smallText),
                  ],
                ),
              ),
          ],
        ),
      );
}

/// The month's digitally signed service proofs as one PDF, saying first who is
/// missing from it.
class _SignedProofsCard extends StatelessWidget {
  const _SignedProofsCard({required this.preview, required this.onDownload});

  final BillingRunPreview preview;
  final VoidCallback onDownload;

  @override
  Widget build(BuildContext context) {
    final missing = preview.unsignedProofs;
    return SectionCard(
      title: 'Unterschriebene Leistungsnachweise',
      subtitle:
          'Alle digital unterschriebenen Nachweise des Monats in einem PDF, '
          'über alle Kostenträger und auch vor dem Ausstellen der Rechnungen',
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Text(
            '${kunden(preview.signedProofs)} mit digitaler Unterschrift',
            style: AppText.body,
          ),
          if (missing > 0)
            Text(
              '${kunden(missing)} ohne digitale Unterschrift '
              '${missing == 1 ? 'fehlt' : 'fehlen'} im PDF',
              style: AppText.body.copyWith(color: context.colors.rose),
            ),
          const SizedBox(height: 8),
          AppButton.secondary(
            label: 'Unterschriebene Leistungsnachweise (PDF)',
            icon: Icons.picture_as_pdf_outlined,
            onPressed: preview.signedProofs == 0 ? null : onDownload,
          ),
        ],
      ),
    );
  }
}

class _BundleCard extends StatelessWidget {
  const _BundleCard({required this.payers, required this.onDownload});

  final List<(String, String)> payers;
  final Future<void> Function(String payerKey, {required bool zip}) onDownload;

  @override
  Widget build(BuildContext context) => SectionCard(
    title: 'Pakete herunterladen',
    subtitle:
        'Deckblatt, Rechnungen, Leistungsnachweise und Abtretungserklärungen '
        'der ausgestellten Rechnungen des Monats',
    padding: const EdgeInsets.fromLTRB(16, 8, 8, 8),
    child: Column(
      children: [
        for (final (key, name) in payers)
          Row(
            children: [
              Expanded(
                child: Text(
                  name,
                  style: AppText.body,
                  overflow: TextOverflow.ellipsis,
                ),
              ),
              AppIconButton(
                tooltip: 'PDF von $name',
                size: ButtonSize.small,
                onPressed: () => onDownload(key, zip: false),
                icon: Icons.picture_as_pdf_outlined,
              ),
              AppIconButton(
                tooltip: 'ZIP von $name',
                size: ButtonSize.small,
                onPressed: () => onDownload(key, zip: true),
                icon: Icons.folder_zip_outlined,
              ),
            ],
          ),
      ],
    ),
  );
}
