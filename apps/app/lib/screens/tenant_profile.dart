import 'package:material_ui/material_ui.dart';

import '../address_position.dart';
import '../api_client.dart';
import '../app_state.dart';
import '../models.dart';
import '../search_select.dart';
import '../buttons.dart';
import '../theme.dart';
import '../widgets.dart';
import '../form_dialog.dart' show parseDecimal;

const _wideBreakpoint = 560.0;

/// Name, address and contact of the tenant as printed on letters and
/// invoices. Whoever may manage the tenant edits them; the slug is the
/// operator's and only shown.
class TenantProfileCard extends StatefulWidget {
  const TenantProfileCard({super.key, this.state});

  /// Defaults to the global app state.
  final AppState? state;

  @override
  State<TenantProfileCard> createState() => _TenantProfileCardState();
}

class _TenantProfileCardState extends State<TenantProfileCard> {
  late final AppState _app = widget.state ?? appState;
  final _name = TextEditingController();
  final _street = TextEditingController();
  final _zip = TextEditingController();
  final _city = TextEditingController();
  final _phone = TextEditingController();
  final _email = TextEditingController();
  TenantProfile? _shown;
  ApiError? _failure;
  bool _saved = false;
  bool _saving = false;

  bool get _canEdit => !_app.connected || _app.can('mandant.verwalten');

  @override
  void initState() {
    super.initState();
    _app.addListener(_syncFromState);
    _syncFromState();
  }

  @override
  void dispose() {
    _app.removeListener(_syncFromState);
    for (final c in [_name, _street, _zip, _city, _phone, _email]) {
      c.dispose();
    }
    super.dispose();
  }

  /// Shows the data the state holds, e.g. after it finished loading.
  void _syncFromState() {
    final profile = _app.tenantProfile;
    if (identical(profile, _shown)) return;
    _shown = profile;
    _name.text = profile.name;
    _street.text = profile.street;
    _zip.text = profile.zip;
    _city.text = profile.city;
    _phone.text = profile.phone;
    _email.text = profile.email;
  }

  Future<void> _save() async {
    setState(() {
      _saved = false;
      _failure = null;
      _saving = true;
    });
    try {
      await _app.saveTenantProfile(
        TenantProfile(
          name: _name.text.trim(),
          slug: _app.tenantProfile.slug,
          street: _street.text.trim(),
          zip: _zip.text.trim(),
          city: _city.text.trim(),
          phone: _phone.text.trim(),
          email: _email.text.trim(),
        ).copyWith(
          fullTimeWeeklyHours: _app.tenantProfile.fullTimeWeeklyHours,
          vacationCarryoverCutoffMonth:
              _app.tenantProfile.vacationCarryoverCutoffMonth,
          vacationCarryoverCutoffDay:
              _app.tenantProfile.vacationCarryoverCutoffDay,
        ),
      );
      if (mounted) setState(() => _saved = true);
    } on ApiError catch (error) {
      if (mounted) setState(() => _failure = error);
    } finally {
      if (mounted) setState(() => _saving = false);
    }
  }

  Widget _field(
    String label,
    TextEditingController controller,
    String key, {
    TextInputType? keyboard,
  }) => TextField(
    controller: controller,
    enabled: _canEdit && !_saving,
    keyboardType: keyboard,
    decoration: InputDecoration(
      labelText: label,
      errorText: _failure?.fieldMessage(key),
    ),
  );

  @override
  Widget build(BuildContext context) {
    return ListenableBuilder(
      listenable: _app,
      builder: (context, _) => SectionCard(
        title: 'Stammdaten des Trägers',
        subtitle:
            'Erscheinen auf Rechnungen, Mahnschreiben und '
            'Leistungsnachweisen. Steuer- und IK-Nummer stehen unter '
            'Rechnungsdaten.',
        child: LayoutBuilder(
          builder: (context, box) {
            final failure = _failure;
            final wide = box.maxWidth >= _wideBreakpoint;
            final half = wide ? (box.maxWidth - 12) / 2 : box.maxWidth;
            final zipWidth = wide ? 120.0 : box.maxWidth;
            final cityWidth = wide ? half - zipWidth - 12 : box.maxWidth;
            return Column(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [
                Wrap(
                  spacing: 12,
                  runSpacing: 12,
                  children: [
                    SizedBox(
                      width: box.maxWidth,
                      child: _field('Name des Trägers', _name, 'name'),
                    ),
                    SizedBox(
                      width: half,
                      child: _field('Straße', _street, 'street'),
                    ),
                    SizedBox(
                      width: zipWidth,
                      child: _field(
                        'PLZ',
                        _zip,
                        'zip',
                        keyboard: TextInputType.number,
                      ),
                    ),
                    SizedBox(
                      width: cityWidth,
                      child: _field('Ort', _city, 'city'),
                    ),
                    SizedBox(
                      width: half,
                      child: _field(
                        'Telefon',
                        _phone,
                        'phone',
                        keyboard: TextInputType.phone,
                      ),
                    ),
                    SizedBox(
                      width: half,
                      child: _field(
                        'E-Mail',
                        _email,
                        'email',
                        keyboard: TextInputType.emailAddress,
                      ),
                    ),
                  ],
                ),
                AddressPosition(
                  owner: PositionOwner.tenant,
                  status: _app.tenantProfile.positionStatus,
                  state: _app,
                ),
                const SizedBox(height: 10),
                Text(
                  'Kürzel: ${_app.tenantProfile.slug} · ändert nur der '
                  'Betrieb.',
                  style: context.smallText,
                ),
                if (failure != null && failure.fields.isEmpty) ...[
                  const SizedBox(height: 10),
                  Text(
                    failure.message,
                    style: TextStyle(
                      fontSize: 12.5,
                      color: context.colors.rose,
                    ),
                  ),
                ],
                if (_saved) ...[
                  const SizedBox(height: 10),
                  Text('Stammdaten gespeichert.', style: context.smallText),
                ],
                if (_canEdit) ...[
                  const SizedBox(height: 14),
                  Align(
                    alignment: Alignment.centerLeft,
                    child: AppButton.primary(
                      onPressed: _save,
                      label: 'Speichern',
                      busy: _saving,
                    ),
                  ),
                ],
              ],
            );
          },
        ),
      ),
    );
  }
}

/// The weekly hours from which an employee counts as full time. They decide
/// between Vollzeit and Teilzeit and turn a percentage into hours. Whoever
/// may manage the tenant edits them; the API allows 10 to 48 hours.
class FullTimeHoursCard extends StatefulWidget {
  const FullTimeHoursCard({super.key, this.state});

  /// Defaults to the global app state.
  final AppState? state;

  @override
  State<FullTimeHoursCard> createState() => _FullTimeHoursCardState();
}

class _FullTimeHoursCardState extends State<FullTimeHoursCard> {
  late final AppState _app = widget.state ?? appState;
  final _hours = TextEditingController();
  double? _shown;
  ApiError? _failure;
  String? _local;
  bool _saved = false;
  bool _saving = false;

  bool get _canEdit => !_app.connected || _app.can('mandant.verwalten');

  @override
  void initState() {
    super.initState();
    _app.addListener(_syncFromState);
    _syncFromState();
  }

  @override
  void dispose() {
    _app.removeListener(_syncFromState);
    _hours.dispose();
    super.dispose();
  }

  void _syncFromState() {
    final current = _app.tenantProfile.fullTimeWeeklyHours;
    if (_shown == current) return;
    _shown = current;
    _hours.text = plainNumber(current);
  }

  Future<void> _save() async {
    final value = parseDecimal(_hours.text);
    if (value == null) {
      setState(() => _local = 'Gib eine Zahl an.');
      return;
    }
    setState(() {
      _local = null;
      _saved = false;
      _failure = null;
      _saving = true;
    });
    try {
      await _app.saveFullTimeHours(value);
      if (mounted) setState(() => _saved = true);
    } on ApiError catch (error) {
      if (mounted) setState(() => _failure = error);
    } finally {
      if (mounted) setState(() => _saving = false);
    }
  }

  @override
  Widget build(BuildContext context) {
    return ListenableBuilder(
      listenable: _app,
      builder: (context, _) => SectionCard(
        title: 'Vollzeit',
        subtitle:
            'Ab diesen Wochenstunden zählt eine Kraft ohne Kennzeichen als '
            'Vollzeit, darunter als Teilzeit. Auch die Umrechnung von '
            'Prozent in Stunden richtet sich danach.',
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            TextField(
              controller: _hours,
              enabled: _canEdit && !_saving,
              keyboardType: const TextInputType.numberWithOptions(
                decimal: true,
              ),
              decoration: InputDecoration(
                labelText: 'Vollzeit-Wochenstunden',
                errorText:
                    _local ?? _failure?.fieldMessage('fullTimeWeeklyHours'),
              ),
            ),
            if (_failure case final failure? when failure.fields.isEmpty) ...[
              const SizedBox(height: 10),
              Text(
                failure.message,
                style: context.smallText.copyWith(color: context.colors.rose),
              ),
            ],
            if (_saved) ...[
              const SizedBox(height: 10),
              Text('Vollzeit gespeichert.', style: context.smallText),
            ],
            if (_canEdit) ...[
              const SizedBox(height: 14),
              Align(
                alignment: Alignment.centerLeft,
                child: AppButton.primary(
                  onPressed: _save,
                  label: 'Speichern',
                  busy: _saving,
                ),
              ),
            ],
          ],
        ),
      ),
    );
  }
}

/// The day by which vacation carried over from the previous year must be
/// taken; what is left lapses after it. Whoever may manage the tenant edits it.
class VacationCutoffCard extends StatefulWidget {
  const VacationCutoffCard({super.key, this.state});

  /// Defaults to the global app state.
  final AppState? state;

  @override
  State<VacationCutoffCard> createState() => _VacationCutoffCardState();
}

class _VacationCutoffCardState extends State<VacationCutoffCard> {
  late final AppState _app = widget.state ?? appState;
  final _day = TextEditingController();
  int _month = 3;
  ({int month, int day})? _shown;
  ApiError? _failure;
  String? _local;
  bool _saved = false;
  bool _saving = false;

  bool get _canEdit => !_app.connected || _app.can('mandant.verwalten');

  @override
  void initState() {
    super.initState();
    _app.addListener(_syncFromState);
    _syncFromState();
  }

  @override
  void dispose() {
    _app.removeListener(_syncFromState);
    _day.dispose();
    super.dispose();
  }

  void _syncFromState() {
    final profile = _app.tenantProfile;
    final current = (
      month: profile.vacationCarryoverCutoffMonth,
      day: profile.vacationCarryoverCutoffDay,
    );
    if (_shown == current) return;
    _shown = current;
    _month = current.month;
    _day.text = '${current.day}';
  }

  Future<void> _save() async {
    final day = int.tryParse(_day.text.trim());
    if (day == null || day < 1 || day > 31) {
      setState(() => _local = 'Gib einen Tag von 1 bis 31 an.');
      return;
    }
    setState(() {
      _local = null;
      _saved = false;
      _failure = null;
      _saving = true;
    });
    try {
      await _app.saveVacationCarryoverCutoff(_month, day);
      if (mounted) setState(() => _saved = true);
    } on ApiError catch (error) {
      if (mounted) setState(() => _failure = error);
    } finally {
      if (mounted) setState(() => _saving = false);
    }
  }

  @override
  Widget build(BuildContext context) {
    return ListenableBuilder(
      listenable: _app,
      builder: (context, _) => SectionCard(
        title: 'Urlaubsübertrag',
        subtitle:
            'Bis zu diesem Tag muss der Resturlaub aus dem Vorjahr genommen '
            'sein. Was dann übrig ist, verfällt und mindert den Resturlaub.',
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            SearchSelect<int>(
              label: 'Monat',
              value: _month,
              options: {
                for (var m = 1; m <= 12; m++) m: monthNameDe(DateTime(2000, m)),
              },
              onChanged: _canEdit && !_saving
                  ? (month) => setState(() => _month = month ?? _month)
                  : null,
            ),
            const SizedBox(height: 12),
            TextField(
              controller: _day,
              enabled: _canEdit && !_saving,
              keyboardType: TextInputType.number,
              decoration: InputDecoration(
                labelText: 'Tag',
                errorText:
                    _local ?? _failure?.fieldMessage('vacationCarryoverCutoff'),
              ),
            ),
            if (_failure case final failure? when failure.fields.isEmpty) ...[
              const SizedBox(height: 10),
              Text(
                failure.message,
                style: context.smallText.copyWith(color: context.colors.rose),
              ),
            ],
            if (_saved) ...[
              const SizedBox(height: 10),
              Text('Stichtag gespeichert.', style: context.smallText),
            ],
            if (_canEdit) ...[
              const SizedBox(height: 14),
              Align(
                alignment: Alignment.centerLeft,
                child: AppButton.primary(
                  onPressed: _save,
                  label: 'Speichern',
                  busy: _saving,
                ),
              ),
            ],
          ],
        ),
      ),
    );
  }
}
