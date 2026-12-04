import 'package:flutter/material.dart';
import 'package:go_router/go_router.dart';

import '../app_state.dart';
import '../models.dart';
import '../sign_out.dart';
import '../theme.dart';
import '../widgets.dart';
import 'password.dart';

class AdminShell extends StatelessWidget {
  const AdminShell({super.key, required this.location, required this.child});

  final String location;
  final Widget child;

  static const _paths = [
    '/dashboard',
    '/termine',
    '/clients',
    '/budgets',
    '/employees',
    '/schedule',
    '/utilization',
    '/vacation',
    '/invoices',
    '/dunning',
    '/travel',
    '/settings',
    '/assistant',
  ];

  int get _index {
    final i = _paths.indexWhere(
      (p) => location == p || location.startsWith('$p/'),
    );
    return i < 0 ? 0 : i;
  }

  static const _titles = [
    ('Übersicht', 'Alles im Blick – heute und diesen Monat'),
    ('Termine', 'Einsätze, Zeiten und offene Nachweise'),
    ('Kunden', 'Stammdaten, Geburtsdaten, Budgets und Kostenträger'),
    ('Budgetsteuerung', 'Entlastungsbetrag, Verbrauch und Freigaben'),
    ('Mitarbeitende', 'Verträge, Qualifikationen und Urlaub'),
    ('Dienstplan', 'Woche planen, Konflikte erkennen, Vertretung sichern'),
    ('Auslastung', 'Soll, Plan und Ist je Mitarbeiter'),
    ('Urlaub & Abwesenheit', 'Anträge, Salden und Kalender'),
    ('Rechnungen', 'Abrechnung je Kostenträger'),
    ('Mahnwesen', 'Überfällige Rechnungen und Mahnstufen'),
    ('Fahrtkosten', 'Kilometer, Freigaben und Lohnexport'),
    ('Einstellungen', 'Leistungen, Preise und Mandant'),
    ('Assistent', 'Rollenbewusster Zugriff auf deine Tools'),
  ];

  void _openField(BuildContext context) => context.push('/field');

  void _logout(BuildContext context) => signOutAndLeave(context);

  @override
  Widget build(BuildContext context) {
    return LayoutBuilder(
      builder: (context, constraints) {
        final mobile = constraints.maxWidth < 900;
        final compact = constraints.maxWidth < 1180;
        return Scaffold(
          backgroundColor: NahbarColors.sand,
          drawer: mobile
              ? Drawer(
                  width: 276,
                  backgroundColor: NahbarColors.tealDark,
                  child: Builder(
                    builder: (drawerContext) => SafeArea(
                      child: _Sidebar(
                        compact: false,
                        index: _index,
                        onSelect: (i) {
                          context.go(_paths[i]);
                          Navigator.of(drawerContext).pop();
                        },
                        onField: () {
                          Navigator.of(drawerContext).pop();
                          _openField(context);
                        },
                        onLogout: () {
                          Navigator.of(drawerContext).pop();
                          _logout(context);
                        },
                      ),
                    ),
                  ),
                )
              : null,
          body: AnimatedBuilder(
            animation: appState,
            builder: (context, _) {
              return Row(
                children: [
                  if (!mobile)
                    _Sidebar(
                      compact: compact,
                      index: _index,
                      onSelect: (i) => context.go(_paths[i]),
                      onField: () => _openField(context),
                      onLogout: () => _logout(context),
                    ),
                  Expanded(
                    child: Builder(
                      builder: (innerContext) => Column(
                        children: [
                          _TopBar(
                            title: _titles[_index].$1,
                            subtitle: _titles[_index].$2,
                            compact: compact || mobile,
                            onMenu: mobile
                                ? () => Scaffold.of(innerContext).openDrawer()
                                : null,
                          ),
                          Expanded(child: child),
                        ],
                      ),
                    ),
                  ),
                ],
              );
            },
          ),
        );
      },
    );
  }
}

class _Sidebar extends StatelessWidget {
  const _Sidebar({
    required this.compact,
    required this.index,
    required this.onSelect,
    required this.onField,
    required this.onLogout,
  });

  final bool compact;
  final int index;
  final ValueChanged<int> onSelect;
  final VoidCallback onField;
  final VoidCallback onLogout;

  @override
  Widget build(BuildContext context) {
    final width = compact ? 84.0 : 252.0;
    return Container(
      width: width,
      color: NahbarColors.tealDark,
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Padding(
            padding: EdgeInsets.fromLTRB(
              compact ? 18 : 22,
              24,
              compact ? 18 : 22,
              18,
            ),
            child: compact ? const NahbarGlyph(size: 30) : const NahbarMark(),
          ),
          if (!compact)
            Padding(
              padding: const EdgeInsets.symmetric(horizontal: 14),
              child: _TenantSwitcher(),
            ),
          const SizedBox(height: 14),
          Expanded(
            child: ListView(
              padding: const EdgeInsets.symmetric(horizontal: 10),
              children: [
                _NavItem(
                  icon: Icons.space_dashboard_outlined,
                  label: 'Übersicht',
                  selected: index == 0,
                  compact: compact,
                  onTap: () => onSelect(0),
                ),
                _NavItem(
                  icon: Icons.event_note_outlined,
                  label: 'Termine',
                  selected: index == 1,
                  compact: compact,
                  onTap: () => onSelect(1),
                ),
                _NavItem(
                  icon: Icons.people_outline,
                  label: 'Kunden',
                  selected: index == 2,
                  compact: compact,
                  onTap: () => onSelect(2),
                ),
                _NavItem(
                  icon: Icons.account_balance_wallet_outlined,
                  label: 'Budgetsteuerung',
                  selected: index == 3,
                  compact: compact,
                  onTap: () => onSelect(3),
                ),
                _NavItem(
                  icon: Icons.badge_outlined,
                  label: 'Mitarbeitende',
                  selected: index == 4,
                  compact: compact,
                  onTap: () => onSelect(4),
                ),
                _NavItem(
                  icon: Icons.calendar_month_outlined,
                  label: 'Dienstplan',
                  selected: index == 5,
                  compact: compact,
                  onTap: () => onSelect(5),
                ),
                _NavItem(
                  icon: Icons.insights_outlined,
                  label: 'Auslastung',
                  selected: index == 6,
                  compact: compact,
                  onTap: () => onSelect(6),
                ),
                _NavItem(
                  icon: Icons.beach_access_outlined,
                  label: 'Urlaub',
                  selected: index == 7,
                  compact: compact,
                  badge: appState.pendingAbsences,
                  onTap: () => onSelect(7),
                ),
                _NavItem(
                  icon: Icons.receipt_long_outlined,
                  label: 'Rechnungen',
                  selected: index == 8,
                  compact: compact,
                  badge: appState.openInvoices,
                  onTap: () => onSelect(8),
                ),
                _NavItem(
                  icon: Icons.gavel_outlined,
                  label: 'Mahnwesen',
                  selected: index == 9,
                  compact: compact,
                  badge: appState.invoices
                      .where((i) => i.daysOverdue > 0)
                      .length,
                  onTap: () => onSelect(9),
                ),
                _NavItem(
                  icon: Icons.route_outlined,
                  label: 'Fahrtkosten',
                  selected: index == 10,
                  compact: compact,
                  onTap: () => onSelect(10),
                ),
                _NavItem(
                  icon: Icons.tune_outlined,
                  label: 'Einstellungen',
                  selected: index == 11,
                  compact: compact,
                  onTap: () => onSelect(11),
                ),
                _NavItem(
                  icon: Icons.auto_awesome_outlined,
                  label: 'Assistent',
                  selected: index == 12,
                  compact: compact,
                  highlight: true,
                  onTap: () => onSelect(12),
                ),
              ],
            ),
          ),
          Padding(
            padding: const EdgeInsets.symmetric(horizontal: 10),
            child: Column(
              children: [
                _NavItem(
                  icon: Icons.smartphone_outlined,
                  label: 'Feld-App',
                  selected: false,
                  compact: compact,
                  highlight: true,
                  onTap: onField,
                ),
                const SizedBox(height: 6),
                if (compact && appState.connected)
                  IconButton(
                    onPressed: () => showChangePassword(context),
                    tooltip: 'Passwort ändern',
                    icon: const Icon(
                      Icons.key_outlined,
                      color: Colors.white54,
                      size: 20,
                    ),
                  ),
                if (compact)
                  IconButton(
                    onPressed: onLogout,
                    tooltip: 'Abmelden',
                    icon: const Icon(
                      Icons.logout,
                      color: Colors.white54,
                      size: 20,
                    ),
                  )
                else
                  _UserCard(onLogout: onLogout),
              ],
            ),
          ),
          const SizedBox(height: 14),
        ],
      ),
    );
  }
}

class _TenantSwitcher extends StatelessWidget {
  @override
  Widget build(BuildContext context) {
    return PopupMenuButton<String>(
      enabled: !appState.connected,
      onSelected: (v) => appState.setTenant(v),
      itemBuilder: (_) => const [
        PopupMenuItem(
          value: 'Lebensnah Betreuung Düsseldorf',
          child: Text('Lebensnah Betreuung Düsseldorf'),
        ),
        PopupMenuItem(
          value: 'Hand in Hand Essen',
          child: Text('Hand in Hand Essen'),
        ),
        PopupMenuItem(
          value: 'Alltagsbegleitung Münster',
          child: Text('Alltagsbegleitung Münster'),
        ),
      ],
      child: Container(
        padding: const EdgeInsets.all(11),
        decoration: BoxDecoration(
          color: Colors.white.withValues(alpha: 0.07),
          borderRadius: BorderRadius.circular(12),
          border: Border.all(color: Colors.white.withValues(alpha: 0.08)),
        ),
        child: Row(
          children: [
            Container(
              width: 30,
              height: 30,
              alignment: Alignment.center,
              decoration: BoxDecoration(
                color: NahbarColors.teal.withValues(alpha: 0.5),
                borderRadius: BorderRadius.circular(8),
              ),
              child: const Icon(Icons.apartment, color: Colors.white, size: 16),
            ),
            const SizedBox(width: 9),
            Expanded(
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  const Text(
                    'Mandant',
                    style: TextStyle(color: Colors.white38, fontSize: 10),
                  ),
                  Text(
                    appState.tenant,
                    maxLines: 1,
                    overflow: TextOverflow.ellipsis,
                    style: const TextStyle(
                      color: Colors.white,
                      fontSize: 11.5,
                      fontWeight: FontWeight.w600,
                    ),
                  ),
                ],
              ),
            ),
            const Icon(Icons.unfold_more, color: Colors.white38, size: 16),
          ],
        ),
      ),
    );
  }
}

class _NavItem extends StatelessWidget {
  const _NavItem({
    required this.icon,
    required this.label,
    required this.selected,
    required this.compact,
    required this.onTap,
    this.badge = 0,
    this.highlight = false,
  });

  final IconData icon;
  final String label;
  final bool selected;
  final bool compact;
  final VoidCallback onTap;
  final int badge;
  final bool highlight;

  @override
  Widget build(BuildContext context) {
    final color = selected
        ? Colors.white
        : highlight
        ? const Color(0xFF9FE3D6)
        : Colors.white60;
    final bg = selected
        ? Colors.white.withValues(alpha: 0.1)
        : highlight
        ? NahbarColors.teal.withValues(alpha: 0.35)
        : Colors.transparent;
    return Padding(
      padding: const EdgeInsets.only(bottom: 3),
      child: Tooltip(
        message: compact ? label : '',
        child: InkWell(
          onTap: onTap,
          borderRadius: BorderRadius.circular(11),
          child: Container(
            padding: EdgeInsets.symmetric(
              horizontal: compact ? 0 : 12,
              vertical: 10,
            ),
            decoration: BoxDecoration(
              color: bg,
              borderRadius: BorderRadius.circular(11),
            ),
            child: Row(
              mainAxisAlignment: compact
                  ? MainAxisAlignment.center
                  : MainAxisAlignment.start,
              children: [
                Stack(
                  clipBehavior: Clip.none,
                  children: [
                    Icon(icon, size: 19, color: color),
                    if (badge > 0)
                      Positioned(
                        right: -7,
                        top: -6,
                        child: Container(
                          padding: const EdgeInsets.symmetric(
                            horizontal: 4,
                            vertical: 1,
                          ),
                          decoration: BoxDecoration(
                            color: NahbarColors.amber,
                            borderRadius: BorderRadius.circular(8),
                          ),
                          child: Text(
                            '$badge',
                            style: const TextStyle(
                              color: Colors.white,
                              fontSize: 9,
                              fontWeight: FontWeight.w700,
                            ),
                          ),
                        ),
                      ),
                  ],
                ),
                if (!compact) ...[
                  const SizedBox(width: 11),
                  Flexible(
                    child: Text(
                      label,
                      maxLines: 1,
                      overflow: TextOverflow.ellipsis,
                      style: TextStyle(
                        color: color,
                        fontSize: 13,
                        fontWeight: selected
                            ? FontWeight.w700
                            : FontWeight.w500,
                      ),
                    ),
                  ),
                ],
              ],
            ),
          ),
        ),
      ),
    );
  }
}

class _UserCard extends StatelessWidget {
  const _UserCard({required this.onLogout});
  final VoidCallback onLogout;

  @override
  Widget build(BuildContext context) {
    return Container(
      padding: const EdgeInsets.all(10),
      decoration: BoxDecoration(
        color: Colors.white.withValues(alpha: 0.06),
        borderRadius: BorderRadius.circular(12),
      ),
      child: Row(
        children: [
          Avatar(
            initials: initials(
              appState.userName.split(' ').first,
              appState.userName.split(' ').last,
            ),
            color: const Color(0xFF9FE3D6),
            size: 32,
          ),
          const SizedBox(width: 9),
          Expanded(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Text(
                  appState.userName,
                  maxLines: 1,
                  overflow: TextOverflow.ellipsis,
                  style: const TextStyle(
                    color: Colors.white,
                    fontSize: 12,
                    fontWeight: FontWeight.w600,
                  ),
                ),
                Text(
                  appState.role,
                  maxLines: 1,
                  overflow: TextOverflow.ellipsis,
                  style: const TextStyle(color: Colors.white38, fontSize: 10),
                ),
              ],
            ),
          ),
          if (appState.connected)
            IconButton(
              onPressed: () => showChangePassword(context),
              tooltip: 'Passwort ändern',
              icon: const Icon(
                Icons.key_outlined,
                size: 16,
                color: Colors.white38,
              ),
              visualDensity: VisualDensity.compact,
            ),
          IconButton(
            onPressed: onLogout,
            tooltip: 'Abmelden',
            icon: const Icon(Icons.logout, size: 16, color: Colors.white38),
            visualDensity: VisualDensity.compact,
          ),
        ],
      ),
    );
  }
}

class _TopBar extends StatelessWidget {
  const _TopBar({
    required this.title,
    required this.subtitle,
    required this.compact,
    this.onMenu,
  });
  final String title;
  final String subtitle;
  final bool compact;
  final VoidCallback? onMenu;

  @override
  Widget build(BuildContext context) {
    return Container(
      height: compact ? 68 : 78,
      padding: EdgeInsets.symmetric(horizontal: compact ? 10 : 24),
      decoration: const BoxDecoration(
        color: Colors.white,
        border: Border(bottom: BorderSide(color: NahbarColors.border)),
      ),
      child: Row(
        children: [
          if (onMenu != null)
            IconButton(
              onPressed: onMenu,
              tooltip: 'Navigation',
              icon: const Icon(Icons.menu, size: 22),
            ),
          Expanded(
            child: Column(
              mainAxisAlignment: MainAxisAlignment.center,
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Text(
                  title,
                  maxLines: 1,
                  overflow: TextOverflow.ellipsis,
                  style: TextStyle(
                    fontSize: compact ? 16 : 18,
                    fontWeight: FontWeight.w700,
                    letterSpacing: -0.2,
                  ),
                ),
                if (!compact)
                  Text(
                    subtitle,
                    maxLines: 1,
                    overflow: TextOverflow.ellipsis,
                    style: AppText.small,
                  ),
              ],
            ),
          ),
          const SizedBox(width: 8),
          if (!compact)
            Container(
              width: 240,
              height: 36,
              padding: const EdgeInsets.symmetric(horizontal: 12),
              decoration: BoxDecoration(
                color: NahbarColors.sand,
                borderRadius: BorderRadius.circular(10),
              ),
              child: Row(
                children: [
                  const Icon(Icons.search, size: 17, color: NahbarColors.muted),
                  const SizedBox(width: 8),
                  const Expanded(
                    child: Text(
                      'Kunde, Mitarbeiter, Rechnung …',
                      style: TextStyle(fontSize: 12, color: NahbarColors.muted),
                    ),
                  ),
                  Text(
                    '⌘K',
                    style: TextStyle(
                      fontSize: 10,
                      color: NahbarColors.muted.withValues(alpha: 0.8),
                    ),
                  ),
                ],
              ),
            ),
          if (!compact) ...[
            const SizedBox(width: 14),
            Container(
              padding: const EdgeInsets.symmetric(horizontal: 11, vertical: 8),
              decoration: BoxDecoration(
                color: NahbarColors.sand,
                borderRadius: BorderRadius.circular(10),
                border: Border.all(color: NahbarColors.border),
              ),
              child: Row(
                children: [
                  const Icon(
                    Icons.calendar_today_outlined,
                    size: 14,
                    color: NahbarColors.muted,
                  ),
                  const SizedBox(width: 7),
                  Text(
                    monthDe(DateTime.now()),
                    style: const TextStyle(
                      fontSize: 12,
                      fontWeight: FontWeight.w600,
                    ),
                  ),
                  const SizedBox(width: 4),
                  const Icon(
                    Icons.keyboard_arrow_down,
                    size: 15,
                    color: NahbarColors.muted,
                  ),
                ],
              ),
            ),
            const SizedBox(width: 10),
            StatusChip(
              appState.connected ? 'Live' : 'Demo',
              appState.connected ? NahbarColors.teal : NahbarColors.muted,
            ),
          ],
          const SizedBox(width: 8),
          _IconBadge(
            icon: Icons.sync,
            color: appState.online ? NahbarColors.green : NahbarColors.amber,
            badge: appState.pendingSync,
          ),
          const SizedBox(width: 8),
          _IconBadge(
            icon: Icons.notifications_none,
            color: NahbarColors.muted,
            badge: appState.pendingAbsences,
          ),
          const SizedBox(width: 12),
          Avatar(
            initials: initials(
              appState.userName.split(' ').first,
              appState.userName.split(' ').last,
            ),
          ),
        ],
      ),
    );
  }
}

class _IconBadge extends StatelessWidget {
  const _IconBadge({required this.icon, required this.color, this.badge = 0});
  final IconData icon;
  final Color color;
  final int badge;

  @override
  Widget build(BuildContext context) {
    return Stack(
      clipBehavior: Clip.none,
      children: [
        Container(
          width: 36,
          height: 36,
          alignment: Alignment.center,
          decoration: BoxDecoration(
            color: NahbarColors.sand,
            borderRadius: BorderRadius.circular(10),
            border: Border.all(color: NahbarColors.border),
          ),
          child: Icon(icon, size: 18, color: color),
        ),
        if (badge > 0)
          Positioned(
            right: -4,
            top: -4,
            child: Container(
              padding: const EdgeInsets.symmetric(horizontal: 4, vertical: 1),
              decoration: BoxDecoration(
                color: NahbarColors.amber,
                borderRadius: BorderRadius.circular(8),
                border: Border.all(color: Colors.white, width: 1.5),
              ),
              child: Text(
                '$badge',
                style: const TextStyle(
                  color: Colors.white,
                  fontSize: 9,
                  fontWeight: FontWeight.w700,
                ),
              ),
            ),
          ),
      ],
    );
  }
}
