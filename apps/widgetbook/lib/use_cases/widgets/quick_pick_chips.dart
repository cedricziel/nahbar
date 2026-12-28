import 'package:material_ui/material_ui.dart';
import 'package:nahbar/widgets.dart';
import 'package:widgetbook/widgetbook.dart';

import '../../use_case.dart';

const _picks = [
  QuickPick('Schlüssel beim Nachbarn'),
  QuickPick('Hund im Haus', 'Hund im Haus, bitte klingeln'),
  QuickPick('Rollator mitbringen'),
];

WidgetbookComponent quickPickChips() => component('QuickPickChips', [
  useCase('Standard', (_) => const _PickDemo()),
  useCase(
    'deaktiviert',
    (context) => QuickPickChips(
      picks: _picks,
      enabled: false,
      onPick: (pick) => tapped(context, pick.label)(),
    ),
  ),
]);

class _PickDemo extends StatefulWidget {
  const _PickDemo();

  @override
  State<_PickDemo> createState() => _PickDemoState();
}

class _PickDemoState extends State<_PickDemo> {
  final controller = TextEditingController();

  @override
  void dispose() {
    controller.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) => stacked([
    TextField(
      controller: controller,
      decoration: const InputDecoration(hintText: 'Besonderheit'),
    ),
    QuickPickChips(
      picks: _picks,
      onPick: (pick) => controller.text = pick.appendTo(controller.text),
    ),
  ]);
}
