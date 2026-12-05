import 'package:analysis_server_plugin/plugin.dart';
import 'package:analysis_server_plugin/registry.dart';

import 'src/icon_button_tooltip.dart';
import 'src/no_dead_handler.dart';

final plugin = NahbarLintsPlugin();

class NahbarLintsPlugin extends Plugin {
  @override
  String get name => 'nahbar_lints';

  @override
  void register(PluginRegistry registry) {
    registry.registerWarningRule(NoDeadHandler());
    registry.registerWarningRule(IconButtonTooltip());
  }
}
