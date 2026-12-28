import 'package:material_ui/material_ui.dart';
import 'package:nahbar/theme.dart';
import 'package:nahbar/widgets.dart';
import 'package:widgetbook/widgetbook.dart';

import '../../use_case.dart';

WidgetbookComponent swipeSwitcher() => component('SwipeSwitcher', [
  useCase('Standard', (_) => const _Pages(first: 2), scroll: false),
  useCase('erste Seite', (_) => const _Pages(first: 1), scroll: false),
]);

class _Pages extends StatefulWidget {
  const _Pages({required this.first});

  final int first;

  @override
  State<_Pages> createState() => _PagesState();
}

class _PagesState extends State<_Pages> {
  static const _count = 3;
  late int page = widget.first;

  @override
  Widget build(BuildContext context) => SwipeSwitcher(
    onPrevious: page > 1 ? () => setState(() => page--) : null,
    onNext: page < _count ? () => setState(() => page++) : null,
    child: SizedBox.expand(
      child: Center(
        child: Text(
          'Seite $page von $_count – nach links oder rechts wischen',
          style: AppText.body,
          textAlign: TextAlign.center,
        ),
      ),
    ),
  );
}
