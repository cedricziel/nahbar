import 'package:widgetbook/widgetbook.dart';

import 'use_case.dart';
import 'use_cases/widgets/care_level_chip.dart';
import 'use_cases/widgets/empty_state.dart';
import 'use_cases/widgets/invoice_status_chip.dart';
import 'use_cases/widgets/kpi_card.dart';
import 'use_cases/widgets/load_error.dart';
import 'use_cases/widgets/page_header.dart';
import 'use_cases/widgets/section_card.dart';
import 'use_cases/widgets/status_chip.dart';
import 'use_cases/widgets/warning_notice.dart';

/// The whole tree: one folder per home file of the inventory, one component
/// per inventory name, one use case per variant and state.
final List<WidgetbookNode> catalog = [
  home('widgets.dart', [
    pageHeader(),
    sectionCard(),
    kpiCard(),
    statusChip(),
    careLevelChip(),
    invoiceStatusChip(),
    emptyState(),
    loadError(),
    warningNotice(),
  ]),
];

/// Every component of [nodes], however deep the folders nest them.
Iterable<WidgetbookComponent> componentsOf(List<WidgetbookNode> nodes) sync* {
  for (final node in nodes) {
    if (node is WidgetbookComponent) {
      yield node;
    } else {
      yield* componentsOf(node.children ?? const []);
    }
  }
}
