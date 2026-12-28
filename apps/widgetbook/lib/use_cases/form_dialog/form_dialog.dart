import 'package:material_ui/material_ui.dart';
import 'package:nahbar/form_dialog.dart';
import 'package:nahbar/theme.dart';
import 'package:widgetbook/widgetbook.dart';

import '../../use_case.dart';

const _careLevels = {1: 'Pflegegrad 1', 2: 'Pflegegrad 2', 3: 'Pflegegrad 3'};

Widget _fields({String? nameError, String? rateError}) => Column(
  crossAxisAlignment: CrossAxisAlignment.stretch,
  children: [
    textField(
      TextEditingController(text: 'Anna Berger'),
      'Name',
      errorText: nameError,
    ),
    const SizedBox(height: AppSpacing.md),
    Interactive<int>(
      initial: 2,
      builder: (context, value, set) => dropdownField<int>(
        label: 'Pflegegrad',
        value: value,
        options: _careLevels,
        onChanged: (level) => set(level ?? value),
      ),
    ),
    const SizedBox(height: AppSpacing.md),
    textField(
      TextEditingController(text: nameError == null ? '35,50' : 'abc'),
      'Stundensatz in €',
      keyboard: const TextInputType.numberWithOptions(decimal: true),
      errorText: rateError,
    ),
  ],
);

Widget _dialog(
  BuildContext context, {
  bool saving = false,
  bool canSave = true,
  String? error,
  Widget? fields,
}) => capped(
  FormDialog(
    title: 'Klientin bearbeiten',
    saveLabel: 'Speichern',
    saving: saving,
    canSave: canSave,
    error: error,
    onSave: tapped(context, 'Gespeichert'),
    children: [fields ?? _fields()],
  ),
  maxWidth: 520,
);

WidgetbookComponent formDialog() => component('FormDialog', [
  useCase('Standard', (context) => _dialog(context)),
  useCase(
    'mit Fehler',
    (context) => _dialog(
      context,
      error: 'Bitte prüfe die markierten Felder.',
      fields: _fields(
        nameError: 'Der Name darf nicht leer sein.',
        rateError: 'Bitte einen Betrag wie 35,50 eingeben.',
      ),
    ),
  ),
  useCase('speichert', (context) => _dialog(context, saving: true)),
  useCase(
    'Speichern nicht möglich',
    (context) => _dialog(context, canSave: false),
  ),
]);
