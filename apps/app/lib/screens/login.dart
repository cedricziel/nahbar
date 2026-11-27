import 'package:flutter/material.dart';

import '../app_state.dart';
import '../theme.dart';
import '../widgets.dart';
import 'field.dart';
import 'shell.dart';

class LoginPage extends StatefulWidget {
  const LoginPage({super.key});

  @override
  State<LoginPage> createState() => _LoginPageState();
}

class _LoginPageState extends State<LoginPage> {
  final _email = TextEditingController(text: 'demo@matthias.de');
  final _password = TextEditingController(text: 'demo1234');
  bool _showPassword = false;

  @override
  void dispose() {
    _email.dispose();
    _password.dispose();
    super.dispose();
  }

  void _enter({
    String name = 'Sabine Weber',
    String role = 'Büro / Verwaltung',
  }) {
    appState.userName = name;
    appState.role = role;
    Navigator.of(context)
        .pushReplacement(MaterialPageRoute(builder: (_) => const AdminShell()));
  }

  void _enterField() {
    appState.userName = 'Sabine Vogt';
    appState.role = 'Betreuungskraft';
    Navigator.of(context)
        .pushReplacement(MaterialPageRoute(builder: (_) => const FieldShell()));
  }

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      backgroundColor: NahbarColors.sand,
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
                    padding: const EdgeInsets.all(32),
                    child: ConstrainedBox(
                      constraints: const BoxConstraints(maxWidth: 420),
                      child: Column(
                        crossAxisAlignment: CrossAxisAlignment.stretch,
                        children: [
                          if (!wide) ...[
                            const NahbarMark(color: NahbarColors.teal),
                            const SizedBox(height: 32),
                          ],
                          const Text('Willkommen zurück', style: AppText.h1),
                          const SizedBox(height: 6),
                          Text(
                            'Melde dich an, um Kunden, Einsätze und Abrechnung zu verwalten.',
                            style: AppText.small,
                          ),
                          const SizedBox(height: 28),
                          const Text('E-Mail', style: AppText.label),
                          const SizedBox(height: 6),
                          TextField(
                            controller: _email,
                            keyboardType: TextInputType.emailAddress,
                            decoration: const InputDecoration(
                              prefixIcon: Icon(Icons.alternate_email, size: 18),
                              hintText: 'name@betrieb.de',
                            ),
                          ),
                          const SizedBox(height: 16),
                          const Text('Passwort', style: AppText.label),
                          const SizedBox(height: 6),
                          TextField(
                            controller: _password,
                            obscureText: !_showPassword,
                            onSubmitted: (_) => _enter(),
                            decoration: InputDecoration(
                              prefixIcon: const Icon(
                                Icons.lock_outline,
                                size: 18,
                              ),
                              suffixIcon: IconButton(
                                onPressed: () => setState(
                                  () => _showPassword = !_showPassword,
                                ),
                                icon: Icon(
                                  _showPassword
                                      ? Icons.visibility_off_outlined
                                      : Icons.visibility_outlined,
                                  size: 18,
                                ),
                              ),
                            ),
                          ),
                          const SizedBox(height: 12),
                          Row(
                            children: [
                              Checkbox(
                                value: true,
                                onChanged: (_) {},
                                materialTapTargetSize:
                                    MaterialTapTargetSize.shrinkWrap,
                                visualDensity: VisualDensity.compact,
                              ),
                              const Expanded(
                                child: Text(
                                  'Angemeldet bleiben',
                                  style: AppText.small,
                                  overflow: TextOverflow.ellipsis,
                                ),
                              ),
                              TextButton(
                                onPressed: () {},
                                style: TextButton.styleFrom(
                                  padding: const EdgeInsets.symmetric(
                                    horizontal: 4,
                                  ),
                                  minimumSize: Size.zero,
                                  tapTargetSize:
                                      MaterialTapTargetSize.shrinkWrap,
                                ),
                                child: const Text('Passwort vergessen?'),
                              ),
                            ],
                          ),
                          const SizedBox(height: 14),
                          FilledButton(
                            onPressed: () => _enter(),
                            child: const Row(
                              mainAxisAlignment: MainAxisAlignment.center,
                              children: [
                                Text('Anmelden'),
                                SizedBox(width: 8),
                                Icon(Icons.arrow_forward, size: 18),
                              ],
                            ),
                          ),
                          const SizedBox(height: 26),
                          Row(
                            children: [
                              const Expanded(child: Divider()),
                              Padding(
                                padding: const EdgeInsets.symmetric(
                                  horizontal: 12,
                                ),
                                child: Text(
                                  'oder Demo-Rolle öffnen',
                                  style: AppText.small,
                                ),
                              ),
                              const Expanded(child: Divider()),
                            ],
                          ),
                          const SizedBox(height: 14),
                          Wrap(
                            spacing: 8,
                            runSpacing: 8,
                            children: [
                              _DemoButton(
                                icon: Icons.badge_outlined,
                                label: 'Büro',
                                onTap: () => _enter(),
                              ),
                              _DemoButton(
                                icon: Icons.health_and_safety_outlined,
                                label: 'PDL',
                                onTap: () => _enter(
                                  name: 'Dr. Miriam Roth',
                                  role: 'Pflegedienstleitung',
                                ),
                              ),
                              _DemoButton(
                                icon: Icons.groups_outlined,
                                label: 'Teamleitung',
                                onTap: () => _enter(
                                  name: 'Thomas Klein',
                                  role: 'Teamleitung Düsseldorf',
                                ),
                              ),
                              _DemoButton(
                                icon: Icons.smartphone_outlined,
                                label: 'Feld-App',
                                onTap: _enterField,
                              ),
                            ],
                          ),
                          const SizedBox(height: 28),
                          Text(
                            'Demo-Zugang: demo@matthias.de · Passwort: demo1234',
                            style: AppText.small,
                            textAlign: TextAlign.center,
                          ),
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
      icon: Icon(icon, size: 16),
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
        gradient: const LinearGradient(
          begin: Alignment.topLeft,
          end: Alignment.bottomRight,
          colors: [NahbarColors.tealDark, Color(0xFF14544D), NahbarColors.teal],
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
                color: Colors.white.withValues(alpha: 0.06),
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
                color: Colors.white.withValues(alpha: 0.05),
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
                    color: Colors.white.withValues(alpha: 0.12),
                    borderRadius: BorderRadius.circular(20),
                  ),
                  child: const Text(
                    'Für anerkannte Betreuungsdienste nach § 45a SGB XI',
                    style: TextStyle(
                      color: Colors.white70,
                      fontSize: 11.5,
                      fontWeight: FontWeight.w600,
                    ),
                  ),
                ),
                const SizedBox(height: 18),
                const Text(
                  'Betreuung, die den\nAlltag leichter macht.',
                  style: TextStyle(
                    color: Colors.white,
                    fontSize: 40,
                    height: 1.1,
                    fontWeight: FontWeight.w700,
                    letterSpacing: -1.2,
                  ),
                ),
                const SizedBox(height: 18),
                const Text(
                  'Kunden, Einsätze, Budgets und Fahrtkosten in einer ruhigen Oberfläche – für Büro, Leitung und Feld.',
                  style: TextStyle(
                    color: Colors.white70,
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
                    const Icon(
                      Icons.smartphone_outlined,
                      color: Colors.white70,
                      size: 18,
                    ),
                    const SizedBox(width: 8),
                    const Text(
                      'Feld-App direkt ausprobieren',
                      style: TextStyle(color: Colors.white70, fontSize: 13),
                    ),
                    const SizedBox(width: 8),
                    TextButton(
                      onPressed: onField,
                      style: TextButton.styleFrom(
                        foregroundColor: Colors.white,
                      ),
                      child: const Text('Öffnen'),
                    ),
                  ],
                ),
                const Spacer(),
                Container(
                  padding: const EdgeInsets.all(16),
                  decoration: BoxDecoration(
                    color: Colors.white.withValues(alpha: 0.08),
                    borderRadius: BorderRadius.circular(14),
                    border: Border.all(
                      color: Colors.white.withValues(alpha: 0.1),
                    ),
                  ),
                  child: const Row(
                    children: [
                      Icon(Icons.lock_outline, size: 16, color: Colors.white60),
                      SizedBox(width: 10),
                      Expanded(
                        child: Text(
                          'Mandantenfähig · DSGVO-konform · auf Wunsch im eigenen Rechenzentrum',
                          style: TextStyle(color: Colors.white60, fontSize: 12),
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
          style: const TextStyle(
            color: Colors.white,
            fontSize: 24,
            fontWeight: FontWeight.w700,
          ),
        ),
        Text(
          label,
          style: const TextStyle(color: Colors.white60, fontSize: 12),
        ),
      ],
    );
  }
}
