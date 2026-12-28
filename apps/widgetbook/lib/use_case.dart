import 'package:material_ui/material_ui.dart';
import 'package:nahbar/theme.dart';
import 'package:widgetbook/widgetbook.dart';

/// One use case: [builder]'s widget inside the catalog frame.
///
/// The frame pads and scrolls, so a component sees the width of the chosen
/// viewport and as much height as it asks for. Pass `scroll: false` to a use
/// case that fills its height itself, such as a table.
WidgetbookUseCase useCase(
  String name,
  WidgetBuilder builder, {
  bool scroll = true,
}) => WidgetbookUseCase(
  name: name,
  builder: (context) => CatalogFrame(scroll: scroll, child: builder(context)),
);

/// A component with its use cases.
WidgetbookComponent component(String name, List<WidgetbookUseCase> useCases) =>
    WidgetbookComponent(name: name, useCases: useCases);

/// The folder of one home file of the inventory, e.g. `widgets.dart`.
WidgetbookFolder home(String file, List<WidgetbookComponent> components) =>
    WidgetbookFolder(name: file, children: components);

class CatalogFrame extends StatelessWidget {
  const CatalogFrame({super.key, required this.child, this.scroll = true});

  final Widget child;
  final bool scroll;

  @override
  Widget build(BuildContext context) {
    const padding = EdgeInsets.all(AppSpacing.lg);
    return Scaffold(
      backgroundColor: Colors.transparent,
      body: scroll
          ? SingleChildScrollView(padding: padding, child: child)
          : Padding(padding: padding, child: child),
    );
  }
}

/// [child] at most [maxWidth] wide and left-aligned, for components that
/// stretch to any width, such as a card that sits in a grid cell in the app.
Widget capped(Widget child, {double maxWidth = 360}) => Align(
  alignment: Alignment.topLeft,
  child: ConstrainedBox(
    constraints: BoxConstraints(maxWidth: maxWidth),
    child: child,
  ),
);

/// [children] one under the other with the app's gap between them.
Widget stacked(List<Widget> children) => Column(
  crossAxisAlignment: CrossAxisAlignment.start,
  children: [
    for (var i = 0; i < children.length; i++) ...[
      if (i > 0) const SizedBox(height: AppSpacing.md),
      children[i],
    ],
  ],
);

/// [children] side by side, wrapping onto the next line on a narrow viewport.
Widget wrapped(List<Widget> children) =>
    Wrap(spacing: AppSpacing.sm, runSpacing: AppSpacing.sm, children: children);

/// A callback for a control of a use case: it answers with a snack bar, so a
/// tap shows that the control reacts without the use case calling anything.
VoidCallback tapped(BuildContext context, [String what = 'Angetippt']) =>
    () =>
        ScaffoldMessenger.of(context)
            .showSnackBar(SnackBar(content: Text(what)));

/// A button that runs [action] when pressed, for functions that show
/// something on a trigger: dialogs, notices, API actions.
Widget trigger(String label, void Function(BuildContext context) action) =>
    Builder(
      builder: (context) => Align(
        alignment: Alignment.topLeft,
        child: FilledButton(
          onPressed: () => action(context),
          child: Text(label),
        ),
      ),
    );

/// State for a use case that reacts to its own input, such as a stepper that
/// moves or a select that keeps its choice. [builder] gets the current value
/// and a setter.
class Interactive<T> extends StatefulWidget {
  const Interactive({super.key, required this.initial, required this.builder});

  final T initial;
  final Widget Function(BuildContext context, T value, ValueChanged<T> set)
  builder;

  @override
  State<Interactive<T>> createState() => _InteractiveState<T>();
}

class _InteractiveState<T> extends State<Interactive<T>> {
  late T value = widget.initial;

  @override
  Widget build(BuildContext context) =>
      widget.builder(context, value, (next) => setState(() => value = next));
}
