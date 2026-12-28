import 'package:material_ui/material_ui.dart';
import 'package:nahbar/widgets.dart';
import 'package:widgetbook/widgetbook.dart';

import '../../fixtures.dart';
import '../../use_case.dart';

WidgetbookComponent pullToRefresh() => component('PullToRefresh', [
  useCase(
    'Standard',
    (context) => PullToRefresh(
      onRefresh: () async {
        await Future<void>.delayed(const Duration(seconds: 1));
        if (context.mounted) {
          ScaffoldMessenger.of(context)
              .showSnackBar(const SnackBar(content: Text('Aktualisiert')));
        }
      },
      child: ListView(
        children: [
          for (final client in [annaBerger, helmutKrause])
            ListTile(title: Text(client.name), subtitle: Text(client.city)),
        ],
      ),
    ),
    scroll: false,
  ),
]);
