import 'package:material_ui/material_ui.dart';
import 'package:go_router/go_router.dart';

import '../access.dart';
import '../app_state.dart';
import '../buttons.dart';
import '../chat_unsent.dart';
import '../chat_polling.dart';
import '../models.dart';
import '../sign_out.dart';
import '../theme.dart';
import '../widgets.dart';
import 'global_search.dart';
import 'password.dart';

class AdminShell extends StatelessWidget {
  const AdminShell({super.key, required this.location, required this.child});

  final String location;
  final Widget child;

  /// The entry with the longest path that contains [location], so
  /// `/utilization/board` highlights its own entry, not `/utilization`.
  int _indexIn(List<NavEntry> entries) {
    var best = -1;
    for (final (i, e) in entries.indexed) {
      final hit = location == e.path || location.startsWith('${e.path}/');
      if (hit && (best < 0 || e.path.length > entries[best].path.length)) {
        best = i;
      }
    }
    return best < 0 ? 0 : best;
  }

  void _openField(BuildContext context) => context.push('/field');

  void _logout(BuildContext context) => signOutAndLeave(context);

  @override
  Widget build(BuildContext context) => ListenableBuilder(
    // A module switched off takes its entry with it.
    listenable: appState,
    builder: (context, _) => LayoutBuilder(
      builder: (context, constraints) {
        final entries = shownNavEntries(appState);
        final index = _indexIn(entries);
        final mobile = constraints.maxWidth < 900;
        final compact = constraints.maxWidth < 1180;
        return Scaffold(
          backgroundColor: context.colors.sand,
          drawer: mobile
              ? Drawer(
                  width: 276,
                  backgroundColor: context.colors.sidebar,
                  child: ListenableBuilder(
                    listenable: Listenable.merge([?appState.chatStore]),
                    builder: (drawerContext, _) => SafeArea(
                      child: _Sidebar(
                        compact: false,
                        entries: entries,
                        index: index,
                        onSelect: (i) {
                          context.go(entries[i].path);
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
            builder: (context, _) => ChatPolling(
              store: appState.chatStore,
              child: ListenableBuilder(
                listenable: Listenable.merge([?appState.chatStore]),
                builder: (context, _) => Row(
                  children: [
                    if (!mobile)
                      _Sidebar(
                        compact: compact,
                        entries: entries,
                        index: index,
                        onSelect: (i) => context.go(entries[i].path),
                        onField: () => _openField(context),
                        onLogout: () => _logout(context),
                      ),
                    Expanded(
                      child: Builder(
                        builder: (innerContext) => Column(
                          children: [
                            _TopBar(
                              section: entries[index].breadcrumb,
                              compact: compact || mobile,
                              onLogout: () => _logout(context),
                              onMenu: mobile
                                  ? () => Scaffold.of(innerContext).openDrawer()
                                  : null,
                            ),
                            Expanded(
                              child: PullToRefresh(
                                // The chat keeps itself up to date and scrolls
                                // its history from the bottom.
                                enabled:
                                    mobile && !location.startsWith('/chat'),
                                onRefresh: appState.refresh,
                                child: child,
                              ),
                            ),
                          ],
                        ),
                      ),
                    ),
                  ],
                ),
              ),
            ),
          ),
        );
      },
    ),
  );
}

/// The headed groups of the office navigation.
enum NavGroup {
  kunde('Kunde'),
  abrechnung('Abrechnung'),
  mitarbeiter('Mitarbeiter');

  const NavGroup(this.label);
  final String label;
}

/// A page in the office navigation. [group] is null for the entries that stand
/// ungrouped at the top and bottom; [parent] is the path of the entry this one
/// is indented under while that entry is visible.
class NavEntry {
  const NavEntry(
    this.path,
    this.label,
    this.icon,
    this.subtitle, {
    this.badge,
    this.alert,
    this.highlight = false,
    this.group,
    this.parent,
  });

  /// Where the page sits in the navigation, for the muted line in the top bar:
  /// „Abrechnung › Rechnungen“, or the label alone for an ungrouped entry.
  String get breadcrumb => group == null ? label : '${group!.label} › $label';

  final String path;
  final String label;
  final IconData icon;
  final String subtitle;
  final int Function()? badge;

  /// Draws the mark for something that did not go out.
  final bool Function()? alert;
  final bool highlight;
  final NavGroup? group;
  final String? parent;
}

const navEntries = <NavEntry>[
  NavEntry(
    '/dashboard',
    'Übersicht',
    Icons.space_dashboard_outlined,
    'Alles im Blick – heute und diesen Monat',
  ),
  NavEntry(
    '/chat',
    'Chat',
    Icons.forum_outlined,
    'Absprachen der Mitarbeitenden',
    badge: _chatMentions,
    alert: _chatNotSent,
  ),
  NavEntry(
    '/clients',
    'Kunden',
    Icons.people_outline,
    'Stammdaten, Geburtsdaten, Budgets und Kostenträger',
    group: NavGroup.kunde,
  ),
  NavEntry(
    '/budgets',
    'Budgetsteuerung',
    Icons.account_balance_wallet_outlined,
    'Entlastungsbetrag, Verbrauch und Freigaben',
    group: NavGroup.kunde,
    parent: '/clients',
  ),
  NavEntry(
    '/payers',
    'Kassen & Kostenträger',
    Icons.account_balance_outlined,
    'Wer welches Budget zahlt und wer dort zuständig ist',
    group: NavGroup.kunde,
  ),
  NavEntry(
    '/termine',
    'Termine',
    Icons.event_note_outlined,
    'Einsätze, Zeiten und offene Nachweise',
    group: NavGroup.kunde,
  ),
  NavEntry(
    '/day-review',
    'Tagesprüfung',
    Icons.rate_review_outlined,
    'Einsätze des Vortags prüfen und freigeben',
    group: NavGroup.abrechnung,
  ),
  NavEntry(
    '/proofs',
    'Unterschriften',
    Icons.draw_outlined,
    'Wo die Unterschrift der Kunden fehlt',
    group: NavGroup.abrechnung,
  ),
  NavEntry(
    '/month-release',
    'Monatsfreigabe',
    Icons.lock_clock_outlined,
    'Den Vormonat prüfen und für die Abrechnung freigeben',
    group: NavGroup.abrechnung,
  ),
  NavEntry(
    '/travel',
    'Fahrtkosten',
    Icons.route_outlined,
    'Kilometer, Freigaben und Lohnexport',
    group: NavGroup.abrechnung,
  ),
  NavEntry(
    '/invoices',
    'Rechnungen',
    Icons.receipt_long_outlined,
    'Abrechnung je Kostenträger',
    badge: _openInvoices,
    group: NavGroup.abrechnung,
  ),
  NavEntry(
    '/billing-run',
    'Monatsabrechnung',
    Icons.fact_check_outlined,
    'Alle Kunden eines Monats je Kostenträger',
    group: NavGroup.abrechnung,
  ),
  NavEntry(
    '/dunning',
    'Mahnwesen',
    Icons.gavel_outlined,
    'Überfällige Rechnungen und Mahnstufen',
    badge: _overdueInvoices,
    group: NavGroup.abrechnung,
  ),
  NavEntry(
    '/employees',
    'Mitarbeitende',
    Icons.badge_outlined,
    'Verträge, Qualifikationen und Urlaub',
    group: NavGroup.mitarbeiter,
  ),
  NavEntry(
    '/schedule',
    'Dienstplan',
    Icons.calendar_month_outlined,
    'Woche planen, Konflikte erkennen, Vertretung sichern',
    group: NavGroup.mitarbeiter,
  ),
  NavEntry(
    '/utilization/board',
    'Planungstafel',
    Icons.view_week_outlined,
    'Offenen Bedarf auf die Touren der Kräfte ziehen',
    group: NavGroup.mitarbeiter,
  ),
  NavEntry(
    '/utilization',
    'Auslastung',
    Icons.insights_outlined,
    'Soll, Plan und Ist je Mitarbeiter:in',
    group: NavGroup.mitarbeiter,
  ),
  NavEntry(
    '/vacation',
    'Urlaub',
    Icons.beach_access_outlined,
    'Anträge, Salden und Kalender',
    badge: _pendingAbsences,
    group: NavGroup.mitarbeiter,
  ),
  NavEntry(
    '/assistant',
    'Assistent',
    Icons.auto_awesome_outlined,
    'Rollenbewusster Zugriff auf deine Tools',
    highlight: true,
  ),
  NavEntry(
    '/settings',
    'Einstellungen',
    Icons.tune_outlined,
    'Leistungen, Preise und Mandant',
  ),
];

int _openInvoices() => appState.openInvoices;
int _chatMentions() => appState.chatStore?.mentions ?? 0;
bool _chatNotSent() => appState.chatStore?.unsent.isNotEmpty ?? false;
int _overdueInvoices() =>
    appState.invoices.where((i) => i.daysOverdue > 0).length;
int _pendingAbsences() => appState.pendingAbsences;

/// What the menu and the search offer in this session: the demo has no server
/// and so no chat.
List<NavEntry> shownNavEntries(AppState state) => [
  for (final entry in navEntriesFor(state.access))
    if (entry.path != '/chat' || state.chatStore != null) entry,
];

/// The entries [access] may open, in menu order.
List<NavEntry> navEntriesFor(Access access) =>
    navEntries.where((e) => mayOpen(access, e.path)).toList();

/// Neighbouring entries of one [group]; ungrouped entries share a section
/// whose [group] is null.
class NavSection {
  const NavSection(this.group, this.entries);
  final NavGroup? group;
  final List<NavEntry> entries;

  /// Whether [entry] is drawn indented under its parent in this section.
  bool indented(NavEntry entry) =>
      entry.parent != null && entries.any((e) => e.path == entry.parent);
}

/// Splits [entries] into runs of the same group, keeping their order.
List<NavSection> navSectionsOf(List<NavEntry> entries) {
  final sections = <NavSection>[];
  for (final entry in entries) {
    if (sections.isNotEmpty && sections.last.group == entry.group) {
      sections.last.entries.add(entry);
    } else {
      sections.add(NavSection(entry.group, [entry]));
    }
  }
  return sections;
}

class _Sidebar extends StatelessWidget {
  const _Sidebar({
    required this.compact,
    required this.entries,
    required this.index,
    required this.onSelect,
    required this.onField,
    required this.onLogout,
  });

  final bool compact;
  final List<NavEntry> entries;
  final int index;
  final ValueChanged<int> onSelect;
  final VoidCallback onField;
  final VoidCallback onLogout;

  @override
  Widget build(BuildContext context) {
    final width = compact ? 84.0 : 252.0;
    return Container(
      key: const Key('sidebar'),
      width: width,
      color: context.colors.sidebar,
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Padding(
            padding: EdgeInsets.fromLTRB(
              compact ? 18 : 22,
              AppSpacing.xl,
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
                for (final (s, section) in navSectionsOf(entries).indexed) ...[
                  if (s > 0 && compact) const _RailDivider(),
                  if (!compact && section.group != null)
                    Semantics(
                      header: true,
                      child: Padding(
                        padding: const EdgeInsets.fromLTRB(
                          12,
                          AppSpacing.md,
                          12,
                          AppSpacing.xs,
                        ),
                        child: Text(
                          section.group!.label,
                          style: AppText.navGroup,
                        ),
                      ),
                    ),
                  if (!compact && s > 0 && section.group == null)
                    const SizedBox(height: AppSpacing.md),
                  for (final entry in section.entries)
                    _NavItem(
                      path: entry.path,
                      icon: entry.icon,
                      label: entry.label,
                      selected: entries[index] == entry,
                      open: entries[index].parent == entry.path,
                      indent: section.indented(entry),
                      compact: compact,
                      highlight: entry.highlight,
                      badge: entry.badge?.call() ?? 0,
                      alert: entry.alert?.call() ?? false,
                      onTap: () => onSelect(entries.indexOf(entry)),
                    ),
                ],
              ],
            ),
          ),
          Padding(
            padding: const EdgeInsets.symmetric(horizontal: 10),
            child: Column(
              children: [
                if (compact) const _RailDivider(),
                if (mayOpen(appState.access, '/field')) ...[
                  _NavItem(
                    icon: Icons.smartphone_outlined,
                    label: 'Feld-App',
                    selected: false,
                    compact: compact,
                    highlight: true,
                    onTap: onField,
                  ),
                  const SizedBox(height: 6),
                ],
                if (compact && appState.connected)
                  AppIconButton(
                    onPressed: () => showChangePassword(context),
                    tooltip: 'Passwort ändern',
                    icon: Icons.key_outlined,
                    tone: ButtonTone.onDark,
                  ),
                if (compact)
                  AppIconButton(
                    onPressed: onLogout,
                    tooltip: 'Abmelden',
                    icon: Icons.logout,
                    tone: ButtonTone.onDark,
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

class _RailDivider extends StatelessWidget {
  const _RailDivider();

  @override
  Widget build(BuildContext context) => Divider(
    height: AppSpacing.xl,
    color: context.colors.onSidebarStrong.withValues(alpha: 0.12),
  );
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
          color: context.colors.onSidebarStrong.withValues(alpha: 0.07),
          borderRadius: AppRadius.lg,
          border: Border.all(
            color: context.colors.onSidebarStrong.withValues(alpha: 0.08),
          ),
        ),
        child: Row(
          children: [
            Container(
              width: 30,
              height: 30,
              alignment: Alignment.center,
              decoration: BoxDecoration(
                color: context.colors.teal.withValues(alpha: 0.5),
                borderRadius: AppRadius.sm,
              ),
              child: Icon(
                Icons.apartment,
                color: context.colors.onSidebarStrong,
                size: AppIconSize.sm,
              ),
            ),
            const SizedBox(width: 9),
            Expanded(
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Text(
                    'Mandant',
                    style: TextStyle(
                      color: context.colors.onSidebarFaint,
                      fontSize: 10,
                    ),
                  ),
                  Text(
                    appState.tenant,
                    maxLines: 1,
                    overflow: TextOverflow.ellipsis,
                    style: TextStyle(
                      color: context.colors.onSidebarStrong,
                      fontSize: 11.5,
                      fontWeight: FontWeight.w600,
                    ),
                  ),
                ],
              ),
            ),
            Icon(
              Icons.unfold_more,
              color: context.colors.onSidebarFaint,
              size: AppIconSize.sm,
            ),
          ],
        ),
      ),
    );
  }
}

class _NavItem extends StatelessWidget {
  const _NavItem({
    this.path,
    this.open = false,
    this.indent = false,
    required this.icon,
    required this.label,
    required this.selected,
    required this.compact,
    required this.onTap,
    this.badge = 0,
    this.alert = false,
    this.highlight = false,
  });

  final String? path;
  final IconData icon;
  final String label;
  final bool selected;

  /// A parent entry whose sub-entry is the open page.
  final bool open;

  /// Drawn under its parent entry.
  final bool indent;
  final bool compact;
  final VoidCallback onTap;
  final int badge;
  final bool alert;
  final bool highlight;

  @override
  Widget build(BuildContext context) {
    final color = selected || open
        ? context.colors.onSidebarStrong
        : highlight
        ? context.colors.sidebarAccent
        : context.colors.onSidebarMuted;
    final bg = selected
        ? context.colors.onSidebarStrong.withValues(alpha: 0.1)
        : highlight
        ? context.colors.teal.withValues(alpha: 0.35)
        : Colors.transparent;
    return Semantics(
      key: path == null ? null : ValueKey('nav:$path'),
      container: true,
      selected: selected,
      expanded: open ? true : null,
      child: Padding(
        padding: EdgeInsets.only(
          bottom: 3,
          left: indent && !compact ? AppSpacing.xl : 0,
        ),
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
                      if (alert)
                        const Positioned(
                          right: -7,
                          bottom: -6,
                          child: ChatNotSentMark(),
                        ),
                      if (badge > 0)
                        Positioned(
                          right: -7,
                          top: -6,
                          child: Container(
                            padding: const EdgeInsets.symmetric(
                              horizontal: AppSpacing.xs,
                              vertical: 1,
                            ),
                            decoration: BoxDecoration(
                              color: context.colors.amber,
                              borderRadius: AppRadius.sm,
                            ),
                            child: Text(
                              '$badge',
                              style: TextStyle(
                                color: context.colors.onSidebarStrong,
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
                          fontWeight: selected || open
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
        color: context.colors.onSidebarStrong.withValues(alpha: 0.06),
        borderRadius: AppRadius.lg,
      ),
      child: Row(
        children: [
          Avatar(
            initials: initials(
              appState.userName.split(' ').first,
              appState.userName.split(' ').last,
            ),
            color: context.colors.sidebarAccent,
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
                  style: TextStyle(
                    color: context.colors.onSidebarStrong,
                    fontSize: 12,
                    fontWeight: FontWeight.w600,
                  ),
                ),
                Text(
                  appState.role,
                  maxLines: 1,
                  overflow: TextOverflow.ellipsis,
                  style: TextStyle(
                    color: context.colors.onSidebarFaint,
                    fontSize: 10,
                  ),
                ),
              ],
            ),
          ),
          if (appState.connected)
            AppIconButton(
              onPressed: () => showChangePassword(context),
              tooltip: 'Passwort ändern',
              icon: Icons.key_outlined,
              size: ButtonSize.small,
              tone: ButtonTone.onDark,
            ),
          AppIconButton(
            onPressed: onLogout,
            tooltip: 'Abmelden',
            icon: Icons.logout,
            size: ButtonSize.small,
            tone: ButtonTone.onDark,
          ),
        ],
      ),
    );
  }
}

class _TopBar extends StatelessWidget {
  const _TopBar({
    required this.section,
    required this.compact,
    required this.onLogout,
    this.onMenu,
  });
  final String section;
  final bool compact;
  final VoidCallback onLogout;
  final VoidCallback? onMenu;

  @override
  Widget build(BuildContext context) {
    return Container(
      height: compact ? 56 : 60,
      padding: EdgeInsets.symmetric(horizontal: compact ? 10 : 24),
      decoration: BoxDecoration(
        color: context.colors.surface,
        border: Border(bottom: BorderSide(color: context.colors.border)),
      ),
      child: Row(
        children: [
          if (onMenu != null)
            AppIconButton(
              icon: Icons.menu,
              tooltip: 'Navigation',
              onPressed: onMenu,
            ),
          Expanded(
            child: Text(
              section,
              key: const Key('top-bar-section'),
              maxLines: 1,
              overflow: TextOverflow.ellipsis,
              style: context.smallText,
            ),
          ),
          const SizedBox(width: AppSpacing.sm),
          compact ? const SearchIconButton() : const GlobalSearch(),
          if (!compact) ...[
            const SizedBox(width: 14),
            Container(
              padding: const EdgeInsets.symmetric(
                horizontal: 11,
                vertical: AppSpacing.sm,
              ),
              decoration: BoxDecoration(
                color: context.colors.sand,
                borderRadius: AppRadius.md,
                border: Border.all(color: context.colors.border),
              ),
              child: Row(
                children: [
                  Icon(
                    Icons.calendar_today_outlined,
                    size: 14,
                    color: context.colors.muted,
                  ),
                  const SizedBox(width: 7),
                  Text(
                    monthDe(DateTime.now()),
                    style: const TextStyle(
                      fontSize: 12,
                      fontWeight: FontWeight.w600,
                    ),
                  ),
                  const SizedBox(width: AppSpacing.xs),
                  Icon(
                    Icons.keyboard_arrow_down,
                    size: 15,
                    color: context.colors.muted,
                  ),
                ],
              ),
            ),
            const SizedBox(width: 10),
            StatusChip(
              appState.connected ? 'Live' : 'Demo',
              appState.connected ? context.colors.teal : context.colors.muted,
            ),
          ],
          const SizedBox(width: AppSpacing.sm),
          const _SyncButton(),
          const SizedBox(width: AppSpacing.sm),
          const NotificationsButton(),
          const SizedBox(width: AppSpacing.md),
          _AccountButton(onLogout: onLogout),
        ],
      ),
    );
  }
}

class _SyncButton extends StatelessWidget {
  const _SyncButton();

  Future<void> _sync(BuildContext context) async {
    final messenger = ScaffoldMessenger.of(context);
    if (!await runApiAction(context, appState.refresh)) return;
    final left = appState.pendingSync;
    showNotice(
      context,
      left == 0
          ? 'Alles synchronisiert'
          : '$left Erfassungen warten noch auf die Verbindung',
      kind: NoticeKind.success,
      messenger: messenger,
    );
  }

  @override
  Widget build(BuildContext context) {
    return _HeaderButton(
      tooltip: 'Jetzt synchronisieren',
      onTap: () => _sync(context),
      child: _IconBadge(
        icon: Icons.sync,
        color: appState.online ? context.colors.green : context.colors.amber,
        badge: appState.pendingSync,
      ),
    );
  }
}

/// The bell: open vacation requests and unread notices with their count. A
/// tap on a notice marks it read and opens its visit, if it has one.
class NotificationsButton extends StatelessWidget {
  const NotificationsButton({super.key});

  @override
  Widget build(BuildContext context) => ListenableBuilder(
    listenable: appState,
    builder: (context, _) => _menu(context),
  );

  Widget _menu(BuildContext context) {
    final requests = appState.pendingAbsences;
    final showVacation = mayOpen(appState.access, '/vacation');
    final vacationRequests = showVacation ? requests : 0;
    final notices = appState.unreadNotices;
    return PopupMenuButton<String>(
      tooltip: 'Benachrichtigungen',
      position: PopupMenuPosition.under,
      onSelected: (value) {
        if (value.startsWith('/')) {
          context.go(value);
        } else if (notices.where((n) => n.id == value).firstOrNull
            case final notice?) {
          runApiAction(context, () => appState.readNotice(notice));
          if (notice.openableRoute case final route?) context.push(route);
        }
      },
      itemBuilder: (_) => [
        if (vacationRequests > 0)
          PopupMenuItem(
            value: '/vacation',
            child: ListTile(
              contentPadding: EdgeInsets.zero,
              leading: const Icon(Icons.beach_access_outlined),
              title: Text(
                requests == 1
                    ? '1 Urlaubsantrag wartet auf Freigabe'
                    : '$requests Urlaubsanträge warten auf Freigabe',
              ),
            ),
          ),
        for (final notice in notices)
          PopupMenuItem(
            value: notice.id,
            child: ListTile(
              contentPadding: EdgeInsets.zero,
              leading: Icon(
                notice.employeeId == null
                    ? Icons.event_busy_outlined
                    : Icons.event_repeat_outlined,
              ),
              title: Text(notice.text),
              subtitle: Text(switch ((
                notice.openableVisitId,
                notice.employeeId,
              )) {
                (final _?, _) => 'Tippen, um den Einsatz zu öffnen',
                (_, final _?) => 'Tippen, um die Mitarbeiterseite zu öffnen',
                _ => 'Tippen, um als gelesen zu markieren',
              }),
            ),
          ),
        if (vacationRequests == 0 && notices.isEmpty)
          const PopupMenuItem(
            enabled: false,
            child: Text('Keine neuen Benachrichtigungen'),
          ),
      ],
      child: _IconBadge(
        icon: Icons.notifications_none,
        color: context.colors.muted,
        badge: vacationRequests + notices.length,
      ),
    );
  }
}

class _AccountButton extends StatelessWidget {
  const _AccountButton({required this.onLogout});
  final VoidCallback onLogout;

  @override
  Widget build(BuildContext context) {
    return PopupMenuButton<VoidCallback>(
      tooltip: 'Konto',
      position: PopupMenuPosition.under,
      onSelected: (action) => action(),
      itemBuilder: (_) => [
        PopupMenuItem(
          enabled: false,
          child: ListTile(
            contentPadding: EdgeInsets.zero,
            title: Text(appState.userName),
            subtitle: Text(appState.role),
          ),
        ),
        const PopupMenuDivider(),
        if (mayOpen(appState.access, '/settings'))
          PopupMenuItem(
            value: () => context.go('/settings'),
            child: const ListTile(
              contentPadding: EdgeInsets.zero,
              leading: Icon(Icons.settings_outlined),
              title: Text('Einstellungen'),
            ),
          ),
        if (appState.connected)
          PopupMenuItem(
            value: () => showChangePassword(context),
            child: const ListTile(
              contentPadding: EdgeInsets.zero,
              leading: Icon(Icons.key_outlined),
              title: Text('Passwort ändern'),
            ),
          ),
        if (DarkThemeScope.of(context))
          const PopupMenuItem(enabled: false, child: AppearanceSwitch()),
        PopupMenuItem(
          value: onLogout,
          child: const ListTile(
            contentPadding: EdgeInsets.zero,
            leading: Icon(Icons.logout),
            title: Text('Abmelden'),
          ),
        ),
      ],
      child: Avatar(
        initials: initials(
          appState.userName.split(' ').first,
          appState.userName.split(' ').last,
        ),
      ),
    );
  }
}

class _HeaderButton extends StatelessWidget {
  const _HeaderButton({
    required this.tooltip,
    required this.onTap,
    required this.child,
  });
  final String tooltip;
  final VoidCallback onTap;
  final Widget child;

  @override
  Widget build(BuildContext context) {
    return Tooltip(
      message: tooltip,
      child: InkWell(onTap: onTap, borderRadius: AppRadius.md, child: child),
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
            color: context.colors.sand,
            borderRadius: AppRadius.md,
            border: Border.all(color: context.colors.border),
          ),
          child: Icon(icon, size: AppIconSize.md, color: color),
        ),
        if (badge > 0)
          Positioned(
            right: -4,
            top: -4,
            child: Container(
              padding: const EdgeInsets.symmetric(
                horizontal: AppSpacing.xs,
                vertical: 1,
              ),
              decoration: BoxDecoration(
                color: context.colors.amber,
                borderRadius: AppRadius.sm,
                border: Border.all(color: context.colors.surface, width: 1.5),
              ),
              child: Text(
                '$badge',
                style: TextStyle(
                  color: context.colors.onAccent,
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
