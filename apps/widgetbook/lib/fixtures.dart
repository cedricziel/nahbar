import 'dart:convert';
import 'dart:typed_data';

import 'package:nahbar/demo_data.dart';
import 'package:nahbar/models.dart';

/// Fixed day of every use case, so weeks and months render the same on each
/// open: Monday, 7 December 2026.
final stichtag = DateTime(2026, 12, 7);

/// Anna Berger, Düsseldorf: the first person of the demo data.
Client get annaBerger => demoClients().first;

/// A second client for lists, taken from the same demo data.
Client get helmutKrause => demoClients()[1];

/// A carer from the demo data.
Employee get thomasKlein => demoEmployees()[1];

/// Everybody the fixtures show, by full name. The fixture test holds each to
/// the demo data: a public page names no real person.
List<String> get fixturePersonNames => [
  annaBerger.name,
  helmutKrause.name,
  thomasKlein.name,
];

/// Every name the demo data knows.
Set<String> get demoPersonNames => {
  for (final client in demoClients()) client.name,
  for (final employee in demoEmployees()) employee.name,
};

/// A tiny teal picture, the stand-in for a client's photo.
final Uint8List demoPhoto = base64Decode(
  'iVBORw0KGgoAAAANSUhEUgAAAAgAAAAICAIAAABLbSncAAAAEUlEQVR4nGPgL8vDihiGlgQApWE8wfekj3cAAAAASUVORK5CYII=',
);
