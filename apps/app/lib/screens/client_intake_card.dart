import 'package:material_ui/material_ui.dart';

import '../app_state.dart';
import '../client_intake_model.dart';
import '../models.dart';
import '../buttons.dart';
import '../theme.dart';
import '../widgets.dart';
import 'client_dialog.dart';

/// The card "Erstgespräch" of the client page: what was recorded at the first
/// talk, or "Noch nichts erfasst". "Bearbeiten" opens the client dialog with
/// that section open.
class ClientIntakeCard extends StatelessWidget {
  const ClientIntakeCard({super.key, required this.client});

  final Client client;

  @override
  Widget build(BuildContext context) {
    final intake = client.intake;
    return SectionCard(
      title: 'Erstgespräch',
      action: appState.can('klienten.bearbeiten')
          ? AppButton.secondary(
              onPressed: () =>
                  showClientDialog(context, existing: client, openIntake: true),
              icon: Icons.edit_outlined,
              label: 'Bearbeiten',
            )
          : null,
      child: intake.isEmpty
          ? Text('Noch nichts erfasst', style: context.smallText)
          : Column(children: _rows(intake)),
    );
  }

  List<Widget> _rows(ClientIntake intake) {
    final rows = <(String, IconData, String)>[
      if (intake.billingEmail.isNotEmpty)
        ('E-Mail für Rechnungen', Icons.mail_outline, intake.billingEmail),
      if (intake.directions.isNotEmpty)
        ('Wegbeschreibung', Icons.directions_outlined, intake.directions),
      if (intake.homeCareService != 'unknown')
        (
          'Ambulanter Dienst',
          Icons.home_work_outlined,
          [
            yesNoUnknownLabels[intake.homeCareService] ?? '',
            intake.homeCareServiceName,
          ].where((text) => text.isNotEmpty).join(', '),
        ),
      if (intake.gpName.isNotEmpty || intake.gpPhone.isNotEmpty)
        (
          'Hausarzt',
          Icons.medical_services_outlined,
          [
            intake.gpName,
            intake.gpPhone,
          ].where((text) => text.isNotEmpty).join(' · '),
        ),
      if (intake.tasks.isNotEmpty || intake.tasksNote.isNotEmpty)
        (
          'Aufgaben',
          Icons.checklist_outlined,
          [
            intake.tasks.join(', '),
            intake.tasksNote,
          ].where((text) => text.isNotEmpty).join('\n'),
        ),
      if (intake.agreements.isNotEmpty)
        ('Absprachen', Icons.handshake_outlined, intake.agreements),
      if (intake.healthNotes.isNotEmpty || intake.healthNote.isNotEmpty)
        (
          'Gesundheitliche Besonderheiten',
          Icons.health_and_safety_outlined,
          [
            intake.healthNotes.join(', '),
            intake.healthNote,
          ].where((text) => text.isNotEmpty).join('\n'),
        ),
      if (intake.advanceDirective != 'unknown')
        (
          'Patientenverfügung',
          Icons.description_outlined,
          [
            yesNoUnknownLabels[intake.advanceDirective] ?? '',
            intake.advanceDirectivePlace,
          ].where((text) => text.isNotEmpty).join(', '),
        ),
      if (intake.referral.isNotEmpty)
        (
          'Woher kennen Sie uns?',
          Icons.campaign_outlined,
          [
            intake.referral,
            intake.referralNote,
          ].where((text) => text.isNotEmpty).join(': '),
        ),
      if (intake.insuranceKind.isNotEmpty)
        (
          'Versicherungsart',
          Icons.shield_outlined,
          insuranceKindLabels[intake.insuranceKind] ?? intake.insuranceKind,
        ),
    ];
    return [
      for (final (label, icon, value) in rows)
        InfoRow(label: label, value: value, icon: icon),
    ];
  }
}
