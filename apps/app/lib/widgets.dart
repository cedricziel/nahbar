import 'package:flutter/material.dart';

import 'api_client.dart';
import 'theme.dart';

class NahbarMark extends StatelessWidget {
  const NahbarMark({super.key, this.color = Colors.white, this.size = 22});
  final Color color;
  final double size;

  @override
  Widget build(BuildContext context) {
    return Row(
      mainAxisSize: MainAxisSize.min,
      children: [
        Container(
          width: size + 8,
          height: size + 8,
          decoration: BoxDecoration(
            color: color.withValues(alpha: 0.12),
            borderRadius: BorderRadius.circular(10),
          ),
          child: Icon(Icons.spa_outlined, color: color, size: size),
        ),
        const SizedBox(width: 10),
        Text(
          'nahbar',
          style: TextStyle(
            color: color,
            fontSize: size,
            fontWeight: FontWeight.w800,
            letterSpacing: -0.6,
          ),
        ),
      ],
    );
  }
}

class PageHeader extends StatelessWidget {
  const PageHeader({
    super.key,
    required this.title,
    required this.subtitle,
    this.actions = const [],
  });
  final String title;
  final String subtitle;
  final List<Widget> actions;

  @override
  Widget build(BuildContext context) {
    return Row(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Expanded(
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Text(title, style: AppText.h1),
              const SizedBox(height: 5),
              Text(subtitle, style: AppText.small),
            ],
          ),
        ),
        if (actions.isNotEmpty) ...[
          const SizedBox(width: 16),
          Wrap(spacing: 10, children: actions),
        ],
      ],
    );
  }
}

class SectionCard extends StatelessWidget {
  const SectionCard({
    super.key,
    required this.title,
    this.subtitle,
    this.action,
    required this.child,
    this.padding = const EdgeInsets.all(20),
  });
  final String title;
  final String? subtitle;
  final Widget? action;
  final Widget child;
  final EdgeInsets padding;

  @override
  Widget build(BuildContext context) {
    return Container(
      decoration: BoxDecoration(
        color: NahbarColors.surface,
        borderRadius: BorderRadius.circular(18),
        border: Border.all(color: NahbarColors.border),
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Padding(
            padding: const EdgeInsets.fromLTRB(20, 18, 16, 0),
            child: Row(
              children: [
                Expanded(
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      Text(title, style: AppText.h3),
                      if (subtitle != null) ...[
                        const SizedBox(height: 2),
                        Text(subtitle!, style: AppText.small),
                      ],
                    ],
                  ),
                ),
                if (action != null) action!,
              ],
            ),
          ),
          Padding(padding: padding, child: child),
        ],
      ),
    );
  }
}

class KpiCard extends StatelessWidget {
  const KpiCard({
    super.key,
    required this.label,
    required this.value,
    required this.icon,
    required this.color,
    this.delta,
    this.footnote,
  });
  final String label;
  final String value;
  final IconData icon;
  final Color color;
  final String? delta;
  final String? footnote;

  @override
  Widget build(BuildContext context) {
    return Container(
      padding: const EdgeInsets.all(18),
      decoration: BoxDecoration(
        color: NahbarColors.surface,
        borderRadius: BorderRadius.circular(18),
        border: Border.all(color: NahbarColors.border),
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Row(
            children: [
              Container(
                width: 38,
                height: 38,
                decoration: BoxDecoration(
                  color: color.withValues(alpha: 0.12),
                  borderRadius: BorderRadius.circular(11),
                ),
                child: Icon(icon, size: 20, color: color),
              ),
              const Spacer(),
              if (delta != null)
                Container(
                  padding: const EdgeInsets.symmetric(
                    horizontal: 8,
                    vertical: 4,
                  ),
                  decoration: BoxDecoration(
                    color: NahbarColors.greenSoft,
                    borderRadius: BorderRadius.circular(20),
                  ),
                  child: Text(
                    delta!,
                    style: const TextStyle(
                      fontSize: 11.5,
                      fontWeight: FontWeight.w700,
                      color: NahbarColors.green,
                    ),
                  ),
                ),
            ],
          ),
          const SizedBox(height: 16),
          Text(
            value,
            style: const TextStyle(
              fontSize: 27,
              fontWeight: FontWeight.w700,
              letterSpacing: -0.8,
            ),
          ),
          const SizedBox(height: 2),
          Text(label, style: AppText.small),
          if (footnote != null) ...[
            const SizedBox(height: 8),
            Text(
              footnote!,
              style: const TextStyle(fontSize: 11.5, color: NahbarColors.muted),
            ),
          ],
        ],
      ),
    );
  }
}

class StatusChip extends StatelessWidget {
  const StatusChip(this.label, this.color, {super.key, this.soft});
  final String label;
  final Color color;
  final Color? soft;

  @override
  Widget build(BuildContext context) {
    return Container(
      padding: const EdgeInsets.symmetric(horizontal: 9, vertical: 4),
      decoration: BoxDecoration(
        color: soft ?? color.withValues(alpha: 0.1),
        borderRadius: BorderRadius.circular(20),
      ),
      child: Text(
        label,
        style: TextStyle(
          fontSize: 11.5,
          fontWeight: FontWeight.w700,
          color: color,
        ),
      ),
    );
  }
}

class Avatar extends StatelessWidget {
  const Avatar({
    super.key,
    required this.initials,
    this.color = NahbarColors.teal,
    this.size = 38,
  });
  final String initials;
  final Color color;
  final double size;

  @override
  Widget build(BuildContext context) {
    return Container(
      width: size,
      height: size,
      alignment: Alignment.center,
      decoration: BoxDecoration(
        color: color.withValues(alpha: 0.12),
        borderRadius: BorderRadius.circular(size / 2.6),
      ),
      child: Text(
        initials,
        style: TextStyle(
          color: color,
          fontWeight: FontWeight.w700,
          fontSize: size * 0.34,
        ),
      ),
    );
  }
}

class SoftProgress extends StatelessWidget {
  const SoftProgress({
    super.key,
    required this.value,
    this.color = NahbarColors.teal,
    this.height = 8,
  });
  final double value;
  final Color color;
  final double height;

  @override
  Widget build(BuildContext context) {
    return ClipRRect(
      borderRadius: BorderRadius.circular(height),
      child: LinearProgressIndicator(
        value: (value / 100).clamp(0, 1),
        minHeight: height,
        backgroundColor: color.withValues(alpha: 0.12),
        valueColor: AlwaysStoppedAnimation(color),
      ),
    );
  }
}

class InfoRow extends StatelessWidget {
  const InfoRow({
    super.key,
    required this.label,
    required this.value,
    this.icon,
  });
  final String label;
  final String value;
  final IconData? icon;

  @override
  Widget build(BuildContext context) {
    return Padding(
      padding: const EdgeInsets.symmetric(vertical: 7),
      child: Row(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          if (icon != null) ...[
            Icon(icon, size: 16, color: NahbarColors.muted),
            const SizedBox(width: 8),
          ],
          SizedBox(width: 150, child: Text(label, style: AppText.small)),
          Expanded(
            child: Text(
              value,
              style: const TextStyle(
                fontSize: 13.5,
                fontWeight: FontWeight.w600,
              ),
            ),
          ),
        ],
      ),
    );
  }
}

class EmptyState extends StatelessWidget {
  const EmptyState({
    super.key,
    required this.icon,
    required this.title,
    required this.message,
  });
  final IconData icon;
  final String title;
  final String message;

  @override
  Widget build(BuildContext context) {
    return Center(
      child: Padding(
        padding: const EdgeInsets.all(40),
        child: Column(
          mainAxisSize: MainAxisSize.min,
          children: [
            Icon(icon, size: 42, color: NahbarColors.muted),
            const SizedBox(height: 12),
            Text(title, style: AppText.h2),
            const SizedBox(height: 6),
            Text(message, style: AppText.small, textAlign: TextAlign.center),
          ],
        ),
      ),
    );
  }
}

class CareLevelChip extends StatelessWidget {
  const CareLevelChip(this.level, {super.key});
  final int level;

  @override
  Widget build(BuildContext context) {
    final color = level >= 4
        ? NahbarColors.rose
        : level >= 3
        ? NahbarColors.amber
        : level >= 1
        ? NahbarColors.teal
        : NahbarColors.muted;
    return StatusChip('PG $level', color);
  }
}

class InvoiceStatusChip extends StatelessWidget {
  const InvoiceStatusChip(this.status, {super.key});
  final String status;

  @override
  Widget build(BuildContext context) {
    return switch (status) {
      'paid' => const StatusChip('Bezahlt', NahbarColors.green),
      'issued' => const StatusChip('Offen', NahbarColors.amber),
      'cancelled' => const StatusChip('Storniert', NahbarColors.muted),
      _ => const StatusChip('Entwurf', NahbarColors.blue),
    };
  }
}

class DataTableShell extends StatelessWidget {
  const DataTableShell({super.key, required this.header, required this.rows});
  final List<Widget> header;
  final List<Widget> rows;

  @override
  Widget build(BuildContext context) {
    return Column(
      children: [
        Container(
          padding: const EdgeInsets.symmetric(horizontal: 16, vertical: 11),
          decoration: BoxDecoration(
            color: const Color(0xFFFBFAF7),
            borderRadius: BorderRadius.circular(10),
          ),
          child: Row(children: header),
        ),
        ...rows,
      ],
    );
  }
}

class Cell extends StatelessWidget {
  const Cell(
    this.child, {
    super.key,
    this.flex = 1,
    this.align = Alignment.centerLeft,
  });
  final Widget child;
  final int flex;
  final Alignment align;

  @override
  Widget build(BuildContext context) {
    return Expanded(
      flex: flex,
      child: Align(alignment: align, child: child),
    );
  }
}

Future<bool> runApiAction(
  BuildContext context,
  Future<void> Function() action,
) async {
  try {
    await action();
    return true;
  } on ApiError catch (error) {
    if (context.mounted) {
      ScaffoldMessenger.of(context)
          .showSnackBar(SnackBar(content: Text(error.message)));
    }
    return false;
  }
}
