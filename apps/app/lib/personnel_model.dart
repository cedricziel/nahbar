/// The personnel record of an employee: what the personnel form asks. The
/// API only sends it to callers with `personalakte.lesen`; without it the
/// employee carries no record at all.
library;

const personnelGenders = {
  '': 'keine Angabe',
  'weiblich': 'weiblich',
  'maennlich': 'männlich',
  'divers': 'divers',
  'ohne_angabe': 'ohne Angabe',
};

const personnelStatuses = {
  '': 'keine Angabe',
  'ledig': 'ledig',
  'verheiratet': 'verheiratet',
  'eingetragene_partnerschaft': 'eingetragene Partnerschaft',
  'geschieden': 'geschieden',
  'verwitwet': 'verwitwet',
  'ohne_angabe': 'ohne Angabe',
};

/// The degrees of disability the API accepts: 20 to 100 in steps of ten.
const disabilityDegrees = [20, 30, 40, 50, 60, 70, 80, 90, 100];

class Personnel {
  const Personnel({
    this.birthName = '',
    this.gender = '',
    this.maritalStatus = '',
    this.birthDate,
    this.birthPlace = '',
    this.nationality = '',
    this.street = '',
    this.zip = '',
    this.city = '',
    this.privatePhone = '',
    this.privateEmail = '',
    this.emergencyName = '',
    this.emergencyRelation = '',
    this.emergencyPhone = '',
    this.severelyDisabled = false,
    this.disabilityDegree,
    this.previouslyEmployed = false,
    this.previousEmploymentUntil,
    this.healthInsurance = '',
    this.socialSecurityNumber = '',
    this.taxId = '',
    this.iban = '',
    this.accountHolder = '',
    this.otherMinijob = false,
    this.pensionInsuranceWaiver = false,
  });

  final String birthName;
  final String gender;
  final String maritalStatus;
  final DateTime? birthDate;
  final String birthPlace;
  final String nationality;
  final String street;
  final String zip;
  final String city;
  final String privatePhone;
  final String privateEmail;
  final String emergencyName;
  final String emergencyRelation;
  final String emergencyPhone;
  final bool severelyDisabled;
  final int? disabilityDegree;
  final bool previouslyEmployed;
  final DateTime? previousEmploymentUntil;
  final String healthInsurance;
  final String socialSecurityNumber;
  final String taxId;
  final String iban;
  final String accountHolder;
  final bool otherMinijob;
  final bool pensionInsuranceWaiver;

  /// Whether nothing is entered yet.
  bool get isEmpty => this == const Personnel();

  @override
  bool operator ==(Object other) =>
      other is Personnel && other.toString() == toString();

  @override
  int get hashCode => toString().hashCode;

  @override
  String toString() => [
    birthName,
    gender,
    maritalStatus,
    birthDate,
    birthPlace,
    nationality,
    street,
    zip,
    city,
    privatePhone,
    privateEmail,
    emergencyName,
    emergencyRelation,
    emergencyPhone,
    severelyDisabled,
    disabilityDegree,
    previouslyEmployed,
    previousEmploymentUntil,
    healthInsurance,
    socialSecurityNumber,
    taxId,
    iban,
    accountHolder,
    otherMinijob,
    pensionInsuranceWaiver,
  ].join('|');
}

/// An IBAN in blocks of four, as printed on a form: `DE89 3704 0044 0532 0130 00`.
String ibanInBlocks(String iban) {
  final compact = iban.replaceAll(RegExp(r'\s'), '');
  return [
    for (var i = 0; i < compact.length; i += 4)
      compact.substring(i, i + 4 > compact.length ? compact.length : i + 4),
  ].join(' ');
}
