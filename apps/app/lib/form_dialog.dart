import 'package:material_ui/material_ui.dart';

import 'api_client.dart';
import 'app_state.dart';
import 'buttons.dart';
import 'screens/history.dart';
import 'theme.dart';
import 'widgets.dart' show NoticeKind, showNotice;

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

/// Shows [dialog] and confirms with [done] in a snackbar once it saved.
Future<bool> showSavedDialog(
  BuildContext context,
  Widget dialog,
  String done,
) async {
  final messenger = ScaffoldMessenger.of(context);
  final saved = await showDialog<bool>(
    context: context,
    builder: (_) => dialog,
  );
  if (saved ?? false)
    showNotice(context, done, kind: NoticeKind.success, messenger: messenger);
  return saved ?? false;
}

/// The reason ("Grund") a correction asks for.
Widget reasonField(
  TextEditingController controller,
  VoidCallback onChanged, {
  required bool enabled,
  Key? key,
  String? helperText,
  String? errorText,
}) => TextField(
  key: key,
  controller: controller,
  enabled: enabled,
  maxLines: 2,
  onChanged: (_) => onChanged(),
  decoration: InputDecoration(
    labelText: 'Grund',
    helperText: helperText,
    errorText: errorText,
  ),
);

/// The record whose history a [FormDialog] can show next to its fields.
typedef HistoryTarget = ({String entity, String id});

/// Shared frame of the master data dialogs: scrolls on small screens, stacks
/// its fields and keeps the buttons reachable down to 320 px width. With a
/// [history] and a role that may read it, a switch at the top changes between
/// the fields and the record's history.
class FormDialog extends StatefulWidget {
  const FormDialog({
    super.key,
    required this.title,
    required this.saveLabel,
    required this.saving,
    required this.onSave,
    required this.children,
    this.error,
    this.history,
    this.canSave = true,
  });

  final String title;
  final String saveLabel;
  final bool saving;
  final VoidCallback onSave;
  final List<Widget> children;
  final String? error;
  final HistoryTarget? history;

  /// Whether the fields hold what the save button needs.
  final bool canSave;

  @override
  State<FormDialog> createState() => _FormDialogState();
}

class _FormDialogState extends State<FormDialog> {
  var _showHistory = false;

  @override
  Widget build(BuildContext context) {
    final target = appState.canViewChangeLog ? widget.history : null;
    final history = target != null && _showHistory;
    // A pending save must not outlive its dialog: barrier taps and back are blocked meanwhile.
    return PopScope(
      canPop: !widget.saving,
      child: AlertDialog(
        title: Text(widget.title),
        scrollable: true,
        insetPadding: const EdgeInsets.symmetric(horizontal: 12, vertical: 24),
        contentPadding: const EdgeInsets.fromLTRB(16, 8, 16, 0),
        content: ConstrainedBox(
          constraints: const BoxConstraints(maxWidth: 460),
          child: Column(
            mainAxisSize: MainAxisSize.min,
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              if (target != null) ...[
                SegmentedButton<bool>(
                  showSelectedIcon: false,
                  segments: const [
                    ButtonSegment(value: false, label: Text('Daten')),
                    ButtonSegment(value: true, label: Text('Verlauf')),
                  ],
                  selected: {_showHistory},
                  onSelectionChanged: (selection) =>
                      setState(() => _showHistory = selection.single),
                ),
                const SizedBox(height: 12),
              ],
              if (history)
                EntityHistoryView(entity: target.entity, entityId: target.id)
              else ...[
                for (final child in widget.children) ...[
                  child,
                  const SizedBox(height: 12),
                ],
                if (widget.error case final message?)
                  Padding(
                    padding: const EdgeInsets.only(bottom: 8),
                    child: Text(
                      message,
                      style: TextStyle(color: context.colors.rose),
                    ),
                  ),
              ],
            ],
          ),
        ),
        actions: history
            ? [
                AppButton.tertiary(
                  label: 'Schließen',
                  onPressed: () => Navigator.pop(context, false),
                ),
              ]
            : [
                AppButton.tertiary(
                  label: 'Abbrechen',
                  onPressed: widget.saving
                      ? null
                      : () => Navigator.pop(context, false),
                ),
                AppButton.primary(
                  label: widget.saving
                      ? 'Wird gespeichert …'
                      : widget.saveLabel,
                  onPressed: widget.saving || !widget.canSave
                      ? null
                      : widget.onSave,
                ),
              ],
      ),
    );
  }
}

const hintMaxLength = 500;
const hintLengthError = 'Der Hinweis darf höchstens 500 Zeichen lang sein.';

Widget textField(
  TextEditingController controller,
  String label, {
  String? errorText,
  TextInputType? keyboard,
  bool enabled = true,
  int maxLines = 1,
  ValueChanged<String>? onChanged,
}) => TextField(
  controller: controller,
  enabled: enabled,
  minLines: 1,
  maxLines: maxLines,
  keyboardType: keyboard,
  onChanged: onChanged,
  decoration: InputDecoration(labelText: label, errorText: errorText),
);

/// A form field for a small fixed set of [options] (up to five); a null
/// [onChanged] makes it read-only. Longer or data-driven lists use
/// [SearchSelect].
Widget dropdownField<T>({
  Key? key,
  required String label,
  required T? value,
  required Map<T, String> options,
  required ValueChanged<T?>? onChanged,
  String? errorText,
}) => DropdownButtonFormField<T>(
  key: key,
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

  /// What follows a successful save: a dialog closes with `true`, a page
  /// overrides this and stays open.
  void saved() => Navigator.pop(context, true);

  /// Runs [action] unless [problems] is non-empty, then calls [saved].
  /// [action] may rely on the values [problems] checked.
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
      saved();
      return;
    }
    setState(() {
      saving = false;
      serverError = failure;
      error = failure.message;
    });
  }
}
