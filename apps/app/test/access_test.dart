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

  test('only office and the Pflegedienstleitung may correct visits', () {
    bool may(String role) =>
        Access.systemRole(role).can('einsaetze.korrigieren');

    expect(may('buero'), isTrue);
    expect(may('pdl'), isTrue);
    expect(may('teamleitung'), isFalse);
    expect(may('betreuungskraft'), isFalse);
    expect(may('kunde'), isFalse);
  });
}
