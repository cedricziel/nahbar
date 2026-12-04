import 'package:flutter/material.dart';

import '../app_state.dart';
import '../models.dart';
import '../sign_out.dart';
import '../theme.dart';
import '../widgets.dart';
import 'invoices.dart';

/// „Meine Betreuung“: the home of a client login with its visits, the
/// Entlastungsbetrag of this month and its invoices.
class ClientHomePage extends StatelessWidget {
  const ClientHomePage({super.key, this.state});
  final AppState? state;

  @override
  Widget build(BuildContext context) {
    final app = state ?? appState;
    return Scaffold(
      backgroundColor: NahbarColors.sand,
      appBar: AppBar(
        backgroundColor: NahbarColors.tealDark,
        foregroundColor: Colors.white,
        titleSpacing: 16,
        title: const Text('Meine Betreuung'),
        actions: [
          IconButton(
            tooltip: 'Abmelden',
            icon: const Icon(Icons.logout),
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
                    Text(app.tenant, style: AppText.small),
                    const SizedBox(height: 16),
                    _Budget(client),
                    const SizedBox(height: 16),
                    _VisitList(
                      title: 'Nächste Termine',
                      empty: 'Zurzeit sind keine Termine geplant.',
                      visits: upcoming.take(10).toList(),
                    ),
                    const SizedBox(height: 16),
                    _VisitList(
                      title: 'Vergangene Termine',
                      empty: 'Noch keine vergangenen Termine.',
                      visits: past.take(10).toList(),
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
  Widget build(BuildContext context) {
    final remaining = client.remainingCents;
    return SectionCard(
      title: 'Entlastungsbetrag',
      subtitle: monthDe(DateTime.now()),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Text(
            '${euro(remaining < 0 ? 0 : remaining)} verfügbar',
            style: AppText.h2,
          ),
          const SizedBox(height: 10),
          SoftProgress(
            value: client.budgetPercent,
            color: client.budgetPercent >= 80
                ? NahbarColors.amber
                : NahbarColors.teal,
          ),
          const SizedBox(height: 8),
          Text(
            '${euro(client.usedCents)} von ${euro(client.budgetCents)} verbraucht',
            style: AppText.small,
          ),
        ],
      ),
    );
  }
}

class _VisitList extends StatelessWidget {
  const _VisitList({
    required this.title,
    required this.empty,
    required this.visits,
  });
  final String title;
  final String empty;
  final List<Visit> visits;

  @override
  Widget build(BuildContext context) {
    return SectionCard(
      title: title,
      padding: const EdgeInsets.fromLTRB(20, 8, 20, 12),
      child: visits.isEmpty
          ? Padding(
              padding: const EdgeInsets.symmetric(vertical: 8),
              child: Text(empty, style: AppText.small),
            )
          : Column(children: [for (final v in visits) _VisitRow(v)]),
    );
  }
}

class _VisitRow extends StatelessWidget {
  const _VisitRow(this.visit);
  final Visit visit;

  @override
  Widget build(BuildContext context) {
    final carer = visit.employeeName.split(' ').first;
    final cancelled = visit.status == 'cancelled';
    return Container(
      padding: const EdgeInsets.symmetric(vertical: 10),
      decoration: const BoxDecoration(
        border: Border(bottom: BorderSide(color: NahbarColors.border)),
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
                  style: AppText.label,
                ),
                Text(
                  '${timeDe(visit.start)}–${timeDe(visit.end)}',
                  style: AppText.small,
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
                  style: AppText.small,
                ),
              ],
            ),
          ),
          if (cancelled) const StatusChip('Abgesagt', NahbarColors.muted),
        ],
      ),
    );
  }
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
              child: Text('Noch keine Rechnungen.', style: AppText.small),
            )
          : Column(
              children: [
                for (final invoice in invoices)
                  Container(
                    padding: const EdgeInsets.symmetric(vertical: 8),
                    decoration: const BoxDecoration(
                      border: Border(
                        bottom: BorderSide(color: NahbarColors.border),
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
                                style: AppText.small,
                              ),
                            ],
                          ),
                        ),
                        InvoiceStatusChip(invoice.status),
                        IconButton(
                          tooltip: 'PDF herunterladen',
                          icon: const Icon(Icons.picture_as_pdf_outlined),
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
