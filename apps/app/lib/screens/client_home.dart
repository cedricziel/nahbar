import 'package:material_ui/material_ui.dart';

import '../app_state.dart';
import '../assignment_declaration_model.dart';
import '../budget_account_view.dart';
import '../care_proof_model.dart';
import '../models.dart';
import '../sign_out.dart';
import '../buttons.dart';
import '../theme.dart';
import '../widgets.dart';
import 'assignment_declarations.dart';
import 'invoices.dart';
import '../signature_dialog.dart';

List<PopupMenuEntry<void>> _appearanceItems(BuildContext context) => const [
  PopupMenuItem(enabled: false, child: AppearanceSwitch()),
];

/// „Meine Betreuung“: the home of a client login with its visits, the
/// Entlastungsbetrag of this month, the service proofs to sign and its
/// invoices.
class ClientHomePage extends StatelessWidget {
  const ClientHomePage({super.key, this.state});
  final AppState? state;

  @override
  Widget build(BuildContext context) {
    final app = state ?? appState;
    return Scaffold(
      backgroundColor: context.colors.sand,
      appBar: AppBar(
        backgroundColor: context.colors.sidebar,
        foregroundColor: context.colors.onSidebarStrong,
        titleSpacing: 16,
        title: const Text('Meine Betreuung'),
        actions: [
          if (DarkThemeScope.of(context))
            const PopupMenuButton<void>(
              tooltip: 'Darstellung',
              icon: Icon(Icons.brightness_6_outlined),
              itemBuilder: _appearanceItems,
            ),
          AppIconButton(
            tooltip: 'Abmelden',
            icon: Icons.logout,
            tone: ButtonTone.onDark,
            onPressed: () => signOutAndLeave(context, state: app),
          ),
        ],
      ),
      body: ListenableBuilder(
        listenable: app,
        builder: (context, _) {
          final client = app.ownClient;
          if (client == null) {
            return const EmptyState(
              icon: Icons.person_off_outlined,
              title: 'Kein Kunde zugeordnet',
              message: 'Dein Zugang ist noch keinem Kunden zugeordnet. Bitte wende dich an das Büro.',
            );
          }
          final now = DateTime.now();
          final visits = app.ownVisits;
          bool isUpcoming(Visit v) =>
              !v.end.isBefore(now) && v.status != 'completed';
          final upcoming = visits.where(isUpcoming).toList()
            ..sort((a, b) => a.start.compareTo(b.start));
          final past = visits.where((v) => !isUpcoming(v)).toList()
            ..sort((a, b) => b.start.compareTo(a.start));
          return Align(
            alignment: Alignment.topCenter,
            child: ConstrainedBox(
              constraints: const BoxConstraints(maxWidth: 760),
              child: PullToRefresh(
                onRefresh: app.refresh,
                child: ListView(
                  padding: const EdgeInsets.all(16),
                  children: [
                    Text('Hallo ${client.firstName}', style: AppText.h1),
                    const SizedBox(height: 4),
                    Text(app.tenant, style: context.smallText),
                    const SizedBox(height: 16),
                    _Budget(client),
                    const SizedBox(height: 16),
                    _Declarations(app: app, client: client),
                    _Proofs(
                      key: ValueKey(visits.where((v) => v.signature).length),
                      app: app,
                      client: client,
                    ),
                    _VisitList(
                      title: 'Nächste Termine',
                      empty: 'Zurzeit sind keine Termine geplant.',
                      visits: upcoming.take(10).toList(),
                      app: app,
                    ),
                    const SizedBox(height: 16),
                    _VisitList(
                      title: 'Vergangene Termine',
                      empty: 'Noch keine vergangenen Termine.',
                      visits: past.take(10).toList(),
                      app: app,
                    ),
                    const SizedBox(height: 16),
                    _Invoices(app),
                  ],
                ),
              ),
            ),
          );
        },
      ),
    );
  }
}

class _Budget extends StatelessWidget {
  const _Budget(this.client);
  final Client client;

  @override
  Widget build(BuildContext context) => SectionCard(
    title: 'Entlastungsbetrag',
    subtitle: 'Jahreskonto ${client.account.year}',
    child: BudgetAccountView(client),
  );
}

class _VisitList extends StatelessWidget {
  const _VisitList({
    required this.title,
    required this.empty,
    required this.visits,
    required this.app,
  });
  final String title;
  final String empty;
  final List<Visit> visits;
  final AppState app;

  @override
  Widget build(BuildContext context) {
    return SectionCard(
      title: title,
      padding: const EdgeInsets.fromLTRB(20, 8, 20, 12),
      child: visits.isEmpty
          ? Padding(
              padding: const EdgeInsets.symmetric(vertical: 8),
              child: Text(empty, style: context.smallText),
            )
          : Column(children: [for (final v in visits) _VisitRow(v, app)]),
    );
  }
}

class _VisitRow extends StatelessWidget {
  const _VisitRow(this.visit, this.app);
  final Visit visit;
  final AppState app;

  @override
  Widget build(BuildContext context) {
    final carer = visit.employeeName.split(' ').first;
    final cancelled = visit.status == 'cancelled';
    return Container(
      padding: const EdgeInsets.symmetric(vertical: 10),
      decoration: BoxDecoration(
        border: Border(bottom: BorderSide(color: context.colors.border)),
      ),
      child: Row(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          SizedBox(
            width: 92,
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Text(
                  '${weekdayShort(visit.start)}, ${dateShort(visit.start)}',
                  style: context.labelText,
                ),
                Text(
                  '${timeDe(visit.start)}–${timeDe(visit.end)}',
                  style: context.smallText,
                ),
              ],
            ),
          ),
          const SizedBox(width: 10),
          Expanded(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Text(
                  visit.serviceName,
                  style: TextStyle(
                    fontWeight: FontWeight.w600,
                    decoration: cancelled ? TextDecoration.lineThrough : null,
                  ),
                ),
                Text(
                  carer.isEmpty ? 'Betreuungskraft folgt' : 'mit $carer',
                  style: context.smallText,
                ),
                if (visit.status == 'completed')
                  visit.signature
                      ? Padding(
                          padding: EdgeInsets.only(top: 4),
                          child: StatusChip(
                            'Unterschrieben',
                            context.colors.green,
                            soft: context.colors.greenSoft,
                          ),
                        )
                      : AppButton.tertiary(
                          onPressed: () => _signVisit(context, app, visit),
                          label: 'Unterschreiben',
                          size: ButtonSize.large,
                        ),
              ],
            ),
          ),
          if (cancelled) StatusChip('Abgesagt', context.colors.muted),
        ],
      ),
    );
  }
}

Future<void> _signVisit(BuildContext context, AppState app, Visit visit) async {
  final data = await showSignatureDialog(
    context,
    title: 'Einsatz bestätigen',
    message:
        'Mit deiner Unterschrift bestätigst du den Einsatz am '
        '${dateShort(visit.start)}, ${timeDe(visit.start)}–${timeDe(visit.end)}.',
  );
  if (data == null || !context.mounted) return;
  await runApiAction(context, () => app.signOwnVisit(visit, data));
}

/// The client's Abtretungserklärungen: those to sign with their text, the
/// signed ones to download.
class _Declarations extends StatefulWidget {
  const _Declarations({required this.app, required this.client});
  final AppState app;
  final Client client;

  @override
  State<_Declarations> createState() => _DeclarationsState();
}

class _DeclarationsState extends State<_Declarations> {
  late Future<List<AssignmentDeclaration>> _declarations = _load();

  Future<List<AssignmentDeclaration>> _load() =>
      widget.app.assignmentDeclarations(widget.client.id);

  Future<void> _sign(AssignmentDeclaration declaration) async {
    final signed = await signAssignmentDeclaration(
      context,
      widget.app,
      widget.client,
      declaration,
    );
    if (!signed || !mounted) return;
    setState(() {
      _declarations = _load();
    });
  }

  @override
  Widget build(
    BuildContext context,
  ) => FutureBuilder<List<AssignmentDeclaration>>(
    future: _declarations,
    builder: (context, snapshot) {
      if (snapshot.hasError) {
        return Padding(
          padding: const EdgeInsets.only(bottom: AppSpacing.lg),
          child: LoadError(
            title: 'Deine Abtretungserklärungen konnten nicht geladen werden.',
            error: snapshot.error,
            onRetry: () => setState(() {
              _declarations = _load();
            }),
          ),
        );
      }
      return Column(
        children: [
          for (final d in snapshot.data ?? const <AssignmentDeclaration>[])
            if (d.awaitsSignature || d.documentId != null)
              Padding(
                padding: const EdgeInsets.only(bottom: AppSpacing.lg),
                child: SectionCard(
                  title: 'Abtretungserklärung',
                  subtitle: '${d.budgetLabel}, ${d.periodLabel}',
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: d.awaitsSignature
                        ? [
                            Text(d.text, style: AppText.body),
                            const SizedBox(height: AppSpacing.md),
                            AppButton.primary(
                              onPressed: () => _sign(d),
                              label: 'Erklärung unterschreiben',
                              size: ButtonSize.large,
                            ),
                          ]
                        : [
                            AppButton.tertiary(
                              onPressed: () => runApiAction(
                                context,
                                () => widget.app.downloadAssignmentDeclaration(
                                  widget.client.id,
                                  d.id,
                                ),
                              ),
                              icon: Icons.download_outlined,
                              label: 'Dokument herunterladen',
                              size: ButtonSize.large,
                            ),
                          ],
                  ),
                ),
              ),
        ],
      );
    },
  );
}

/// The service proofs of the last and the current month with visits: how many
/// visits are signed and the button to sign the whole month at once.
class _Proofs extends StatefulWidget {
  const _Proofs({super.key, required this.app, required this.client});
  final AppState app;
  final Client client;

  @override
  State<_Proofs> createState() => _ProofsState();
}

class _ProofsState extends State<_Proofs> {
  late Future<List<CareProof>> _proofs = _load();

  Future<List<CareProof>> _load() async {
    final now = DateTime.now();
    final proofs = await Future.wait([
      for (final month in [
        DateTime(now.year, now.month - 1),
        DateTime(now.year, now.month),
      ])
        widget.app.careProofOf(widget.client, month),
    ]);
    return [
      for (final p in proofs)
        if (p.visitCount > 0) p,
    ];
  }

  Future<void> _signMonth(CareProof proof) async {
    final data = await showSignatureDialog(
      context,
      title: 'Leistungsnachweis ${monthDe(proof.month)}',
      message:
          'Mit deiner Unterschrift bestätigst du die ${einsaetze(proof.visitCount)} '
          'im ${monthDe(proof.month)}.',
    );
    if (data == null || !mounted) return;
    final signed = await runApiAction(
      context,
      () => widget.app.signOwnMonth(proof.month, data),
    );
    if (!signed || !mounted) return;
    final proofs = _load();
    setState(() {
      _proofs = proofs;
    });
  }

  @override
  Widget build(BuildContext context) => FutureBuilder<List<CareProof>>(
    future: _proofs,
    builder: (context, snapshot) {
      final proofs = snapshot.data ?? const <CareProof>[];
      return Column(
        children: [
          for (final proof in proofs) ...[
            SectionCard(
              title: 'Leistungsnachweis ${monthDe(proof.month)}',
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Wrap(
                    spacing: 10,
                    runSpacing: 6,
                    crossAxisAlignment: WrapCrossAlignment.center,
                    children: [
                      StatusChip.proof(proof.status),
                      Text(
                        '${proof.signedVisits} von ${proof.visitCount} Einsätzen unterschrieben',
                        style: context.smallText,
                      ),
                    ],
                  ),
                  if (proof.paperAt != null) ...[
                    const SizedBox(height: 6),
                    Text(
                      'Deine Unterschrift liegt in Papierform vor.',
                      style: context.smallText,
                    ),
                  ],
                  if (proof.canSignMonth) ...[
                    const SizedBox(height: 10),
                    AppButton.primary(
                      onPressed: () => _signMonth(proof),
                      label: 'Monat unterschreiben',
                      size: ButtonSize.large,
                    ),
                  ],
                ],
              ),
            ),
            const SizedBox(height: 16),
          ],
        ],
      );
    },
  );
}

class _Invoices extends StatelessWidget {
  const _Invoices(this.app);
  final AppState app;

  @override
  Widget build(BuildContext context) {
    final invoices = app.ownInvoices
      ..sort((a, b) => b.periodStart.compareTo(a.periodStart));
    return SectionCard(
      title: 'Rechnungen',
      padding: const EdgeInsets.fromLTRB(20, 8, 20, 12),
      child: invoices.isEmpty
          ? Padding(
              padding: const EdgeInsets.symmetric(vertical: 8),
              child: Text('Noch keine Rechnungen.', style: context.smallText),
            )
          : Column(
              children: [
                for (final invoice in invoices)
                  Container(
                    padding: const EdgeInsets.symmetric(vertical: 8),
                    decoration: BoxDecoration(
                      border: Border(
                        bottom: BorderSide(color: context.colors.border),
                      ),
                    ),
                    child: Row(
                      children: [
                        Expanded(
                          child: Column(
                            crossAxisAlignment: CrossAxisAlignment.start,
                            children: [
                              Text(
                                invoice.title,
                                style: const TextStyle(
                                  fontWeight: FontWeight.w600,
                                ),
                              ),
                              Text(
                                '${monthDe(invoice.periodStart)} · ${euro(invoice.totalCents, precise: true)}',
                                style: context.smallText,
                              ),
                            ],
                          ),
                        ),
                        InvoiceStatusChip.of(invoice),
                        AppIconButton(
                          tooltip: 'PDF herunterladen',
                          icon: Icons.picture_as_pdf_outlined,
                          size: ButtonSize.large,
                          onPressed: () => downloadInvoicePdf(
                            context,
                            invoice.id,
                            state: app,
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
