import 'package:flutter/widgets.dart';
import 'package:nahbar/assignment_choice.dart';
import 'package:nahbar/care_proof_model.dart';
import 'package:widgetbook/widgetbook.dart';

import '../../use_case.dart';

Widget _choice({bool disabled = false}) => capped(
  Interactive<Assignments>(
    initial: (entlastung: true, verhinderung: false),
    builder: (_, value, set) =>
        AssignmentChoice(initial: value, onChanged: disabled ? null : set),
  ),
);

WidgetbookComponent assignmentChoice() => component('AssignmentChoice', [
  useCase('Standard', (_) => _choice()),
  useCase('gesperrt', (_) => _choice(disabled: true)),
]);
