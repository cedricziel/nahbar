import 'package:nahbar/widgets.dart';
import 'package:widgetbook/widgetbook.dart';

import '../../use_case.dart';

WidgetbookComponent invoiceStatusChip() => component('InvoiceStatusChip', [
  useCase('Entwurf', (_) => const InvoiceStatusChip('draft')),
  useCase('Offen', (_) => const InvoiceStatusChip('issued')),
  useCase(
    'Teilweise bezahlt',
    (_) => const InvoiceStatusChip('issued', partiallyPaid: true),
  ),
  useCase('Bezahlt', (_) => const InvoiceStatusChip('paid')),
  useCase('Übertragen', (_) => const InvoiceStatusChip('paid', carried: true)),
  useCase('Storniert', (_) => const InvoiceStatusChip('cancelled')),
]);
