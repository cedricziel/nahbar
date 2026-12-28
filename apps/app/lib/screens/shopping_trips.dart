import 'package:material_ui/material_ui.dart';

import '../app_state.dart';
import '../buttons.dart';
import '../form_dialog.dart';
import '../models.dart';
import '../theme.dart';
import '../widgets.dart';

/// The Einkaufsfahrten of a visit in the field app: the kilometres the carer
/// drove with the client, and a button to add a trip from the start of the
/// visit until the office has reviewed it.
class ShoppingTripsCard extends StatelessWidget {
  const ShoppingTripsCard({super.key, required this.visit, this.state});
  final Visit visit;

  /// Defaults to the global app state.
  final AppState? state;

  @override
  Widget build(BuildContext context) {
    final app = state ?? appState;
    // Only the carer of the visit records trips; a login without an employee
    // never is one.
    final carer = !app.connected || app.currentUser?.employeeId != null;
    if (!carer || !app.access.moduleActive('fahrtkosten')) {
      return const SizedBox.shrink();
    }
    return ListenableBuilder(
      listenable: app,
      builder: (context, _) {
        final trips = app.shoppingTripsOf(visit.id);
        final started =
            visit.status == 'in_progress' || visit.status == 'completed';
        final open = started && visit.reviewedAt == null;
        return Padding(
          padding: const EdgeInsets.only(bottom: AppSpacing.md),
          child: SectionCard(
            title: 'Einkaufsfahrten',
            subtitle: 'Kilometer, die du mit dem Kunden fährst',
            padding: const EdgeInsets.all(AppSpacing.lg),
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [
                for (final trip in trips) _TripLine(trip),
                if (!open)
                  Text(
                    visit.reviewedAt != null
                        ? 'Der Einsatz ist geprüft. Weitere Fahrten bitte im Büro melden.'
                        : started || visit.status == 'planned'
                        ? 'Fahrten trägst du ein, sobald der Einsatz läuft.'
                        : 'Der Einsatz hat nicht stattgefunden.',
                    style: context.smallText,
                  )
                else
                  AppButton.secondary(
                    label: 'Einkaufsfahrt eintragen',
                    icon: Icons.add_road,
                    expand: true,
                    onPressed: () => _add(context, app),
                  ),
              ],
            ),
          ),
        );
      },
    );
  }

  Future<void> _add(BuildContext context, AppState app) async {
    final saved = await showDialog<bool>(
      context: context,
      builder: (_) => ShoppingTripDialog(visit: visit, state: app),
    );
    if (saved != true || !context.mounted) return;
    showNotice(
      context,
      app.hasPendingCapture(visit.id)
          ? 'Einkaufsfahrt gespeichert und zur Synchronisation vorgemerkt.'
          : 'Einkaufsfahrt gespeichert.',
      kind: NoticeKind.success,
    );
  }
}

class _TripLine extends StatelessWidget {
  const _TripLine(this.trip);
  final Trip trip;

  @override
  Widget build(BuildContext context) => Padding(
    padding: const EdgeInsets.only(bottom: AppSpacing.sm),
    child: Wrap(
      spacing: AppSpacing.sm,
      runSpacing: AppSpacing.xs,
      crossAxisAlignment: WrapCrossAlignment.center,
      children: [
        Text(shoppingTripText(trip.km, trip.companyCar), style: AppText.body),
        if (trip.pending)
          StatusChip('Wartet auf Verbindung', context.colors.amber),
      ],
    ),
  );
}

/// Asks for the kilometres and the car of a shopping trip and saves it on
/// [visit]. Pops true once it is saved or queued.
class ShoppingTripDialog extends StatefulWidget {
  const ShoppingTripDialog({
    super.key,
    required this.visit,
    required this.state,
  });
  final Visit visit;
  final AppState state;

  @override
  State<ShoppingTripDialog> createState() => _ShoppingTripDialogState();
}

class _ShoppingTripDialogState extends State<ShoppingTripDialog> {
  final _km = TextEditingController();
  bool _companyCar = false;
  bool _saving = false;
  String? _kmError;
  String? _error;

  @override
  void dispose() {
    _km.dispose();
    super.dispose();
  }

  Future<void> _save() async {
    final km = shoppingKm(_km.text);
    setState(() {
      _error = null;
      _kmError = km == null ? shoppingKmMessage : null;
      _saving = km != null;
    });
    if (km == null) return;
    final error = await tryApi(
      () => widget.state.addShoppingTrip(
        widget.visit.id,
        km: km,
        companyCar: _companyCar,
      ),
    );
    if (!mounted) return;
    if (error == null) return Navigator.pop(context, true);
    setState(() {
      _saving = false;
      _error = error.message;
    });
  }

  @override
  Widget build(BuildContext context) => FormDialog(
    title: 'Einkaufsfahrt',
    saveLabel: 'Speichern',
    saving: _saving,
    onSave: _save,
    error: _error,
    children: [
      textField(
        _km,
        'Gefahrene Kilometer',
        errorText: _kmError,
        enabled: !_saving,
        keyboard: const TextInputType.numberWithOptions(decimal: true),
      ),
      dropdownField<bool>(
        label: 'Auto',
        value: _companyCar,
        options: const {false: 'Privates Auto', true: 'Dienstwagen'},
        onChanged: _saving ? null : (v) => _companyCar = v ?? false,
      ),
      Text(
        'Im privaten Auto bekommst du die Kilometer erstattet, der Kunde '
        'zahlt nichts. Während der Fahrt wird kein Standort aufgezeichnet.',
        style: context.smallText,
      ),
    ],
  );
}
