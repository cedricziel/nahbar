import 'package:flutter/material.dart';

import '../api_client.dart';
import '../app_state.dart';
import '../models.dart';
import '../theme.dart';
import '../widgets.dart';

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
                const SizedBox(height: 10),
                Text(
                  'Kürzel: ${_app.tenantProfile.slug} · ändert nur der '
                  'Betrieb.',
                  style: AppText.small,
                ),
                if (failure != null && failure.fields.isEmpty) ...[
                  const SizedBox(height: 10),
                  Text(
                    failure.message,
                    style: const TextStyle(
                      fontSize: 12.5,
                      color: NahbarColors.rose,
                    ),
                  ),
                ],
                if (_saved) ...[
                  const SizedBox(height: 10),
                  const Text('Stammdaten gespeichert.', style: AppText.small),
                ],
                if (_canEdit) ...[
                  const SizedBox(height: 14),
                  Align(
                    alignment: Alignment.centerLeft,
                    child: FilledButton(
                      onPressed: _saving ? null : _save,
                      child: const Text('Speichern'),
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
