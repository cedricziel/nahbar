import 'package:flutter_test/flutter_test.dart';
import 'package:nahbar/access.dart';

void main() {
  test('reads scoped and bare permissions from /me', () {
    final access = Access.fromJson(const {
      'kind': 'personal',
      'roles': [
        {'key': 'teamleitung', 'name': 'Teamleitung', 'system': true},
      ],
      'permissions': ['einsaetze.lesen:team', 'rechnungen.ausstellen'],
      'modules': ['kern', 'einsaetze', 'abrechnung'],
    });

    expect(access.can('einsaetze.lesen'), isTrue);
    expect(access.can('einsaetze.lesen', scope: Scope.team), isTrue);
    expect(access.can('einsaetze.lesen', scope: Scope.alle), isFalse);
    expect(access.can('rechnungen.ausstellen', scope: Scope.alle), isTrue);
    expect(access.can('dienstplan.lesen'), isFalse);
    expect(access.roleNames, ['Teamleitung']);
    expect(access.isClient, isFalse);
  });

  test('a team scope changes only the own team, an all scope every team', () {
    final lead = Access.fromJson(const {
      'kind': 'personal',
      'team': 'Team Nord',
      'permissions': ['dienstplan.lesen:alle', 'dienstplan.bearbeiten:team'],
      'modules': ['kern', 'einsatzplanung'],
    });
    final pdl = Access.fromJson(const {
      'kind': 'personal',
      'team': 'Team Nord',
      'permissions': ['dienstplan.bearbeiten:alle'],
      'modules': ['kern', 'einsatzplanung'],
    });

    expect(lead.canChangeFor('dienstplan.bearbeiten', 'Team Nord'), isTrue);
    expect(lead.canChangeFor('dienstplan.bearbeiten', 'Team Süd'), isFalse);
    expect(lead.canChangeFor('dienstplan.lesen', 'Team Süd'), isTrue);
    expect(lead.canChangeFor('abwesenheiten.freigeben', 'Team Nord'), isFalse);
    expect(pdl.canChangeFor('dienstplan.bearbeiten', 'Team Süd'), isTrue);
  });

  test('wages reach every team for the PDL and the own team for a lead', () {
    Access role(String team, String key) => Access.fromJson({
      'kind': 'personal',
      'team': team,
      'permissions': systemRolePermissions(key),
      'modules': const ['kern'],
    });
    final lead = role('Team Nord', 'teamleitung');
    final pdl = role('Team Nord', 'pdl');

    expect(lead.canChangeFor('verguetung.lesen', 'Team Nord'), isTrue);
    expect(lead.canChangeFor('verguetung.lesen', 'Team Süd'), isFalse);
    expect(
      role('', 'teamleitung').canChangeFor('verguetung.lesen', ''),
      isFalse,
    );
    expect(pdl.canChangeFor('verguetung.lesen', 'Team Süd'), isTrue);
    expect(pdl.can('verguetung.bearbeiten'), isFalse);
    expect(
      role('Team Nord', 'betreuungskraft').can('verguetung.lesen'),
      isFalse,
    );
  });

  test('a lead without a team changes nothing, the demo has no team', () {
    final noTeam = Access.fromJson(const {
      'kind': 'personal',
      'team': '',
      'permissions': ['dienstplan.bearbeiten:team'],
      'modules': ['kern', 'einsatzplanung'],
    });

    expect(noTeam.canChangeFor('dienstplan.bearbeiten', 'Team Nord'), isFalse);
    expect(
      Access.systemRole('teamleitung')
          .canChangeFor('dienstplan.bearbeiten', 'Team Süd'),
      isTrue,
    );
  });

  test('a permission of a switched-off module does not count', () {
    final access = Access.fromJson(const {
      'kind': 'personal',
      'permissions': ['mahnungen.lesen', 'rechnungen.lesen:alle'],
      'modules': ['kern', 'einsaetze', 'abrechnung'],
    });

    expect(access.moduleActive('mahnwesen'), isFalse);
    expect(access.can('mahnungen.lesen'), isFalse);
    expect(access.can('rechnungen.lesen'), isTrue);
  });

  test('the widest scope of a permission wins', () {
    expect(parseGrants(['einsaetze.lesen:eigene', 'einsaetze.lesen:team']), {
      'einsaetze.lesen': Scope.team,
    });
  });

  test('a legacy role alone grants nothing', () {
    final access = Access.fromJson(const {'role': 'office'});

    expect(access.can('uebersicht.lesen'), isFalse);
    expect(homeFor(access), '/login');
  });

  test('chat does not become the home of a role with a desk page', () {
    Access custom(List<String> permissions) => Access.fromJson({
      'kind': 'personal',
      'permissions': permissions,
      'modules': allModules.toList(),
    });

    expect(
      homeFor(custom(['chat.nutzen', 'rechnungen.lesen:alle'])),
      '/invoices',
    );
    expect(homeFor(custom(['chat.nutzen'])), '/chat');
  });

  test('management roles can bill and only Admin can manage modules', () {
    final admin = Access.systemRole('buero');
    final executive = Access.systemRole('geschaeftsfuehrung');
    final administration = Access.systemRole('verwaltung');

    expect(admin.roleNames, ['Admin']);
    expect(executive.roleNames, ['Geschäftsführung']);
    expect(administration.roleNames, ['Verwaltung']);
    for (final access in [admin, executive, administration]) {
      expect(mayOpen(access, '/invoices'), isTrue);
    }
    expect(admin.can('mandant.verwalten'), isTrue);
    expect(executive.can('mandant.verwalten'), isTrue);
    expect(administration.can('mandant.verwalten'), isFalse);
    for (final path in [
      '/settings/modules',
      '/settings/roles',
      '/settings/webhooks',
    ]) {
      expect(mayOpen(admin, path), isTrue);
      expect(mayOpen(executive, path), isFalse);
      expect(mayOpen(administration, path), isFalse);
    }
  });

  test('visit corrections follow the system role grants', () {
    bool may(String role) =>
        Access.systemRole(role).can('einsaetze.korrigieren');

    expect(may('buero'), isTrue);
    expect(may('pdl'), isTrue);
    expect(may('verwaltung'), isTrue);
    expect(may('geschaeftsfuehrung'), isTrue);
    expect(may('teamleitung'), isFalse);
    expect(may('betreuungskraft'), isFalse);
    expect(may('kunde'), isFalse);
  });

  // Story: zwei-wochen-planer: Betreuungskraft ohne Zugriff
  test('the two-week view follows the access of the utilization', () {
    for (final role in ['buero', 'pdl', 'geschaeftsfuehrung', 'teamleitung']) {
      expect(mayOpen(Access.systemRole(role), '/utilization'), isTrue);
      expect(
        mayOpen(Access.systemRole(role), '/utilization/two-weeks'),
        isTrue,
        reason: role,
      );
    }
    for (final role in ['betreuungskraft', 'kunde']) {
      expect(
        mayOpen(Access.systemRole(role), '/utilization/two-weeks'),
        isFalse,
        reason: role,
      );
      expect(
        redirectFor(Access.systemRole(role), '/utilization/two-weeks'),
        isNotNull,
      );
    }
  });
}
