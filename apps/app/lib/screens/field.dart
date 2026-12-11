import 'dart:async';
import 'dart:convert';

import 'package:flutter/foundation.dart';
import 'package:flutter/material.dart';
import 'package:geolocator/geolocator.dart';
import 'package:go_router/go_router.dart';
import 'package:intl/intl.dart';
import 'package:signature/signature.dart';

import '../api_client.dart' show ApiError;
import '../api_mapping.dart' show apiDate;
import '../app_state.dart';
import '../capture.dart';
import '../filter_bar.dart' show WeekStepper;
import '../models.dart';
import '../navigation.dart';
import '../sign_out.dart';
import '../theme.dart';
import '../visit_deviation.dart';
import '../widgets.dart';
import 'notices.dart';
import 'password.dart';
import 'shell.dart' show NotificationsButton;
import 'sync_conflicts.dart';
import 'travel_signature.dart';
import 'visit_correction.dart';
import 'visit_contacts.dart';
import 'history.dart';
import 'work_day_card.dart';

void _leaveField(BuildContext context) {
  if (context.canPop()) {
    context.pop();
  } else {
    signOutAndLeave(context);
  }
}

Future<Position?> _visitPosition() async {
  if (!appState.connected) return null;
  try {
    if (!kIsWeb) {
      var permission = await Geolocator.checkPermission();
      if (permission == LocationPermission.denied) {
        permission = await Geolocator.requestPermission();
      }
      if (permission == LocationPermission.denied ||
          permission == LocationPermission.deniedForever) {
        return null;
      }
    }
    return await Geolocator.getCurrentPosition(
      locationSettings: const LocationSettings(
        accuracy: LocationAccuracy.high,
        timeLimit: Duration(seconds: 5),
      ),
    );
  } catch (_) {
    return null;
  }
}

Future<bool> _checkIn(BuildContext context, String id) =>
    runApiAction(context, () async {
      final session = appState.currentUser;
      final startedAt = DateTime.now();
      final position = await _visitPosition();
      if (!context.mounted || !identical(session, appState.currentUser)) return;
      await appState.startVisit(
        id,
        startedAt: startedAt,
        lat: position?.latitude,
        lng: position?.longitude,
        accuracy: position?.accuracy,
      );
    });

enum FieldPage {
  today('/field'),
  week('/field/week'),
  profile('/field/profile');

  const FieldPage(this.path);
  final String path;
}

/// Below this width the field app fills the screen; from here on it is shown
/// in a handset frame next to a short pitch, as a desktop preview.
const _fieldPreviewWidth = 760.0;

/// Smallest touch target a field action may have.
const _minTapTarget = 48.0;

class FieldShell extends StatelessWidget {
  const FieldShell({super.key, this.page = FieldPage.today, this.week});

  final FieldPage page;
  final DateTime? week;

  void _open(BuildContext context, FieldPage page, {DateTime? week}) {
    final location = Uri(
      path: page.path,
      queryParameters: week == null ? null : {'date': apiDate(week)},
    ).toString();
    if (context.canPop()) {
      context.replace(location);
    } else {
      context.go(location);
    }
  }

  @override
  Widget build(BuildContext context) {
    final colors = context.colors;
    return LayoutBuilder(
      builder: (context, constraints) {
        final content = _FieldContent(
          index: page.index,
          onIndex: (i) {
            if (i != page.index) _open(context, FieldPage.values[i]);
          },
          week: week,
          onWeek: (week) => _open(context, FieldPage.week, week: week),
        );
        // A phone gets the app itself, full-bleed; only a wide window shows
        // the handset frame as a preview.
        if (constraints.maxWidth < _fieldPreviewWidth) {
          return Scaffold(
            backgroundColor: colors.surface,
            body: SafeArea(child: content),
          );
        }
        final phone = Container(
          key: const Key('field-preview-frame'),
          width: 430,
          constraints: BoxConstraints(
            maxHeight: constraints.maxHeight > 32
                ? constraints.maxHeight - 32
                : constraints.maxHeight,
          ),
          decoration: BoxDecoration(
            color: colors.sand,
            borderRadius: BorderRadius.circular(30),
            border: Border.all(color: colors.fieldFrameEdge, width: 8),
            boxShadow: [
              BoxShadow(
                color: colors.shadow,
                blurRadius: 30,
                offset: const Offset(0, 16),
              ),
            ],
          ),
          clipBehavior: Clip.antiAlias,
          child: content,
        );
        return Scaffold(
          backgroundColor: colors.fieldFrame,
          body: Center(
            child: Row(
              mainAxisSize: MainAxisSize.min,
              children: [
                phone,
                const SizedBox(width: 48),
                SizedBox(
                  width: 320,
                  child: Column(
                    mainAxisSize: MainAxisSize.min,
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      const NahbarMark(),
                      const SizedBox(height: 20),
                      const Text(
                        'Die Feld-App für unterwegs.',
                        style: TextStyle(
                          color: Colors.white,
                          fontSize: 26,
                          fontWeight: FontWeight.w700,
                          height: 1.15,
                        ),
                      ),
                      const SizedBox(height: AppSpacing.md),
                      const Text(
                        'Tagesplan, Check-in per GPS, Unterschrift, Fotos und Sprachmemo – auch ohne Netz. Beim nächsten Funkloch-Ende synchronisiert die App automatisch.',
                        style: TextStyle(
                          color: Colors.white60,
                          fontSize: 13,
                          height: 1.55,
                        ),
                      ),
                      const SizedBox(height: AppSpacing.xl),
                      for (final item in [
                        ('Offline-Warteschlange', Icons.cloud_off_outlined),
                        ('Digitale Unterschrift', Icons.draw_outlined),
                        ('Nur Check-in/Check-out', Icons.my_location_outlined),
                        ('Navigation in Karten-App', Icons.map_outlined),
                      ])
                        Padding(
                          padding: const EdgeInsets.only(bottom: AppSpacing.md),
                          child: Row(
                            children: [
                              Icon(
                                item.$2,
                                color: colors.tealSoft,
                                size: AppIconSize.md,
                              ),
                              const SizedBox(width: 10),
                              Expanded(
                                child: Text(
                                  item.$1,
                                  style: const TextStyle(
                                    color: Colors.white70,
                                    fontSize: 13,
                                  ),
                                ),
                              ),
                            ],
                          ),
                        ),
                      const SizedBox(height: AppSpacing.xl),
                      OutlinedButton.icon(
                        onPressed: () => _leaveField(context),
                        icon: const Icon(
                          Icons.arrow_back,
                          size: AppIconSize.sm,
                        ),
                        label: Text(
                          context.canPop() ? 'Zurück zum Büro' : 'Abmelden',
                        ),
                        style: OutlinedButton.styleFrom(
                          foregroundColor: Colors.white,
                          side: const BorderSide(color: Colors.white24),
                        ),
                      ),
                    ],
                  ),
                ),
              ],
            ),
          ),
        );
      },
    );
  }
}

class _FieldContent extends StatelessWidget {
  const _FieldContent({
    required this.index,
    required this.onIndex,
    required this.week,
    required this.onWeek,
  });
  final int index;
  final ValueChanged<int> onIndex;
  final DateTime? week;
  final ValueChanged<DateTime> onWeek;

  @override
  Widget build(BuildContext context) {
    return AnimatedBuilder(
      animation: appState,
      builder: (context, _) {
        return Column(
          children: [
            Container(
              padding: const EdgeInsets.fromLTRB(
                18,
                AppSpacing.lg,
                18,
                AppSpacing.md,
              ),
              color: Colors.white,
              child: Column(
                children: [
                  Row(
                    children: [
                      Avatar(initials: 'SV', size: 38),
                      const SizedBox(width: 10),
                      Expanded(
                        child: Column(
                          crossAxisAlignment: CrossAxisAlignment.start,
                          children: [
                            Text(
                              appState.userName,
                              style: const TextStyle(
                                fontSize: 14,
                                fontWeight: FontWeight.w700,
                              ),
                            ),
                            Text(
                              appState.role,
                              style: const TextStyle(
                                fontSize: 11,
                                color: NahbarColors.muted,
                              ),
                            ),
                          ],
                        ),
                      ),
                      InkWell(
                        onTap: appState.connected
                            ? null
                            : () {
                                appState.setOnline(!appState.online);
                              },
                        borderRadius: AppRadius.md,
                        child: Container(
                          padding: const EdgeInsets.symmetric(
                            horizontal: 9,
                            vertical: 6,
                          ),
                          decoration: BoxDecoration(
                            color: appState.online
                                ? NahbarColors.greenSoft
                                : NahbarColors.amberSoft,
                            borderRadius: BorderRadius.circular(9),
                          ),
                          child: Row(
                            children: [
                              Icon(
                                appState.online ? Icons.wifi : Icons.wifi_off,
                                size: 13,
                                color: appState.online
                                    ? NahbarColors.green
                                    : NahbarColors.amber,
                              ),
                              const SizedBox(width: 5),
                              Text(
                                appState.online ? 'Online' : 'Offline',
                                style: TextStyle(
                                  fontSize: 10,
                                  fontWeight: FontWeight.w700,
                                  color: appState.online
                                      ? NahbarColors.green
                                      : NahbarColors.amber,
                                ),
                              ),
                            ],
                          ),
                        ),
                      ),
                      const SizedBox(width: 6),
                      Stack(
                        clipBehavior: Clip.none,
                        children: [
                          const Icon(
                            Icons.sync,
                            size: AppIconSize.lg,
                            color: NahbarColors.muted,
                          ),
                          if (appState.pendingSync > 0)
                            Positioned(
                              right: -5,
                              top: -5,
                              child: Container(
                                padding: const EdgeInsets.all(3),
                                decoration: const BoxDecoration(
                                  color: NahbarColors.amber,
                                  shape: BoxShape.circle,
                                ),
                                child: Text(
                                  '${appState.pendingSync}',
                                  style: const TextStyle(
                                    color: Colors.white,
                                    fontSize: 8,
                                    fontWeight: FontWeight.w700,
                                  ),
                                ),
                              ),
                            ),
                        ],
                      ),
                      const SizedBox(width: AppSpacing.xs),
                      const NotificationsButton(),
                    ],
                  ),
                ],
              ),
            ),
            if (!appState.online ||
                (appState.connected && appState.pendingSync > 0))
              Padding(
                padding: const EdgeInsets.symmetric(horizontal: AppSpacing.lg),
                child: WarningNotice(
                  appState.pendingSync == 0
                      ? 'Keine Verbindung zur API'
                      : appState.online
                      ? (appState.pendingSync == 1
                            ? '1 Erfassung wartet auf Synchronisation'
                            : '${appState.pendingSync} Erfassungen warten auf Synchronisation')
                      : (appState.pendingSync == 1
                            ? '1 Erfassung wartet auf Verbindung'
                            : '${appState.pendingSync} Erfassungen warten auf Verbindung'),
                  icon: appState.online ? Icons.sync : Icons.cloud_off,
                  action: appState.pendingSync == 0
                      ? null
                      : TextButton(
                          onPressed: appState.syncNow,
                          child: const Text('Sync'),
                        ),
                ),
              ),
            if (appState.conflicts.isNotEmpty) const SyncConflictBanner(),
            Expanded(
              child: SwipeSwitcher(
                onPrevious: index > 0 ? () => onIndex(index - 1) : null,
                onNext: index < 2 ? () => onIndex(index + 1) : null,
                child: switch (index) {
                  0 => PullToRefresh(
                    onRefresh: appState.refresh,
                    child: _TodayTab(),
                  ),
                  1 => _WeekTab(
                    key: ValueKey(week),
                    monday: week,
                    onWeek: onWeek,
                  ),
                  _ => _ProfileTab(),
                },
              ),
            ),
            Container(
              color: Colors.white,
              padding: const EdgeInsets.symmetric(
                vertical: AppSpacing.sm,
                horizontal: 18,
              ),
              child: Row(
                children: [
                  _BottomNavItem(
                    icon: Icons.today_outlined,
                    label: 'Heute',
                    selected: index == 0,
                    onTap: () => onIndex(0),
                  ),
                  _BottomNavItem(
                    icon: Icons.calendar_view_week_outlined,
                    label: 'Woche',
                    selected: index == 1,
                    onTap: () => onIndex(1),
                  ),
                  _BottomNavItem(
                    icon: Icons.person_outline,
                    label: 'Profil',
                    selected: index == 2,
                    onTap: () => onIndex(2),
                  ),
                ],
              ),
            ),
          ],
        );
      },
    );
  }
}

class _BottomNavItem extends StatelessWidget {
  const _BottomNavItem({
    required this.icon,
    required this.label,
    required this.selected,
    required this.onTap,
  });
  final IconData icon;
  final String label;
  final bool selected;
  final VoidCallback onTap;

  @override
  Widget build(BuildContext context) {
    final color = selected ? NahbarColors.teal : NahbarColors.muted;
    return Expanded(
      child: InkWell(
        onTap: onTap,
        borderRadius: AppRadius.md,
        child: Padding(
          padding: const EdgeInsets.symmetric(vertical: 6),
          child: Column(
            children: [
              Icon(icon, size: AppIconSize.lg, color: color),
              const SizedBox(height: 3),
              Text(
                label,
                style: TextStyle(
                  fontSize: 10,
                  fontWeight: selected ? FontWeight.w700 : FontWeight.w500,
                  color: color,
                ),
              ),
            ],
          ),
        ),
      ),
    );
  }
}

class _TodayTab extends StatelessWidget {
  @override
  Widget build(BuildContext context) {
    final published = appState.visits.where((v) => v.publishState != 'draft');
    final visits = appState.connected
        ? published
              .where(
                (visit) =>
                    DateUtils.isSameDay(visit.start, DateTime.now()) ||
                    visit.status == 'in_progress',
              )
              .toList()
        : published.toList();
    final done = visits.where((v) => v.status == 'completed').length;
    return ListView(
      padding: const EdgeInsets.all(AppSpacing.lg),
      children: [
        Row(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            const Expanded(
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Text(
                    'Heute',
                    style: TextStyle(
                      fontSize: 22,
                      fontWeight: FontWeight.w700,
                      letterSpacing: -0.4,
                    ),
                  ),
                  SizedBox(height: 2),
                  Text(
                    '6 Einsätze · 8,5 Stunden',
                    style: TextStyle(fontSize: 12, color: NahbarColors.muted),
                  ),
                ],
              ),
            ),
            Container(
              padding: const EdgeInsets.symmetric(horizontal: 10, vertical: 6),
              decoration: BoxDecoration(
                color: NahbarColors.tealSoft,
                borderRadius: AppRadius.md,
              ),
              child: Text(
                '$done / ${visits.length} erledigt',
                style: const TextStyle(
                  fontSize: 11,
                  fontWeight: FontWeight.w700,
                  color: NahbarColors.teal,
                ),
              ),
            ),
          ],
        ),
        const SizedBox(height: 14),
        if (appState.currentUser?.employeeId != null &&
            appState.can('einsaetze.durchfuehren')) ...[
          const WorkDayCard(),
          const SizedBox(height: 10),
        ],
        const NoticeList(),
        const TravelSignatureCards(),
        if (visits.isEmpty)
          const Text(
            'Für heute sind keine Einsätze geplant.',
            style: AppText.small,
          ),
        for (final v in visits) ...[
          _FieldVisitCard(key: ValueKey(v.id), visit: v),
          const SizedBox(height: 10),
        ],
        if (!appState.connected)
          Container(
            padding: const EdgeInsets.all(14),
            decoration: BoxDecoration(
              color: Colors.white,
              borderRadius: BorderRadius.circular(14),
              border: Border.all(color: NahbarColors.border),
            ),
            child: const Row(
              children: [
                Icon(
                  Icons.route_outlined,
                  size: AppIconSize.md,
                  color: NahbarColors.teal,
                ),
                SizedBox(width: 9),
                Expanded(
                  child: Text(
                    'Nächster Weg: 3,8 km · ca. 9 Minuten mit dem Rad',
                    style: TextStyle(fontSize: 11.5, color: NahbarColors.muted),
                  ),
                ),
                Icon(
                  Icons.chevron_right,
                  size: AppIconSize.md,
                  color: NahbarColors.muted,
                ),
              ],
            ),
          ),
      ],
    );
  }
}

class _FieldVisitCard extends StatefulWidget {
  const _FieldVisitCard({super.key, required this.visit});
  final Visit visit;

  @override
  State<_FieldVisitCard> createState() => _FieldVisitCardState();
}

class _FieldVisitCardState extends State<_FieldVisitCard> {
  Visit get visit => widget.visit;
  bool _checkingIn = false;

  @override
  Widget build(BuildContext context) {
    final (:label, :color) = visitStatusStyle(visit.status);
    return InkWell(
      onTap: () => context.push('/visits/${visit.id}'),
      borderRadius: BorderRadius.circular(16),
      child: Container(
        padding: const EdgeInsets.all(14),
        decoration: BoxDecoration(
          color: Colors.white,
          borderRadius: BorderRadius.circular(16),
          border: Border.all(color: NahbarColors.border),
        ),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Row(
              children: [
                Flexible(
                  child: Container(
                    padding: const EdgeInsets.symmetric(
                      horizontal: 7,
                      vertical: AppSpacing.xs,
                    ),
                    decoration: BoxDecoration(
                      color: color.withValues(alpha: 0.1),
                      borderRadius: BorderRadius.circular(6),
                    ),
                    child: Text(
                      '${timeDe(visit.start)} – ${timeDe(visit.end)} · ${minutesDe(visit.minutes)}',
                      style: TextStyle(
                        fontSize: 10.5,
                        fontWeight: FontWeight.w700,
                        color: color,
                      ),
                    ),
                  ),
                ),
                const SizedBox(width: AppSpacing.sm),
                Expanded(
                  child: Align(
                    alignment: Alignment.centerRight,
                    child: Wrap(
                      alignment: WrapAlignment.end,
                      spacing: AppSpacing.sm,
                      runSpacing: AppSpacing.xs,
                      children: [
                        if (visit.publishState == 'changed')
                          const StatusChip('Geändert', NahbarColors.amber),
                        StatusChip(label, color),
                      ],
                    ),
                  ),
                ),
              ],
            ),
            const SizedBox(height: 10),
            Row(
              children: [
                Avatar.client(
                  clientId: visit.clientId ?? '',
                  initials: initials(
                    visit.clientName.split(' ').first,
                    visit.clientName.split(' ').last,
                  ),
                  hasPhoto: visit.clientHasPhoto && visit.clientId != null,
                  photoVersion: visit.clientPhotoVersion,
                  size: 36,
                ),
                const SizedBox(width: 9),
                Expanded(
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      Text(
                        visit.clientName,
                        style: const TextStyle(
                          fontSize: 14,
                          fontWeight: FontWeight.w700,
                        ),
                      ),
                      Text(
                        visit.serviceName,
                        style: const TextStyle(
                          fontSize: 11,
                          color: NahbarColors.muted,
                        ),
                      ),
                      _PartnerNote(visit),
                    ],
                  ),
                ),
              ],
            ),
            const SizedBox(height: AppSpacing.sm),
            Row(
              children: [
                const Icon(
                  Icons.location_on_outlined,
                  size: 14,
                  color: NahbarColors.muted,
                ),
                const SizedBox(width: AppSpacing.xs),
                Expanded(
                  child: Text(
                    visit.address,
                    style: const TextStyle(
                      fontSize: 10.5,
                      color: NahbarColors.muted,
                    ),
                  ),
                ),
              ],
            ),
            if (_hasHints(visit)) _VisitHints(visit),
            const SizedBox(height: AppSpacing.sm),
            if (visit.status == 'planned' || visit.status == 'in_progress')
              SizedBox(
                width: double.infinity,
                child: FilledButton(
                  onPressed: _checkingIn || appState.saving(visit.id)
                      ? null
                      : () async {
                          if (visit.status == 'planned') {
                            setState(() => _checkingIn = true);
                            await _checkIn(context, visit.id);
                            if (mounted) setState(() => _checkingIn = false);
                          } else {
                            context.push('/visits/${visit.id}');
                          }
                        },
                  style: FilledButton.styleFrom(
                    padding: const EdgeInsets.symmetric(vertical: 11),
                    backgroundColor: visit.status == 'in_progress'
                        ? NahbarColors.amber
                        : NahbarColors.teal,
                  ),
                  child: Text(
                    visit.status == 'in_progress'
                        ? 'Einsatz beenden'
                        : 'Einsatz starten',
                  ),
                ),
              )
            else
              Row(
                children: [
                  Icon(
                    visit.status == 'completed'
                        ? Icons.check_circle
                        : Icons.event_busy_outlined,
                    size: 15,
                    color: color,
                  ),
                  const SizedBox(width: 5),
                  Expanded(
                    child: Text(switch (visit.status) {
                      'completed' when appState.hasPendingCapture(visit.id) =>
                        'Wartet auf Synchronisation',
                      'completed' when visit.signature => 'Unterschrieben',
                      _ => label,
                    }, style: TextStyle(fontSize: 10.5, color: color)),
                  ),
                  TextButton(
                    onPressed: () => context.push('/visits/${visit.id}'),
                    style: TextButton.styleFrom(
                      minimumSize: const Size(_minTapTarget, _minTapTarget),
                      tapTargetSize: MaterialTapTargetSize.padded,
                    ),
                    child: const Text(
                      'Details',
                      style: TextStyle(fontSize: 10.5),
                    ),
                  ),
                ],
              ),
          ],
        ),
      ),
    );
  }
}

class _WeekTab extends StatefulWidget {
  const _WeekTab({super.key, this.monday, required this.onWeek});

  final DateTime? monday;
  final ValueChanged<DateTime> onWeek;

  @override
  State<_WeekTab> createState() => _WeekTabState();
}

class _WeekTabState extends State<_WeekTab> {
  late final _monday = widget.monday ?? AppState.currentMonday();
  bool _stale = false;

  String get _title {
    final weeks = (_monday.difference(AppState.currentMonday()).inHours / 168)
        .round();
    return switch (weeks) {
      0 => 'Diese Woche',
      1 => 'Nächste Woche',
      -1 => 'Letzte Woche',
      _ => 'Woche ab ${dateShort(_monday)}',
    };
  }

  @override
  void initState() {
    super.initState();
    WidgetsBinding.instance.addPostFrameCallback((_) => _load());
  }

  Future<void> _load() async {
    try {
      await appState.loadWeekVisits(_monday);
      if (mounted && _stale) setState(() => _stale = false);
    } catch (_) {
      if (mounted) setState(() => _stale = true);
    }
  }

  /// The full reload replaces the visits with the default range, so the
  /// shown week is fetched again afterwards.
  Future<void> _refresh() async {
    await appState.refresh();
    await _load();
  }

  String get _range {
    final sunday = DateTime(_monday.year, _monday.month, _monday.day + 6);
    final month = DateFormat('MMMM', 'de_DE');
    if (sunday.month == _monday.month) {
      return '${_monday.day}. – ${sunday.day}. ${month.format(sunday)}';
    }
    final day = DateFormat('d. MMMM', 'de_DE');
    return '${day.format(_monday)} – ${day.format(sunday)}';
  }

  @override
  Widget build(BuildContext context) {
    final end = DateTime(_monday.year, _monday.month, _monday.day + 7);
    final weekVisits = appState.visits
        .where(
          (v) =>
              v.publishState != 'draft' &&
              !v.start.isBefore(_monday) &&
              v.start.isBefore(end),
        )
        .toList();
    final days = <int, List<Visit>>{};
    for (final v in weekVisits) {
      days.putIfAbsent(v.start.weekday, () => []).add(v);
    }
    return PullToRefresh(
      onRefresh: _refresh,
      child: ListView(
        padding: const EdgeInsets.all(AppSpacing.lg),
        children: [
          Row(
            children: [
              Expanded(
                child: Text(
                  _title,
                  style: const TextStyle(
                    fontSize: 22,
                    fontWeight: FontWeight.w700,
                    letterSpacing: -0.4,
                  ),
                ),
              ),
              WeekStepper(week: _monday, onChanged: widget.onWeek),
            ],
          ),
          const SizedBox(height: 2),
          Text(
            '$_range · ${_summary(weekVisits)}',
            style: const TextStyle(fontSize: 12, color: NahbarColors.muted),
          ),
          const SizedBox(height: 14),
          if (_stale)
            const Padding(
              padding: EdgeInsets.only(bottom: 10),
              child: Text(
                'Aktualisierung fehlgeschlagen – letzter Stand wird angezeigt.',
                style: TextStyle(fontSize: 11, color: NahbarColors.amber),
              ),
            ),
          _PlanState(weekVisits),
          const SizedBox(height: 10),
          for (final weekday in days.keys.toList()..sort())
            _WeekDayCard(
              date: _monday.add(Duration(days: weekday - 1)),
              visits: days[weekday]!,
            ),
        ],
      ),
    );
  }
}

/// Says whether the shown week is the binding plan and since when, or that
/// it is not published yet. Drafts never reach this list.
class _PlanState extends StatelessWidget {
  const _PlanState(this.visits);
  final List<Visit> visits;

  @override
  Widget build(BuildContext context) {
    if (visits.isEmpty) {
      return const Row(
        children: [
          Icon(
            Icons.hourglass_empty,
            size: AppIconSize.sm,
            color: NahbarColors.muted,
          ),
          SizedBox(width: 6),
          Expanded(
            child: Text('Plan noch nicht veröffentlicht', style: AppText.small),
          ),
        ],
      );
    }
    final published = visits
        .map((v) => v.publishedAt)
        .nonNulls
        .fold<DateTime?>(null, (a, b) => a == null || b.isAfter(a) ? b : a);
    return Row(
      children: [
        const Icon(
          Icons.verified_outlined,
          size: AppIconSize.sm,
          color: NahbarColors.teal,
        ),
        const SizedBox(width: 6),
        Expanded(
          child: Text(
            published == null
                ? 'Verbindlicher Plan'
                : 'Verbindlicher Plan, veröffentlicht am ${weekdayDe(published)}, ${timeDe(published)} Uhr',
            style: AppText.label.copyWith(color: NahbarColors.teal),
          ),
        ),
      ],
    );
  }
}

String _summary(List<Visit> list) {
  final minutes = list.fold(
    0,
    (sum, v) => sum + v.end.difference(v.start).inMinutes,
  );
  return '${list.length} ${list.length == 1 ? 'Einsatz' : 'Einsätze'} · ${hours(minutes / 60)}';
}

class _WeekDayCard extends StatelessWidget {
  const _WeekDayCard({required this.date, required this.visits});
  final DateTime date;
  final List<Visit> visits;

  @override
  Widget build(BuildContext context) {
    final name = weekdayDe(date);
    return Padding(
      padding: const EdgeInsets.only(bottom: 10),
      child: Container(
        padding: const EdgeInsets.all(AppSpacing.md),
        decoration: BoxDecoration(
          color: Colors.white,
          borderRadius: BorderRadius.circular(14),
          border: Border.all(color: NahbarColors.border),
        ),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Row(
              children: [
                Container(
                  width: 44,
                  height: 44,
                  alignment: Alignment.center,
                  decoration: BoxDecoration(
                    color: NahbarColors.tealSoft,
                    borderRadius: AppRadius.md,
                  ),
                  child: Text(
                    name.substring(0, 2).toUpperCase(),
                    style: const TextStyle(
                      fontSize: 11,
                      fontWeight: FontWeight.w800,
                      color: NahbarColors.teal,
                    ),
                  ),
                ),
                const SizedBox(width: 10),
                Expanded(
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      Text(
                        name,
                        style: const TextStyle(
                          fontSize: 12.5,
                          fontWeight: FontWeight.w600,
                        ),
                      ),
                      Text(
                        '${dateShort(date)} · ${_summary(visits)}',
                        style: const TextStyle(
                          fontSize: 10.5,
                          color: NahbarColors.muted,
                        ),
                      ),
                    ],
                  ),
                ),
              ],
            ),
            for (final v in visits) _WeekVisitRow(visit: v),
          ],
        ),
      ),
    );
  }
}

/// „mit Sandra Koch“ under a double-staffed visit, or „2. Kraft fehlt“ while the
/// second seat is open. Nothing for a visit one carer serves alone.
class _PartnerNote extends StatelessWidget {
  const _PartnerNote(this.visit);
  final Visit visit;

  @override
  Widget build(BuildContext context) {
    if (visit.partnerNote.isEmpty) return const SizedBox.shrink();
    return Text(
      visit.partnerNote,
      style: AppText.small.copyWith(
        color: visit.partnerMissing ? NahbarColors.amber : NahbarColors.muted,
        fontWeight: visit.partnerMissing ? FontWeight.w700 : null,
      ),
    );
  }
}

class _WeekVisitRow extends StatelessWidget {
  const _WeekVisitRow({required this.visit});
  final Visit visit;

  @override
  Widget build(BuildContext context) {
    return InkWell(
      onTap: () => context.push('/visits/${visit.id}'),
      borderRadius: AppRadius.sm,
      child: Padding(
        padding: const EdgeInsets.only(top: 10),
        child: Row(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            SizedBox(
              width: 84,
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Text(
                    '${timeDe(visit.start)} – ${timeDe(visit.end)}',
                    style: const TextStyle(
                      fontSize: 11,
                      fontWeight: FontWeight.w700,
                      color: NahbarColors.teal,
                    ),
                  ),
                  Text(minutesDe(visit.minutes), style: AppText.small),
                ],
              ),
            ),
            Expanded(
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Text(
                    visit.clientName,
                    style: const TextStyle(
                      fontSize: 12.5,
                      fontWeight: FontWeight.w600,
                    ),
                  ),
                  Text(
                    visit.serviceName,
                    style: const TextStyle(
                      fontSize: 10.5,
                      color: NahbarColors.muted,
                    ),
                  ),
                  if (visit.address.isNotEmpty)
                    Text(visit.address, style: AppText.small),
                  _PartnerNote(visit),
                  if (visit.teamHint.isNotEmpty)
                    Padding(
                      padding: const EdgeInsets.only(top: AppSpacing.xs),
                      child: Text(visit.teamHint, style: AppText.small),
                    ),
                  if (visit.publishState == 'changed')
                    const Padding(
                      padding: EdgeInsets.only(top: AppSpacing.xs),
                      child: StatusChip('Geändert', NahbarColors.amber),
                    ),
                ],
              ),
            ),
            if (visit.status == 'completed')
              const Icon(
                Icons.check_circle,
                size: AppIconSize.sm,
                color: NahbarColors.green,
              ),
          ],
        ),
      ),
    );
  }
}

class _ProfileTab extends StatelessWidget {
  @override
  Widget build(BuildContext context) {
    return ListView(
      padding: const EdgeInsets.all(AppSpacing.lg),
      children: [
        Container(
          padding: const EdgeInsets.all(18),
          decoration: BoxDecoration(
            color: Colors.white,
            borderRadius: BorderRadius.circular(16),
            border: Border.all(color: NahbarColors.border),
          ),
          child: Column(
            children: [
              const Avatar(initials: 'SV', size: 58),
              const SizedBox(height: AppSpacing.sm),
              Text(
                appState.userName,
                style: const TextStyle(
                  fontSize: 16,
                  fontWeight: FontWeight.w700,
                ),
              ),
              const Text(
                'Betreuungskraft · Team Düsseldorf',
                style: TextStyle(fontSize: 11, color: NahbarColors.muted),
              ),
              const Divider(height: 24),
              const InfoRow(
                label: 'Wochenstunden',
                value: '30,0 h',
                icon: Icons.schedule_outlined,
              ),
              const InfoRow(
                label: 'Resturlaub',
                value: '22 Tage',
                icon: Icons.beach_access_outlined,
              ),
              const InfoRow(
                label: 'Qualifikation',
                value: 'Basisqualifikation, § 53c',
                icon: Icons.workspace_premium_outlined,
              ),
            ],
          ),
        ),
        const SizedBox(height: AppSpacing.md),
        Container(
          padding: const EdgeInsets.all(14),
          decoration: BoxDecoration(
            color: Colors.white,
            borderRadius: BorderRadius.circular(14),
            border: Border.all(color: NahbarColors.border),
          ),
          child: Row(
            children: [
              const Icon(
                Icons.security_outlined,
                size: AppIconSize.md,
                color: NahbarColors.teal,
              ),
              const SizedBox(width: 9),
              const Expanded(
                child: Text(
                  'Standort nur bei Check-in und Check-out. Keine Hintergrundverfolgung.',
                  style: TextStyle(
                    fontSize: 11,
                    color: NahbarColors.muted,
                    height: 1.4,
                  ),
                ),
              ),
            ],
          ),
        ),
        const SizedBox(height: AppSpacing.md),
        if (DarkThemeScope.of(context)) ...[
          const AppearanceSwitch(),
          const SizedBox(height: AppSpacing.md),
        ],
        if (appState.connected) ...[
          OutlinedButton.icon(
            onPressed: () => showChangePassword(context),
            icon: const Icon(Icons.key_outlined, size: AppIconSize.sm),
            label: const Text('Passwort ändern'),
          ),
          const SizedBox(height: AppSpacing.sm),
        ],
        OutlinedButton.icon(
          onPressed: () => _leaveField(context),
          icon: const Icon(Icons.arrow_back, size: AppIconSize.sm),
          label: Text(context.canPop() ? 'Zurück zum Büro' : 'Abmelden'),
        ),
      ],
    );
  }
}

/// Longest Besonderheit the API accepts.
const _maxBesonderheit = 500;

/// Whether a visit carries anything to show above "Einsatz starten".
bool _hasHints(Visit visit) =>
    visit.careHints.isNotEmpty ||
    visit.teamHint.isNotEmpty ||
    !visit.intake.isEmpty;

/// What a carer reads before starting: the notes of the office and what was
/// agreed at the Erstgespräch (directions, tasks, agreements, health notes).
class _VisitHints extends StatelessWidget {
  const _VisitHints(this.visit);
  final Visit visit;

  @override
  Widget build(BuildContext context) {
    final intake = visit.intake;
    final office = [
      if (visit.teamHintBy.isNotEmpty) firstNameOf(visit.teamHintBy),
      if (visit.teamHintAt != null) dateTimeDe(visit.teamHintAt!),
    ].join(', ');
    final notes = <(String, String, String)>[
      ('Besonderheiten des Kunden', visit.careHints, ''),
      ('Wegbeschreibung', intake.directions, ''),
      (
        'Aufgaben',
        [
          intake.tasks.join(', '),
          intake.tasksNote,
        ].where((text) => text.isNotEmpty).join('\n'),
        '',
      ),
      ('Absprachen', intake.agreements, ''),
      (
        'Gesundheitliche Besonderheiten',
        [
          intake.healthNotes.join(', '),
          intake.healthNote,
        ].where((text) => text.isNotEmpty).join('\n'),
        '',
      ),
      ('Besonderheit vom Büro', visit.teamHint, office),
    ].where((note) => note.$2.isNotEmpty).toList();
    return Container(
      margin: const EdgeInsets.symmetric(vertical: AppSpacing.sm),
      padding: const EdgeInsets.all(AppSpacing.md),
      decoration: BoxDecoration(
        color: NahbarColors.amber.withValues(alpha: 0.12),
        borderRadius: AppRadius.md,
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          for (final (index, (label, text, byline)) in notes.indexed) ...[
            if (index > 0) const SizedBox(height: AppSpacing.sm),
            Text(label, style: AppText.label),
            Text(text),
            if (byline.isNotEmpty) Text(byline, style: AppText.small),
          ],
        ],
      ),
    );
  }
}

/// The carer's own Besonderheit of a visit: a field with quick picks and a
/// save button, open while the visit runs or is done and the office has not
/// reviewed it yet.
class _BesonderheitInput extends StatelessWidget {
  const _BesonderheitInput({
    required this.visit,
    required this.controller,
    required this.busy,
    required this.onSave,
  });
  final Visit visit;
  final TextEditingController controller;
  final bool busy;
  final VoidCallback onSave;

  @override
  Widget build(BuildContext context) {
    final reviewed = visit.reviewedAt != null;
    final started =
        visit.status == 'in_progress' || visit.status == 'completed';
    final open = started && !reviewed;
    final carer = visit.employeeName.trim().isEmpty
        ? ''
        : firstNameOf(visit.employeeName);
    final lockedNote = reviewed
        ? '${visit.reviewedBy.isEmpty ? 'Das Büro' : firstNameOf(visit.reviewedBy)} '
              'hat den Einsatz geprüft.'
        : 'Möglich, sobald der Einsatz läuft.';
    final byline = [
      if (visit.notesBy.isNotEmpty) firstNameOf(visit.notesBy),
      if (visit.notesAt != null) dateTimeDe(visit.notesAt!),
    ].join(', ');
    void pick(QuickPick pick) {
      final next = pick.appendTo(controller.text);
      final text = next.length > _maxBesonderheit
          ? next.substring(0, _maxBesonderheit)
          : next;
      controller.value = TextEditingValue(
        text: text,
        selection: TextSelection.collapsed(offset: text.length),
      );
    }

    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Text(
          carer.isEmpty ? 'Meine Besonderheit' : 'Besonderheit von $carer',
          style: AppText.label,
        ),
        const SizedBox(height: 6),
        TextField(
          controller: controller,
          enabled: open && !busy,
          maxLines: 3,
          maxLength: _maxBesonderheit,
          decoration: const InputDecoration(
            hintText: 'z. B. Arztfahrt, Einkauf, Begleitung …',
          ),
        ),
        if (byline.isNotEmpty) Text(byline, style: AppText.small),
        const SizedBox(height: AppSpacing.sm),
        QuickPickChips(
          enabled: open && !busy,
          onPick: pick,
          picks: [
            const QuickPick('Arztfahrt'),
            const QuickPick('Einkauf'),
            const QuickPick('Begleitung'),
            if (visit.teamHint.isNotEmpty)
              QuickPick('Wie vom Büro vermerkt', 'Erledigt: ${visit.teamHint}'),
          ],
        ),
        if (!open) ...[
          const SizedBox(height: AppSpacing.sm),
          Text(lockedNote, style: AppText.small),
        ] else ...[
          const SizedBox(height: AppSpacing.sm),
          Align(
            alignment: Alignment.centerRight,
            child: OutlinedButton(
              onPressed: busy ? null : onSave,
              child: Text(busy ? 'Wird gespeichert …' : 'Speichern'),
            ),
          ),
        ],
      ],
    );
  }
}

class VisitDetailPage extends StatefulWidget {
  const VisitDetailPage({super.key, required this.visitId});
  final String visitId;

  @override
  State<VisitDetailPage> createState() => _VisitDetailPageState();
}

class _VisitDetailPageState extends State<VisitDetailPage> {
  Visit get visit => appState.visits.firstWhere((v) => v.id == widget.visitId);
  bool _saving = false;
  final _notes = TextEditingController();
  final _signature = SignatureController(
    penStrokeWidth: 3,
    penColor: NahbarColors.ink,
  );
  Timer? _timer;
  Duration _elapsed = const Duration(minutes: 42, seconds: 18);
  bool _busy = false;
  bool _recording = false;
  Timer? _voiceLimit;

  @override
  void initState() {
    super.initState();
    _notes.text = visit.notes;
    WidgetsBinding.instance.addPostFrameCallback((_) async {
      if (!mounted || !appState.online) return;
      try {
        await appState.loadAttachments(widget.visitId);
      } on ApiError {
        // A failed attachment lookup must leave the capture form usable.
      }
      if (mounted) setState(() {});
    });
    if (appState.connected) _elapsed = Duration.zero;
    _timer = Timer.periodic(const Duration(seconds: 1), (_) {
      if (mounted) setState(() => _elapsed += const Duration(seconds: 1));
    });
  }

  @override
  void dispose() {
    _timer?.cancel();
    _voiceLimit?.cancel();
    if (_recording) captureSource.stopVoice();
    _notes.dispose();
    _signature.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final elapsed = appState.connected
        ? (visit.actualStart == null
              ? Duration.zero
              : (visit.actualEnd ?? DateTime.now()).difference(
                  visit.actualStart!,
                ))
        : _elapsed;
    final running = visit.status == 'in_progress';
    final status = visitStatusStyle(visit.status);
    return Scaffold(
      backgroundColor: NahbarColors.sand,
      appBar: AppBar(
        backgroundColor: Colors.white,
        elevation: 0,
        leading: IconButton(
          tooltip: 'Zurück',
          onPressed: () =>
              context.canPop() ? context.pop() : context.go('/field'),
          icon: const Icon(Icons.arrow_back),
        ),
        title: Text(
          visit.clientName,
          style: const TextStyle(fontSize: 16, fontWeight: FontWeight.w700),
        ),
        actions: [
          VisitCorrectionMenu(
            visit,
            onChanged: () {
              if (mounted) setState(() {});
            },
          ),
          Padding(
            padding: const EdgeInsets.only(right: 14),
            child: StatusChip(status.label, status.color),
          ),
        ],
      ),
      body: HistoryTabs(
        entity: 'visit',
        entityId: visit.id,
        overview: ListView(
          padding: const EdgeInsets.all(AppSpacing.lg),
          children: [
            if (appState.hasPendingCapture(visit.id)) ...[
              const WarningNotice(
                'Lokal gespeichert. Wartet auf Synchronisation.',
                icon: Icons.sync,
              ),
              const SizedBox(height: AppSpacing.md),
            ],
            if (_hasHints(visit)) _VisitHints(visit),
            Container(
              padding: const EdgeInsets.all(18),
              decoration: BoxDecoration(
                gradient: const LinearGradient(
                  colors: [NahbarColors.tealDark, NahbarColors.teal],
                ),
                borderRadius: AppRadius.xl,
              ),
              child: Column(
                children: [
                  Text(
                    switch (visit.status) {
                      'in_progress' => 'Einsatz läuft',
                      'completed' => 'Einsatz abgeschlossen',
                      'cancelled' => 'Einsatz abgesagt',
                      'missed' => 'Einsatz nicht stattgefunden',
                      _ => 'Bereit zum Start',
                    },
                    style: const TextStyle(
                      color: Colors.white70,
                      fontSize: 11,
                      fontWeight: FontWeight.w600,
                    ),
                  ),
                  const SizedBox(height: 6),
                  Text(
                    _formatDuration(elapsed),
                    style: const TextStyle(
                      color: Colors.white,
                      fontSize: 38,
                      fontWeight: FontWeight.w700,
                      letterSpacing: 1,
                    ),
                  ),
                  const SizedBox(height: AppSpacing.xs),
                  Text(
                    '${visit.serviceName} · Check-in 10:30 Uhr',
                    style: const TextStyle(color: Colors.white60, fontSize: 11),
                  ),
                  const SizedBox(height: 14),
                  Row(
                    children: [
                      Expanded(
                        child: OutlinedButton.icon(
                          onPressed: _navigate,
                          icon: const Icon(
                            Icons.map_outlined,
                            size: AppIconSize.sm,
                          ),
                          label: const Text('Navigation'),
                          style: OutlinedButton.styleFrom(
                            foregroundColor: Colors.white,
                            side: const BorderSide(color: Colors.white30),
                          ),
                        ),
                      ),
                      if (visit.status == 'planned') ...[
                        const SizedBox(width: AppSpacing.sm),
                        Expanded(
                          child: FilledButton.icon(
                            onPressed: _saving
                                ? null
                                : () async {
                                    setState(() => _saving = true);
                                    await _checkIn(context, visit.id);
                                    if (mounted) {
                                      setState(() => _saving = false);
                                    }
                                  },
                            icon: const Icon(
                              Icons.play_arrow,
                              size: AppIconSize.md,
                            ),
                            label: const Text('Einsatz starten'),
                            style: FilledButton.styleFrom(
                              backgroundColor: Colors.white,
                              foregroundColor: NahbarColors.teal,
                            ),
                          ),
                        ),
                      ],
                    ],
                  ),
                ],
              ),
            ),
            const SizedBox(height: AppSpacing.md),
            Container(
              padding: const EdgeInsets.all(14),
              decoration: BoxDecoration(
                color: Colors.white,
                borderRadius: BorderRadius.circular(14),
                border: Border.all(color: NahbarColors.border),
              ),
              child: Column(
                children: [
                  InfoRow(
                    label: 'Adresse',
                    value: visit.address,
                    icon: Icons.location_on_outlined,
                  ),
                  InfoRow(
                    label: 'Zeitfenster',
                    value:
                        '${dateDe(visit.start)} · ${timeDe(visit.start)} – ${timeDe(visit.end)} · ${minutesDe(visit.minutes)}',
                    icon: Icons.schedule_outlined,
                  ),
                  InfoRow(
                    label: 'Leistung',
                    value: visit.serviceName,
                    icon: Icons.volunteer_activism_outlined,
                  ),
                  if (visit.partnerNote.isNotEmpty)
                    InfoRow(
                      label: 'Zweite Kraft',
                      value: visit.partnerNote,
                      icon: Icons.group_outlined,
                    ),
                  ...visitCorrectionRows(visit),
                ],
              ),
            ),
            const SizedBox(height: AppSpacing.md),
            if (visit.clientPhone.isNotEmpty || visit.clientContacts.isNotEmpty)
              VisitContacts(visit),
            Container(
              padding: const EdgeInsets.all(14),
              decoration: BoxDecoration(
                color: Colors.white,
                borderRadius: BorderRadius.circular(14),
                border: Border.all(color: NahbarColors.border),
              ),
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  _BesonderheitInput(
                    visit: visit,
                    controller: _notes,
                    busy: _noteSaving,
                    onSave: _saveNotes,
                  ),
                  const SizedBox(height: 10),
                  Row(
                    children: [
                      Expanded(
                        child: _AttachButton(
                          icon: Icons.photo_camera_outlined,
                          label: 'Foto',
                          onTap: _busy || !_canAttach ? null : _attachPhoto,
                        ),
                      ),
                      const SizedBox(width: AppSpacing.sm),
                      Expanded(
                        child: _AttachButton(
                          icon: _recording
                              ? Icons.stop_circle_outlined
                              : Icons.mic_none_outlined,
                          label: _recording ? 'Aufnahme beenden' : 'Sprachmemo',
                          highlight: _recording,
                          onTap: (_busy && !_recording) || !_canAttach
                              ? null
                              : _toggleVoice,
                        ),
                      ),
                    ],
                  ),
                  const SizedBox(height: AppSpacing.sm),
                  Text(
                    _attachmentSummary(),
                    style: const TextStyle(
                      fontSize: 11,
                      color: NahbarColors.muted,
                    ),
                  ),
                ],
              ),
            ),
            const SizedBox(height: AppSpacing.md),
            Container(
              padding: const EdgeInsets.all(14),
              decoration: BoxDecoration(
                color: Colors.white,
                borderRadius: BorderRadius.circular(14),
                border: Border.all(color: NahbarColors.border),
              ),
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  const Wrap(
                    alignment: WrapAlignment.spaceBetween,
                    crossAxisAlignment: WrapCrossAlignment.center,
                    spacing: AppSpacing.sm,
                    children: [
                      Text('Unterschrift', style: AppText.label),
                      Text(
                        'Kunde oder bevollmächtigte Person',
                        style: TextStyle(
                          fontSize: 10,
                          color: NahbarColors.muted,
                        ),
                      ),
                    ],
                  ),
                  const SizedBox(height: AppSpacing.sm),
                  if (visit.status == 'completed')
                    CapturedSignature(visit.signatureData)
                  else ...[
                    Container(
                      height: 150,
                      decoration: BoxDecoration(
                        color: NahbarColors.paper,
                        borderRadius: AppRadius.md,
                        border: Border.all(color: NahbarColors.border),
                      ),
                      child: Signature(
                        controller: _signature,
                        backgroundColor: Colors.transparent,
                      ),
                    ),
                    const SizedBox(height: 6),
                    Row(
                      children: [
                        TextButton.icon(
                          onPressed: () => _signature.clear(),
                          icon: const Icon(Icons.refresh, size: 14),
                          label: const Text(
                            'Löschen',
                            style: TextStyle(fontSize: 11),
                          ),
                        ),
                        const Expanded(
                          child: Text(
                            'Mit dem Finger unterschreiben',
                            textAlign: TextAlign.end,
                            style: TextStyle(
                              fontSize: 10,
                              color: NahbarColors.muted,
                            ),
                          ),
                        ),
                      ],
                    ),
                  ],
                ],
              ),
            ),
            const SizedBox(height: AppSpacing.lg),
            FilledButton.icon(
              onPressed:
                  _saving ||
                      _busy ||
                      _recording ||
                      (appState.connected
                          ? !running
                          : visit.status == 'completed')
                  ? null
                  : () async {
                      final live = appState.connected;
                      final stoppedAt = DateTime.now();
                      final deviation = live
                          ? deviationAt(visit, stoppedAt)
                          : null;
                      String? deviationComment;
                      if (deviation != null &&
                          needsDeviationComment(deviation)) {
                        deviationComment = await askDeviationComment(
                          context,
                          deviationMinutes: deviation,
                        );
                        if (deviationComment == null || !context.mounted) {
                          return;
                        }
                      }
                      setState(() => _saving = true);
                      final session = appState.currentUser;
                      final saved = await runApiAction(context, () async {
                        final signature = live && _signature.isNotEmpty
                            ? await _signature.toPngBytes()
                            : null;
                        final position = await _visitPosition();
                        if (!mounted ||
                            !identical(session, appState.currentUser)) {
                          return;
                        }
                        await appState.completeVisit(
                          visit.id,
                          notes: _notes.text,
                          signatureData: signature == null
                              ? null
                              : 'data:image/png;base64,${base64Encode(signature)}',
                          deviationComment: deviationComment,
                          stoppedAt: stoppedAt,
                          lat: position?.latitude,
                          lng: position?.longitude,
                          accuracy: position?.accuracy,
                        );
                      });
                      if (!context.mounted) return;
                      setState(() => _saving = false);
                      if (saved) {
                        showNotice(
                          context,
                          appState.hasPendingCapture(visit.id)
                              ? 'Einsatz abgeschlossen und zur Synchronisation vorgemerkt.'
                              : 'Einsatz abgeschlossen.',
                          kind: NoticeKind.success,
                        );
                        context.canPop() ? context.pop() : context.go('/field');
                      }
                    },
              icon: const Icon(Icons.check_circle_outline, size: 19),
              label: Text(
                _saving
                    ? 'Wird gespeichert …'
                    : visit.status == 'completed'
                    ? 'Bereits abgeschlossen'
                    : 'Einsatz abschließen',
              ),
              style: FilledButton.styleFrom(
                padding: const EdgeInsets.symmetric(vertical: 15),
              ),
            ),
            const SizedBox(height: AppSpacing.sm),
            const Text(
              'Beim Abschluss werden Zeitstempel und – falls verfügbar – der aktuelle Standort gespeichert. Es findet keine dauerhafte Standortverfolgung statt.',
              style: TextStyle(
                fontSize: 10,
                color: NahbarColors.muted,
                height: 1.4,
              ),
              textAlign: TextAlign.center,
            ),
            const SizedBox(height: 20),
          ],
        ),
      ),
    );
  }

  Future<void> _navigate() async {
    if (!await openNavigation(visit.address) && mounted) {
      showNotice(
        context,
        'Es konnte keine Karten-App geöffnet werden.',
        kind: NoticeKind.error,
      );
    }
  }

  /// A running visit or a finished one can take files; a planned one cannot,
  /// because the server refuses attachments before the check-in.
  bool _noteSaving = false;

  Future<void> _saveNotes() async {
    setState(() => _noteSaving = true);
    final saved = await runApiAction(
      context,
      () => appState.saveVisitNotes(visit.id, _notes.text),
    );
    if (!mounted) return;
    setState(() => _noteSaving = false);
    if (saved) {
      showNotice(
        context,
        appState.hasPendingCapture(visit.id)
            ? 'Besonderheit gespeichert und zur Synchronisation vorgemerkt.'
            : 'Besonderheit gespeichert.',
        kind: NoticeKind.success,
      );
    }
  }

  bool get _canAttach => !appState.connected || visit.status != 'planned';

  Future<void> _attachPhoto() async {
    await _attach(AttachmentKind.photo, captureSource.takePhoto);
  }

  Future<void> _toggleVoice() async {
    if (_recording) {
      _voiceLimit?.cancel();
      setState(() => _recording = false);
      await _attach(AttachmentKind.voice, captureSource.stopVoice);
      return;
    }
    if (!await captureSource.startVoice()) {
      if (mounted) {
        showNotice(
          context,
          'Der Zugriff auf das Mikrofon ist nicht erlaubt.',
          kind: NoticeKind.error,
        );
      }
      return;
    }
    _voiceLimit = Timer(maxVoiceMemo, () {
      if (_recording) _toggleVoice();
    });
    if (mounted) setState(() => _recording = true);
  }

  Future<void> _attach(
    AttachmentKind kind,
    Future<CapturedFile?> Function() capture,
  ) async {
    setState(() => _busy = true);
    final session = appState.currentUser;
    await runApiAction(context, () async {
      final file = await capture();
      if (file == null || !identical(session, appState.currentUser)) return;
      await appState.attachFile(
        visit.id,
        kind: kind,
        filename: file.filename,
        bytes: file.bytes,
      );
    });
    if (mounted) setState(() => _busy = false);
  }

  String _attachmentSummary() {
    if (!_canAttach) {
      return 'Fotos und Sprachmemos sind nach dem Start des Einsatzes möglich.';
    }
    final sent = appState.attachmentsOf(visit.id);
    final photos = sent.where((a) => a.kind == AttachmentKind.photo).length;
    final memos = sent.length - photos;
    final waiting = appState.pendingAttachmentsOf(visit.id);
    final parts = [
      if (photos > 0) photos == 1 ? '1 Foto' : '$photos Fotos',
      if (memos > 0) memos == 1 ? '1 Sprachmemo' : '$memos Sprachmemos',
      if (waiting > 0) '$waiting warten auf Verbindung',
    ];
    return parts.isEmpty ? 'Noch keine Anhänge.' : parts.join(' · ');
  }

  String _formatDuration(Duration d) {
    final h = d.inHours.toString().padLeft(2, '0');
    final m = (d.inMinutes % 60).toString().padLeft(2, '0');
    final s = (d.inSeconds % 60).toString().padLeft(2, '0');
    return '$h:$m:$s';
  }
}

class _AttachButton extends StatelessWidget {
  const _AttachButton({
    required this.icon,
    required this.label,
    required this.onTap,
    this.highlight = false,
  });
  final IconData icon;
  final String label;
  final VoidCallback? onTap;
  final bool highlight;

  @override
  Widget build(BuildContext context) {
    return OutlinedButton.icon(
      onPressed: onTap,
      icon: Icon(icon, size: 15),
      label: Text(label, overflow: TextOverflow.ellipsis),
      style: OutlinedButton.styleFrom(
        foregroundColor: highlight ? Colors.red.shade700 : null,
        padding: const EdgeInsets.symmetric(
          horizontal: 10,
          vertical: AppSpacing.sm,
        ),
        textStyle: const TextStyle(fontSize: 11, fontWeight: FontWeight.w600),
      ),
    );
  }
}

/// The signature captured at check-out, or a note that there is none.
class CapturedSignature extends StatefulWidget {
  const CapturedSignature(this.dataUrl, {super.key});
  final String dataUrl;

  @override
  State<CapturedSignature> createState() => _CapturedSignatureState();
}

class _CapturedSignatureState extends State<CapturedSignature> {
  // Decoded once: the visit page rebuilds every second for its timer.
  late Uint8List? _bytes = _decode(widget.dataUrl);

  @override
  void didUpdateWidget(CapturedSignature old) {
    super.didUpdateWidget(old);
    if (old.dataUrl != widget.dataUrl) _bytes = _decode(widget.dataUrl);
  }

  @override
  Widget build(BuildContext context) {
    final bytes = _bytes;
    if (bytes == null) {
      return Text(
        widget.dataUrl.isEmpty
            ? 'Nicht unterschrieben'
            : 'Unterschrift nicht lesbar',
        style: const TextStyle(fontSize: 12, color: NahbarColors.muted),
      );
    }
    return Container(
      height: 150,
      width: double.infinity,
      padding: const EdgeInsets.all(AppSpacing.sm),
      decoration: BoxDecoration(
        color: NahbarColors.paper,
        borderRadius: AppRadius.md,
        border: Border.all(color: NahbarColors.border),
      ),
      child: Image.memory(
        bytes,
        key: const ValueKey('visit-signature'),
        fit: BoxFit.contain,
        semanticLabel: 'Unterschrift',
        errorBuilder: (_, _, _) => const Center(
          child: Text(
            'Unterschrift nicht lesbar',
            style: TextStyle(fontSize: 12, color: NahbarColors.muted),
          ),
        ),
      ),
    );
  }

  static Uint8List? _decode(String dataUrl) {
    try {
      return UriData.parse(dataUrl).contentAsBytes();
    } on FormatException {
      return null;
    }
  }
}
