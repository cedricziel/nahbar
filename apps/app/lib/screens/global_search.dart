import 'package:flutter/foundation.dart';
import 'package:material_ui/material_ui.dart';

import '../buttons.dart';
import '../palette/palette_panel.dart';
import '../theme.dart';

/// The search field in the top bar. It does not search itself; it opens the
/// palette, which is also reachable by keyboard.
class GlobalSearch extends StatelessWidget {
  const GlobalSearch({super.key});

  @override
  Widget build(BuildContext context) {
    final mac = defaultTargetPlatform == TargetPlatform.macOS;
    return Semantics(
      button: true,
      label: 'Suche',
      hint: mac ? 'Tastenkürzel Befehl K' : 'Tastenkürzel Strg K',
      excludeSemantics: true,
      child: InkWell(
        onTap: () => openPalette(context),
        borderRadius: BorderRadius.circular(10),
        child: Container(
          width: 260,
          height: 36,
          padding: const EdgeInsets.symmetric(horizontal: 12),
          decoration: BoxDecoration(
            color: context.colors.sand,
            borderRadius: BorderRadius.circular(10),
          ),
          child: Row(
            children: [
              Icon(Icons.search, size: 17, color: context.colors.muted),
              const SizedBox(width: 8),
              Expanded(
                child: Text(
                  'Suchen …',
                  maxLines: 1,
                  overflow: TextOverflow.ellipsis,
                  style: context.smallText,
                ),
              ),
              Text(mac ? '⌘K' : 'Strg K', style: context.smallText),
            ],
          ),
        ),
      ),
    );
  }
}

/// The search icon that stands in for [GlobalSearch] on narrow screens.
class SearchIconButton extends StatelessWidget {
  const SearchIconButton({super.key});

  @override
  Widget build(BuildContext context) => AppIconButton(
    icon: Icons.search,
    tooltip: 'Suche',
    onPressed: () => openPalette(context),
  );
}
