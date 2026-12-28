import 'package:material_ui/material_ui.dart';

import 'care_proof_model.dart';

/// The two assignments (Abtretungen) of a client as checkboxes, starting with
/// [initial]. Used where the client signs the month and where the office sets
/// what is preselected there. A null [onChanged] makes them read-only.
class AssignmentChoice extends StatefulWidget {
  const AssignmentChoice({
    super.key,
    required this.initial,
    required this.onChanged,
  });
  final Assignments initial;
  final ValueChanged<Assignments>? onChanged;

  @override
  State<AssignmentChoice> createState() => _AssignmentChoiceState();
}

class _AssignmentChoiceState extends State<AssignmentChoice> {
  late Assignments _value = widget.initial;

  Widget _box(String label, bool value, Assignments Function(bool) change) =>
      CheckboxListTile(
        contentPadding: EdgeInsets.zero,
        controlAffinity: ListTileControlAffinity.leading,
        title: Text(label),
        value: value,
        onChanged: widget.onChanged == null
            ? null
            : (checked) {
                setState(() => _value = change(checked ?? false));
                widget.onChanged!(_value);
              },
      );

  @override
  Widget build(BuildContext context) => Column(
    mainAxisSize: MainAxisSize.min,
    children: [
      _box(
        'Abtretung Entlastungsleistung (§ 45b)',
        _value.entlastung,
        (v) => (entlastung: v, verhinderung: _value.verhinderung),
      ),
      _box(
        'Abtretung Verhinderungspflege',
        _value.verhinderung,
        (v) => (entlastung: _value.entlastung, verhinderung: v),
      ),
    ],
  );
}
