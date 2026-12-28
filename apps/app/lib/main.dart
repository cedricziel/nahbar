import 'package:connectivity_plus/connectivity_plus.dart';
import 'package:material_ui/material_ui.dart';
import 'package:flutter_localizations/flutter_localizations.dart' as sdk;
import 'package:intl/date_symbol_data_local.dart';

import 'api_client.dart';
import 'app_state.dart';
import 'app_update.dart';
import 'app_update_stub.dart'
    if (dart.library.js_interop) 'app_update_web.dart';
import 'palette/palette_host.dart';
import 'router.dart';
import 'session_lock.dart';
import 'telemetry.dart';
import 'theme.dart';
import 'url_strategy_stub.dart'
    if (dart.library.js_interop) 'url_strategy_web.dart';

Future<void> main() async {
  WidgetsFlutterBinding.ensureInitialized();
  configureUrlStrategy();
  await initTelemetry(resolveApiBaseUrl());
  await initializeDateFormatting('de_DE', null);
  appState.watchConnectivity(_networkReachable());
  runApp(const NahbarApp());
}

Stream<bool> _networkReachable() async* {
  final connectivity = Connectivity();
  bool reachable(List<ConnectivityResult> results) =>
      results.any((result) => result != ConnectivityResult.none);
  yield reachable(await connectivity.checkConnectivity());
  yield* connectivity.onConnectivityChanged.map(reachable);
}

final _updates = AppUpdateWatcher(probeServedBuild);

class NahbarApp extends StatelessWidget {
  const NahbarApp({super.key, this.darkReleased = darkThemeReleased});

  /// Whether the dark theme is offered; tests release it ahead of the app.
  final bool darkReleased;

  @override
  Widget build(BuildContext context) {
    return ListenableBuilder(
      listenable: appState,
      builder: (context, _) => _app(),
    );
  }

  Widget _app() {
    return MaterialApp.router(
      title: 'Nahbar',
      debugShowCheckedModeBanner: false,
      theme: buildNahbarTheme(Brightness.light),
      darkTheme: buildNahbarTheme(Brightness.dark),
      themeMode: darkReleased ? appState.appearance : ThemeMode.light,
      locale: const Locale('de', 'DE'),
      supportedLocales: const [Locale('de', 'DE')],
      localizationsDelegates: const [
        sdk.GlobalMaterialLocalizations.delegate,
        sdk.GlobalWidgetsLocalizations.delegate,
        sdk.GlobalCupertinoLocalizations.delegate,
      ],
      routerConfig: appRouter,
      builder: (context, child) => DarkThemeScope(
        released: darkReleased,
        child: AppUpdateScope(
          watcher: _updates,
          onReload: reloadApp,
          child: SessionLockScope(
            onExpired: () => appRouter.go('/login'),
            child: PaletteHost(
              router: appRouter,
              child: child ?? const SizedBox.shrink(),
            ),
          ),
        ),
      ),
    );
  }
}
