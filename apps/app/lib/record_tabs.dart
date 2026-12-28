import 'package:material_ui/material_ui.dart';

import 'theme.dart';

/// One tab of a record's page. [id] is stable, so a route can name it.
class RecordTab {
  const RecordTab({required this.id, required this.label, required this.child});

  final String id;
  final String label;

  /// The whole page body of the tab, including its scrolling.
  final Widget child;
}

/// The tabs of a record's detail page. With a single tab there is no bar.
class RecordTabs extends StatefulWidget {
  const RecordTabs({
    super.key,
    required this.tabs,
    this.selected,
    this.onSelected,
    this.scrollable = false,
  });

  final List<RecordTab> tabs;

  /// The id of the open tab; an unknown id or null opens the first one.
  final String? selected;

  /// Called with the id of a tapped tab.
  final ValueChanged<String>? onSelected;

  /// The tabs keep their width and the bar scrolls; for more than a few.
  final bool scrollable;

  @override
  State<RecordTabs> createState() => _RecordTabsState();
}

class _RecordTabsState extends State<RecordTabs> with TickerProviderStateMixin {
  late TabController _controller = _newController(_indexOf(widget.selected));

  int _indexOf(String? id) {
    final index = widget.tabs.indexWhere((tab) => tab.id == id);
    return index < 0 ? 0 : index;
  }

  TabController _newController(int index) => TabController(
    length: widget.tabs.length,
    initialIndex: index,
    vsync: this,
  );

  @override
  void didUpdateWidget(RecordTabs old) {
    super.didUpdateWidget(old);
    if (old.tabs.length != widget.tabs.length) {
      final open = old.tabs[_controller.index].id;
      _controller.dispose();
      _controller = _newController(_indexOf(widget.selected ?? open));
    } else if (old.selected != widget.selected) {
      _controller.index = _indexOf(widget.selected);
    }
  }

  @override
  void dispose() {
    _controller.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    if (widget.tabs.length == 1) return widget.tabs.single.child;
    return Column(
      children: [
        Container(
          width: double.infinity,
          color: context.colors.surface,
          child: TabBar(
            controller: _controller,
            isScrollable: widget.scrollable,
            tabAlignment: widget.scrollable ? TabAlignment.start : null,
            labelColor: context.colors.teal,
            unselectedLabelColor: context.colors.muted,
            indicatorColor: context.colors.teal,
            dividerColor: context.colors.border,
            onTap: (index) => widget.onSelected?.call(widget.tabs[index].id),
            tabs: [for (final tab in widget.tabs) Tab(text: tab.label)],
          ),
        ),
        Expanded(
          child: TabBarView(
            controller: _controller,
            // Swiping would fight the horizontal scrolling of wide tables.
            physics: const NeverScrollableScrollPhysics(),
            children: [for (final tab in widget.tabs) tab.child],
          ),
        ),
      ],
    );
  }
}
