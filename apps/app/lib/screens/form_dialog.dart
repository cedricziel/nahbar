import 'package:flutter/material.dart';

import '../api_client.dart';
import '../theme.dart';

/// Runs [action] and returns the API error instead of throwing, so a dialog
/// can mark the fields the server rejected.
Future<ApiError?> tryApi(Future<void> Function() action) async {
  try {
    await action();
    return null;
  } on ApiError catch (error) {
    return error;
  }
}

/// Shared frame of the master data dialogs: scrolls on small screens, stacks
/// its fields and keeps the buttons reachable down to 320 px width.
class FormDialog extends StatelessWidget {
  const FormDialog({
    super.key,
    required this.title,
    required this.saveLabel,
    required this.saving,
    required this.onSave,
    required this.children,
    this.error,
  });

  final String title;
  final String saveLabel;
  final bool saving;
  final VoidCallback onSave;
  final List<Widget> children;
  final String? error;

  @override
  Widget build(BuildContext context) {
    // A pending save must not outlive its dialog: barrier taps and back are blocked meanwhile.
    return PopScope(
      canPop: !saving,
      child: AlertDialog(
        title: Text(title),
        scrollable: true,
        insetPadding: const EdgeInsets.symmetric(horizontal: 12, vertical: 24),
        contentPadding: const EdgeInsets.fromLTRB(16, 8, 16, 0),
        content: ConstrainedBox(
          constraints: const BoxConstraints(maxWidth: 460),
          child: Column(
            mainAxisSize: MainAxisSize.min,
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              for (final child in children) ...[
                child,
                const SizedBox(height: 12),
              ],
              if (error case final message?)
                Padding(
                  padding: const EdgeInsets.only(bottom: 8),
                  child: Text(
                    message,
                    style: const TextStyle(color: NahbarColors.rose),
                  ),
                ),
            ],
          ),
        ),
        actions: [
          TextButton(
            onPressed: saving ? null : () => Navigator.pop(context, false),
            child: const Text('Abbrechen'),
          ),
          FilledButton(
            onPressed: saving ? null : onSave,
            child: Text(saving ? 'Wird gespeichert …' : saveLabel),
          ),
        ],
      ),
    );
  }
}

Widget textField(
  TextEditingController controller,
  String label, {
  String? errorText,
  TextInputType? keyboard,
  bool enabled = true,
}) => TextField(
  controller: controller,
  enabled: enabled,
  keyboardType: keyboard,
  decoration: InputDecoration(labelText: label, errorText: errorText),
);

Widget dropdownField<T>({
  required String label,
  required T? value,
  required Map<T, String> options,
  required ValueChanged<T?> onChanged,
  String? errorText,
}) => DropdownButtonFormField<T>(
  initialValue: value,
  isExpanded: true,
  decoration: InputDecoration(labelText: label, errorText: errorText),
  items: [
    for (final option in options.entries)
      DropdownMenuItem(
        value: option.key,
        child: Text(option.value, overflow: TextOverflow.ellipsis),
      ),
  ],
  onChanged: onChanged,
);

/// Parses a German or plain decimal such as `35,50`; null when invalid.
double? parseDecimal(String text) {
  final value = double.tryParse(text.trim().replaceAll(',', '.'));
  return value != null && value.isFinite ? value : null;
}

/// Parses a euro amount into whole cents; null when invalid, negative or
/// beyond the 32-bit range the API stores.
int? parseCents(String text) {
  final euros = parseDecimal(text);
  if (euros == null || euros < 0 || euros > 2147483647 / 100) return null;
  return (euros * 100).round();
}

String decimalText(double value) =>
    value.toStringAsFixed(2).replaceAll('.', ',');

/// Validation and save state shared by the master data dialogs: local
/// problems are shown first, then the field errors of a failed API call.
mixin SaveFlow<T extends StatefulWidget> on State<T> {
  Map<String, String> localProblems = {};
  ApiError? serverError;
  String? error;
  bool saving = false;

  String? fieldError(String field) =>
      localProblems[field] ?? serverError?.fieldMessage(field);

  /// Runs [action] unless [problems] is non-empty, then closes the dialog
  /// with `true`. [action] may rely on the values [problems] checked.
  Future<void> submit(
    Map<String, String> problems,
    Future<void> Function() action,
  ) async {
    setState(() {
      localProblems = problems;
      serverError = null;
      error = problems.isEmpty ? null : 'Bitte prüfe die markierten Felder.';
    });
    if (problems.isNotEmpty) return;
    setState(() => saving = true);
    final failure = await tryApi(action);
    if (!mounted) return;
    if (failure == null) {
      Navigator.pop(context, true);
      return;
    }
    setState(() {
      saving = false;
      serverError = failure;
      error = failure.message;
    });
  }
}

/// Picks or clears an optional day such as an exit or contract end. [label]
/// names the empty button, the picker and the clear action.
class OptionalDateField extends StatelessWidget {
  const OptionalDateField({
    super.key,
    required this.value,
    required this.label,
    required this.valueText,
    required this.icon,
    required this.onChanged,
    this.errorText,
  });

  final DateTime? value;
  final String label;
  final String Function(DateTime) valueText;
  final IconData icon;
  final ValueChanged<DateTime?> onChanged;
  final String? errorText;

  @override
  Widget build(BuildContext context) {
    final today = DateTime.now();
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Row(
          children: [
            Expanded(
              child: OutlinedButton.icon(
                onPressed: () async {
                  final selected = await showDatePicker(
                    context: context,
                    initialDate: value ?? today,
                    firstDate: DateTime(2000),
                    lastDate: DateTime(today.year + 10, 12, 31),
                    helpText: label,
                  );
                  if (selected != null) onChanged(selected);
                },
                icon: Icon(icon, size: 16),
                label: Text(
                  value == null ? '$label festlegen' : valueText(value!),
                  overflow: TextOverflow.ellipsis,
                ),
              ),
            ),
            if (value != null)
              IconButton(
                tooltip: '$label entfernen',
                onPressed: () => onChanged(null),
                icon: const Icon(Icons.clear),
              ),
          ],
        ),
        if (errorText case final text?)
          Padding(
            padding: const EdgeInsets.only(top: 4, left: 12),
            child: Text(
              text,
              style: const TextStyle(color: NahbarColors.rose, fontSize: 12),
            ),
          ),
      ],
    );
  }
}
