import 'package:material_ui/material_ui.dart';
import 'package:nahbar/assignment_choice.dart';
import 'package:nahbar/care_proof_model.dart';
import 'package:nahbar/signature_dialog.dart';
import 'package:widgetbook/widgetbook.dart';

import '../../use_case.dart';

const _title = 'Fahrtenbuch unterschreiben';
const _message = 'Mit Ihrer Unterschrift bestätigen Sie die Fahrten im Mai.';

WidgetbookComponent showSignatureDialogComponent() =>
    component('showSignatureDialog', [
      useCase(
        'Leer',
        (_) => capped(
          const SignatureDialog(title: _title, message: _message),
          maxWidth: 520,
        ),
      ),
      useCase(
        'mit Auswahl',
        (_) => capped(
          Interactive<Assignments>(
            initial: (entlastung: true, verhinderung: false),
            builder: (_, value, set) => SignatureDialog(
              title: _title,
              message: _message,
              choice: AssignmentChoice(initial: value, onChanged: set),
            ),
          ),
          maxWidth: 520,
        ),
      ),
      useCase(
        'Unterschrieben',
        (_) => capped(
          SignatureDialog(
            title: _title,
            message: _message,
            initialStroke: [
              for (var i = 0; i <= 20; i++)
                Offset(20 + i * 8, i.isEven ? 60 : 100),
            ],
          ),
          maxWidth: 520,
        ),
      ),
      useCase(
        'Aufruf',
        (_) => trigger('Unterschreiben', (context) async {
          final data = await showSignatureDialog(
            context,
            title: _title,
            message: _message,
          );
          if (context.mounted) {
            ScaffoldMessenger.of(context).showSnackBar(
              SnackBar(
                content: Text(data == null ? 'Abgebrochen' : 'Unterschrieben'),
              ),
            );
          }
        }),
      ),
    ]);
