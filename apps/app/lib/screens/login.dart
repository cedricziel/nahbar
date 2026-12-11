import 'package:flutter/material.dart';
import 'package:go_router/go_router.dart';

import '../access.dart';
import '../api_client.dart';
import '../app_state.dart';
import '../theme.dart';
import '../widgets.dart';
import '../form_dialog.dart';

class LoginPage extends StatefulWidget {
  const LoginPage({super.key, this.demo = const bool.fromEnvironment('DEMO')});

  /// Fills in and shows the public demo account; only builds made with
  /// `--dart-define=DEMO=true` do, so a tenant instance starts empty.
  final bool demo;

  @override
  State<LoginPage> createState() => _LoginPageState();
}

class _LoginPageState extends State<LoginPage> {
  late final _email = TextEditingController(
    text: widget.demo ? 'demo@matthias.de' : '',
  );
  late final _password = TextEditingController(
    text: widget.demo ? 'demo1234' : '',
  );
  bool _showPassword = false;

  @override
  void dispose() {
    _email.dispose();
    _password.dispose();
    super.dispose();
  }

  Future<void> _signIn() async {
    if (appState.loading) return;
    final login = appState.connect(_email.text, _password.text);
    setState(() {});
    final connected = await login;
    if (!mounted) return;
    setState(() {});
    if (connected) _openHome();
  }

  void _enterDemo({
    String name = 'Sabine Weber',
    String role = 'Admin',
    Access? access,
  }) {
    if (appState.loading) return;
    appState.openDemo(name: name, demoRole: role, access: access);
    _openHome();
  }

  void _enterField() => _enterDemo(
    name: 'Sabine Vogt',
    role: 'Betreuungskraft',
    access: Access.systemRole('betreuungskraft'),
  );

  void _openHome() => context.go(homeFor(appState.access));

  Future<void> _forgotPassword() => showDialog<bool>(
    context: context,
    builder: (_) => _PasswordResetRequest(email: _email.text.trim()),
  );

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      backgroundColor: context.colors.sand,
      body: LayoutBuilder(
        builder: (context, constraints) {
          final wide = constraints.maxWidth >= 980;
          return Row(
            children: [
              if (wide)
                Expanded(flex: 5, child: _BrandPanel(onField: _enterField)),
              Expanded(
                flex: 5,
                child: Center(
                  child: SingleChildScrollView(
                    padding: const EdgeInsets.all(AppSpacing.xxl),
                    child: SizedBox(
                      width: 420,
                      child: Column(
                        crossAxisAlignment: CrossAxisAlignment.stretch,
                        children: [
                          if (!wide) ...[
                            NahbarMark(color: context.colors.teal),
                            const SizedBox(height: AppSpacing.xxl),
                          ],
                          const Text('Willkommen zurück', style: AppText.h1),
                          const SizedBox(height: 6),
                          Text(
                            'Melde dich an, um Kunden, Einsätze und Abrechnung zu verwalten.',
                            style: context.smallText,
                          ),
                          const SizedBox(height: 28),
                          Text('E-Mail', style: context.labelText),
                          const SizedBox(height: 6),
                          TextField(
                            controller: _email,
                            keyboardType: TextInputType.emailAddress,
                            decoration: const InputDecoration(
                              prefixIcon: Icon(
                                Icons.alternate_email,
                                size: AppIconSize.md,
                              ),
                              hintText: 'name@betrieb.de',
                            ),
                          ),
                          const SizedBox(height: AppSpacing.lg),
                          Text('Passwort', style: context.labelText),
                          const SizedBox(height: 6),
                          TextField(
                            controller: _password,
                            obscureText: !_showPassword,
                            onSubmitted: (_) => _signIn(),
                            decoration: InputDecoration(
                              prefixIcon: const Icon(
                                Icons.lock_outline,
                                size: AppIconSize.md,
                              ),
                              suffixIcon: IconButton(
                                tooltip: _showPassword
                                    ? 'Passwort verbergen'
                                    : 'Passwort anzeigen',
                                onPressed: () => setState(
                                  () => _showPassword = !_showPassword,
                                ),
                                icon: Icon(
                                  _showPassword
                                      ? Icons.visibility_off_outlined
                                      : Icons.visibility_outlined,
                                  size: AppIconSize.md,
                                ),
                              ),
                            ),
                          ),
                          const SizedBox(height: AppSpacing.md),
                          FilledButton(
                            onPressed: appState.loading ? null : _signIn,
                            child: Text(
                              appState.loading
                                  ? 'Anmeldung läuft …'
                                  : 'Anmelden',
                            ),
                          ),
                          TextButton(
                            onPressed: appState.loading
                                ? null
                                : _forgotPassword,
                            child: const Text('Passwort vergessen?'),
                          ),
                          if (appState.error case final error?) ...[
                            const SizedBox(height: 10),
                            Semantics(
                              liveRegion: true,
                              child: Text(
                                error,
                                style: TextStyle(color: context.colors.rose),
                              ),
                            ),
                            TextButton(
                              onPressed: _enterDemo,
                              child: const Text('Demo öffnen'),
                            ),
                          ],
                          const SizedBox(height: 26),
                          Row(
                            children: [
                              const Expanded(child: Divider()),
                              Flexible(
                                child: Padding(
                                  padding: const EdgeInsets.symmetric(
                                    horizontal: AppSpacing.md,
                                  ),
                                  child: Text(
                                    'oder Demo-Rolle öffnen',
                                    style: context.smallText,
                                    textAlign: TextAlign.center,
                                  ),
                                ),
                              ),
                              const Expanded(child: Divider()),
                            ],
                          ),
                          const SizedBox(height: 14),
                          Wrap(
                            spacing: AppSpacing.sm,
                            runSpacing: AppSpacing.sm,
                            children: [
                              _DemoButton(
                                icon: Icons.badge_outlined,
                                label: 'Admin',
                                onTap: () => _enterDemo(),
                              ),
                              _DemoButton(
                                icon: Icons.health_and_safety_outlined,
                                label: 'PDL',
                                onTap: () => _enterDemo(
                                  name: 'Dr. Miriam Roth',
                                  role: 'Pflegedienstleitung',
                                  access: Access.systemRole('pdl'),
                                ),
                              ),
                              _DemoButton(
                                icon: Icons.groups_outlined,
                                label: 'Teamleitung',
                                onTap: () => _enterDemo(
                                  name: 'Thomas Klein',
                                  role: 'Teamleitung Düsseldorf',
                                  access: Access.systemRole('teamleitung'),
                                ),
                              ),
                              _DemoButton(
                                icon: Icons.home_outlined,
                                label: 'Kunde',
                                onTap: () => _enterDemo(
                                  name: 'Anna Berger',
                                  role: 'Kunde',
                                  access: Access.systemRole('kunde'),
                                ),
                              ),
                              _DemoButton(
                                icon: Icons.smartphone_outlined,
                                label: 'Feld-App',
                                onTap: _enterField,
                              ),
                            ],
                          ),
                          if (widget.demo) ...[
                            const SizedBox(height: 28),
                            Text(
                              'Demo-Zugang: demo@matthias.de · Passwort: demo1234',
                              style: context.smallText,
                              textAlign: TextAlign.center,
                            ),
                          ],
                        ],
                      ),
                    ),
                  ),
                ),
              ),
            ],
          );
        },
      ),
    );
  }
}

class _PasswordResetRequest extends StatefulWidget {
  const _PasswordResetRequest({required this.email});

  final String email;

  @override
  State<_PasswordResetRequest> createState() => _PasswordResetRequestState();
}

class _PasswordResetRequestState extends State<_PasswordResetRequest> {
  late final _contact = TextEditingController(text: widget.email);
  DeliveryChannel _channel = DeliveryChannel.email;
  bool _sending = false;
  String? _error;
  String? _message;

  @override
  void dispose() {
    _contact.dispose();
    super.dispose();
  }

  Future<void> _send() async {
    final contact = _contact.text.trim();
    if (_sending || contact.isEmpty) return;
    setState(() {
      _sending = true;
      _error = null;
    });
    try {
      final message = await appState.requestPasswordReset(contact, _channel);
      if (!mounted) return;
      setState(() {
        _sending = false;
        _message = message;
      });
    } on ApiError catch (error) {
      if (!mounted) return;
      setState(() {
        _sending = false;
        _error = error.message;
      });
    }
  }

  @override
  Widget build(BuildContext context) {
    if (_message case final message?) {
      return AlertDialog(
        title: const Text('Link angefordert'),
        content: Semantics(liveRegion: true, child: Text(message)),
        scrollable: true,
        actions: [
          TextButton(
            onPressed: () => Navigator.pop(context),
            child: const Text('Zur Anmeldung'),
          ),
        ],
      );
    }
    final sms = _channel == DeliveryChannel.sms;
    return FormDialog(
      title: 'Passwort vergessen',
      saveLabel: 'Link anfordern',
      saving: _sending,
      canSave: _contact.text.trim().isNotEmpty,
      onSave: _send,
      error: _error,
      children: [
        Text('Versandweg', style: context.labelText),
        SegmentedButton<DeliveryChannel>(
          segments: const [
            ButtonSegment(value: DeliveryChannel.email, label: Text('E-Mail')),
            ButtonSegment(value: DeliveryChannel.sms, label: Text('SMS')),
          ],
          selected: {_channel},
          onSelectionChanged: _sending
              ? null
              : (selection) => setState(() {
                  _channel = selection.single;
                  _error = null;
                }),
        ),
        TextField(
          key: const Key('password-reset-contact'),
          controller: _contact,
          enabled: !_sending,
          keyboardType: sms ? TextInputType.text : TextInputType.emailAddress,
          autofillHints: [
            AutofillHints.email,
            if (sms) AutofillHints.telephoneNumber,
          ],
          autocorrect: false,
          onChanged: (_) => setState(() => _error = null),
          onSubmitted: (_) => _send(),
          decoration: InputDecoration(
            labelText: sms ? 'E-Mail oder Handynummer' : 'E-Mail-Adresse',
          ),
        ),
      ],
    );
  }
}

class _DemoButton extends StatelessWidget {
  const _DemoButton({
    required this.icon,
    required this.label,
    required this.onTap,
  });
  final IconData icon;
  final String label;
  final VoidCallback onTap;

  @override
  Widget build(BuildContext context) {
    return OutlinedButton.icon(
      onPressed: onTap,
      icon: Icon(icon, size: AppIconSize.sm),
      label: Text(label),
      style: OutlinedButton.styleFrom(
        padding: const EdgeInsets.symmetric(horizontal: 14, vertical: 11),
      ),
    );
  }
}

class _BrandPanel extends StatelessWidget {
  const _BrandPanel({required this.onField});
  final VoidCallback onField;

  @override
  Widget build(BuildContext context) {
    return Container(
      margin: const EdgeInsets.all(14),
      decoration: BoxDecoration(
        borderRadius: BorderRadius.circular(24),
        gradient: LinearGradient(
          begin: Alignment.topLeft,
          end: Alignment.bottomRight,
          colors: context.colors.brandGradient,
        ),
      ),
      child: Stack(
        children: [
          Positioned(
            right: -80,
            top: -60,
            child: Container(
              width: 280,
              height: 280,
              decoration: BoxDecoration(
                shape: BoxShape.circle,
                color: context.colors.onSidebarStrong.withValues(alpha: 0.06),
              ),
            ),
          ),
          Positioned(
            left: -60,
            bottom: 80,
            child: Container(
              width: 200,
              height: 200,
              decoration: BoxDecoration(
                shape: BoxShape.circle,
                color: context.colors.onSidebarStrong.withValues(alpha: 0.05),
              ),
            ),
          ),
          Padding(
            padding: const EdgeInsets.all(46),
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                const NahbarMark(),
                const Spacer(),
                Container(
                  padding: const EdgeInsets.symmetric(
                    horizontal: 10,
                    vertical: 5,
                  ),
                  decoration: BoxDecoration(
                    color: context.colors.onSidebarStrong.withValues(
                      alpha: 0.12,
                    ),
                    borderRadius: BorderRadius.circular(20),
                  ),
                  child: Text(
                    'Für anerkannte Betreuungsdienste nach § 45a SGB XI',
                    style: TextStyle(
                      color: context.colors.onSidebar,
                      fontSize: 11.5,
                      fontWeight: FontWeight.w600,
                    ),
                  ),
                ),
                const SizedBox(height: 18),
                Text(
                  'Betreuung, die den\nAlltag leichter macht.',
                  style: TextStyle(
                    color: context.colors.onSidebarStrong,
                    fontSize: 40,
                    height: 1.1,
                    fontWeight: FontWeight.w700,
                    letterSpacing: -1.2,
                  ),
                ),
                const SizedBox(height: 18),
                Text(
                  'Kunden, Einsätze, Budgets und Fahrtkosten in einer ruhigen Oberfläche – für Büro, Leitung und Feld.',
                  style: TextStyle(
                    color: context.colors.onSidebar,
                    fontSize: 15,
                    height: 1.55,
                  ),
                ),
                const SizedBox(height: 40),
                const Row(
                  children: [
                    _BrandStat(value: '120', label: 'Kunden'),
                    SizedBox(width: 36),
                    _BrandStat(value: '36', label: 'Mitarbeitende'),
                    SizedBox(width: 36),
                    _BrandStat(value: '3', label: 'Träger'),
                  ],
                ),
                const SizedBox(height: 44),
                Row(
                  children: [
                    Icon(
                      Icons.smartphone_outlined,
                      color: context.colors.onSidebar,
                      size: AppIconSize.md,
                    ),
                    const SizedBox(width: AppSpacing.sm),
                    Text(
                      'Feld-App direkt ausprobieren',
                      style: TextStyle(
                        color: context.colors.onSidebar,
                        fontSize: 13,
                      ),
                    ),
                    const SizedBox(width: AppSpacing.sm),
                    TextButton(
                      onPressed: onField,
                      style: TextButton.styleFrom(
                        foregroundColor: context.colors.onSidebarStrong,
                      ),
                      child: const Text('Öffnen'),
                    ),
                  ],
                ),
                const Spacer(),
                Container(
                  padding: const EdgeInsets.all(AppSpacing.lg),
                  decoration: BoxDecoration(
                    color: context.colors.onSidebarStrong.withValues(
                      alpha: 0.08,
                    ),
                    borderRadius: BorderRadius.circular(14),
                    border: Border.all(
                      color: context.colors.onSidebarStrong.withValues(
                        alpha: 0.1,
                      ),
                    ),
                  ),
                  child: Row(
                    children: [
                      Icon(
                        Icons.lock_outline,
                        size: AppIconSize.sm,
                        color: context.colors.onSidebarMuted,
                      ),
                      SizedBox(width: 10),
                      Expanded(
                        child: Text(
                          'Mandantenfähig · DSGVO-konform · auf Wunsch im eigenen Rechenzentrum',
                          style: TextStyle(
                            color: context.colors.onSidebarMuted,
                            fontSize: 12,
                          ),
                        ),
                      ),
                    ],
                  ),
                ),
              ],
            ),
          ),
        ],
      ),
    );
  }
}

class _BrandStat extends StatelessWidget {
  const _BrandStat({required this.value, required this.label});
  final String value;
  final String label;

  @override
  Widget build(BuildContext context) {
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Text(
          value,
          style: TextStyle(
            color: context.colors.onSidebarStrong,
            fontSize: 24,
            fontWeight: FontWeight.w700,
          ),
        ),
        Text(
          label,
          style: TextStyle(color: context.colors.onSidebarMuted, fontSize: 12),
        ),
      ],
    );
  }
}
