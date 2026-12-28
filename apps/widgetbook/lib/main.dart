import 'package:material_ui/material_ui.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:widgetbook/widgetbook.dart';

import 'addons.dart';
import 'catalog.dart';

Future<void> main() async {
  WidgetsFlutterBinding.ensureInitialized();
  await initializeDateFormatting('de_DE', null);
  runApp(const NahbarCatalog());
}

/// The component catalog: every shared widget of the app with its variants.
class NahbarCatalog extends StatelessWidget {
  const NahbarCatalog({super.key});

  @override
  Widget build(BuildContext context) => Widgetbook.material(
    directories: catalog,
    addons: catalogAddons(),
    appBuilder: catalogAppBuilder,
    header: const CatalogHeader(),
  );
}
