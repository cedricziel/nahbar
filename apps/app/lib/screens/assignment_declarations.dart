import 'package:material_ui/material_ui.dart';

import '../app_state.dart';
import '../assignment_declaration_model.dart';
import '../models.dart';
import '../signature_dialog.dart';
import '../widgets.dart';

/// Lets the client sign the prepared [declaration]; true once it is stored.
Future<bool> signAssignmentDeclaration(
  BuildContext context,
  AppState state,
  Client client,
  AssignmentDeclaration declaration,
) async {
  final data = await showSignatureDialog(
    context,
    title: 'Abtretungserklärung ${declaration.budgetLabel}',
    message: declaration.text,
  );
  if (data == null || !context.mounted) return false;
  return runApiAction(
    context,
    () => state.signAssignmentDeclaration(client.id, declaration.id, data),
  );
}
