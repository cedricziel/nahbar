import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:intl/date_symbol_data_local.dart';
import 'package:nahbar/api_mapping.dart';
import 'package:nahbar/app_state.dart';
import 'package:nahbar/models.dart';
import 'package:nahbar/personnel_model.dart';
import 'package:nahbar/screens/employee_personnel.dart';
import 'package:nahbar/theme.dart';

import 'master_data_test.dart' show pumpHost;
import 'support/csv_capture.dart';
import 'support/search_select.dart';

const _sizes = [Size(320, 1200), Size(1280, 1200)];

void main() {
  setUpAll(() => initializeDateFormatting('de_DE'));

  AppState? original;
  void signIn(String role) => original = demoSavingFiles(role: role).original;
  tearDown(() {
    if (original case final saved?) appState = saved;
    original = null;
  });

  Employee employee({String type = 'part_time', Map<String, dynamic>? extra}) =>
      employeeFromJson({
        'id': 'petra-$type',
        'firstName': 'Petra',
        'lastName': 'Muster',
        'team': 'A',
        'employmentType': type,
        'weeklyHours': 20,
        ...?extra,
      });

  Finder field(String label) => find.widgetWithText(TextField, label);

  test('the personnel record travels to and from the API', () {
    final record = personnelFromJson({
      'birthName': 'Schneider',
      'maritalStatus': 'verheiratet',
      'birthDate': '1969-03-08T00:00:00Z',
      'emergencyContact': {'name': 'Hans', 'relation': 'Sohn', 'phone': '0171'},
      'severelyDisabled': true,
      'disabilityDegree': 50,
      'iban': 'DE89370400440532013000',
    });
    expect(record.birthDate, DateTime(1969, 3, 8));
    expect(record.emergencyName, 'Hans');
    expect(record.disabilityDegree, 50);
    final json = personnelToJson(record);
    expect(json['birthDate'], '1969-03-08');
    expect((json['emergencyContact'] as Map)['phone'], '0171');
    expect(json['disabilityDegree'], 50);
    expect(
      personnelToJson(
        const Personnel(disabilityDegree: 50),
      )['disabilityDegree'],
      isNull,
      reason: 'without a severe disability no degree is sent',
    );
    expect(
      ibanInBlocks('DE89370400440532013000'),
      'DE89 3704 0044 0532 0130 00',
    );
  });

  test('an employee without the personnel permission carries no record', () {
    expect(employeeFromJson({'id': 'e1'}).personnel, isNull);
    expect(
      employeeFromJson({'id': 'e1', 'personnel': {}}).personnel,
      isNotNull,
    );
    expect(employeeToJson(employee()).containsKey('personnel'), isFalse);
  });

  testWidgets('a missing home address shows why its trips stay incomplete', (
    tester,
  ) async {
    signIn('pdl');
    await tester.pumpWidget(
      MaterialApp(
        theme: buildNahbarTheme(),
        home: SingleChildScrollView(
          child: EmployeePersonnelSection(
            employee: employee(
              extra: {
                'positionStatus': 'open',
                'personnel': <String, dynamic>{},
              },
            ),
          ),
        ),
      ),
    );
    expect(find.text('Position noch nicht ermittelt'), findsOneWidget);
    expect(find.text('Position setzen'), findsOneWidget);
  });

  for (final size in _sizes) {
    final at = '${size.width.toInt()} px';

    // Story: mitarbeiter-erfassung: Personalbogen erfassen
    testWidgets('the personnel form is entered at $at', (tester) async {
      signIn('buero');
      final petra = employee(extra: {'personnel': <String, dynamic>{}});
      appState.employees.add(petra);
      await pumpHost(
        tester,
        (context) => showPersonnelDialog(context, petra),
        size: size,
      );
      await searchAndSelect(
        tester,
        find.widgetWithText(TextField, 'Familienstand'),
        'verheiratet',
      );
      await tester.enterText(field('Geburtsname'), 'Schneider');
      await tester.enterText(field('Krankenkasse'), 'AOK Rheinland/Hamburg');
      await tester.enterText(
        field('Sozialversicherungsnummer'),
        '12010190A123',
      );
      await tester.enterText(field('IBAN'), 'DE89370400440532013000');
      expect(tester.takeException(), isNull);
      await tester.tap(find.text('Speichern'));
      await tester.pumpAndSettle();

      final saved = appState.employees.firstWhere((e) => e.id == petra.id);
      expect(saved.personnel!.birthName, 'Schneider');
      expect(saved.personnel!.maritalStatus, 'verheiratet');
      expect(saved.personnel!.healthInsurance, 'AOK Rheinland/Hamburg');
      expect(saved.personnel!.iban, 'DE89370400440532013000');
    });

    // Story: mitarbeiter-erfassung: Personalbogen erfassen
    testWidgets('the section shows the form with the IBAN in blocks at $at', (
      tester,
    ) async {
      signIn('buero');
      tester.view.physicalSize = size;
      tester.view.devicePixelRatio = 1;
      addTearDown(tester.view.reset);
      tester.platformDispatcher.textScaleFactorTestValue = 0.6;
      addTearDown(tester.platformDispatcher.clearAllTestValues);
      final petra = employee(
        extra: {
          'personnel': {
            'birthName': 'Schneider',
            'maritalStatus': 'verheiratet',
            'healthInsurance': 'AOK Rheinland/Hamburg',
            'iban': 'DE89370400440532013000',
          },
        },
      );
      await tester.pumpWidget(
        MaterialApp(
          theme: buildNahbarTheme(),
          home: Scaffold(
            body: SingleChildScrollView(
              child: EmployeePersonnelSection(employee: petra),
            ),
          ),
        ),
      );
      await tester.pumpAndSettle();
      expect(find.text('Personalangaben'), findsOneWidget);
      expect(find.text('Schneider'), findsOneWidget);
      expect(find.text('verheiratet'), findsOneWidget);
      expect(find.text('AOK Rheinland/Hamburg'), findsOneWidget);
      expect(find.text('DE89 3704 0044 0532 0130 00'), findsOneWidget);
      expect(find.text('Weiterer Minijob'), findsNothing);
      expect(tester.takeException(), isNull);
    });

    // Story: mitarbeiter-erfassung: Minijob-Angaben nur bei Minijob
    for (final minijob in [false, true]) {
      testWidgets(
        'the minijob questions ${minijob ? 'show' : 'stay hidden'} at $at',
        (tester) async {
          signIn('buero');
          final person = employee(
            type: minijob ? 'minijob' : 'part_time',
            extra: {'personnel': <String, dynamic>{}},
          );
          await pumpHost(
            tester,
            (context) => showPersonnelDialog(context, person),
            size: size,
          );
          expect(
            find.text('Weiterer Minijob', skipOffstage: false),
            minijob ? findsOneWidget : findsNothing,
          );
          expect(
            find.text(
              'Befreiung von der Rentenversicherung',
              skipOffstage: false,
            ),
            minijob ? findsOneWidget : findsNothing,
          );
        },
      );
    }

    // Story: mitarbeiter-erfassung: Teamleitung sieht keine Personalangaben
    testWidgets('a team lead sees no personnel section at $at', (tester) async {
      signIn('teamleitung');
      expect(appState.can('personalakte.lesen'), isFalse);
      expect(showsPersonnel(employee()), isFalse);
      signIn('pdl');
      expect(showsPersonnel(employee()), isTrue);
      expect(appState.can('personalakte.bearbeiten'), isFalse);
      signIn('buero');
      expect(appState.can('personalakte.bearbeiten'), isTrue);
    });
  }
}
