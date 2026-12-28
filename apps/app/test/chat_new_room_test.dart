import 'dart:async';

import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';
import 'package:nahbar/api_client.dart';
import 'package:nahbar/chat_models.dart';
import 'package:nahbar/chat_new_room.dart';

import 'support/chat.dart';
import 'support/search_select.dart';
import 'support/text_contrast.dart';

const _long = 'Anna-Magdalena Berger-Schulte zu Hohenfelde-Lichtenberg';

const _me = ChatPerson(
  id: 'nh',
  name: 'Nicole Hartmann',
  roleKeys: ['teamleitung'],
);
const _people = [
  _me,
  ChatPerson(id: 'pl', name: 'Petra Lindner', roleKeys: ['betreuung']),
  ChatPerson(id: 'tk', name: 'Thomas Klein', roleKeys: ['betreuung']),
  ChatPerson(id: 'xx', name: _long, roleKeys: ['pdl', 'betreuung']),
];
const _roles = {
  'betreuung': 'Betreuungskraft',
  'teamleitung': 'Teamleitung',
  'pdl': 'Pflegedienstleitung',
};

/// What the dialog returned and created.
class _Run {
  final created = <ChatRoomDraft>[];
  bool? result;
}

Future<_Run> _open(
  WidgetTester tester, {
  double width = 1280,
  double height = 900,
  Brightness brightness = Brightness.light,
  double textScale = 1,
  ApiError? failure,
  List<ChatPerson> people = _people,
  Future<void>? saved,
}) async {
  final run = _Run();
  await pumpChat(
    tester,
    Builder(
      builder: (context) => TextButton(
        onPressed: () async => run.result = await showNewRoomDialog(
          context,
          me: _me,
          people: people,
          roles: _roles,
          onCreate: (room) async {
            if (failure != null) throw failure;
            run.created.add(room);
            await saved;
          },
        ),
        child: const Text('Öffnen'),
      ),
    ),
    width: width,
    height: height,
    brightness: brightness,
    textScale: textScale,
  );
  await tester.tap(find.text('Öffnen'));
  await tester.pumpAndSettle();
  return run;
}

Future<void> _tap(WidgetTester tester, Finder finder) async {
  await tester.ensureVisible(finder);
  await tester.pumpAndSettle();
  await tester.tap(finder);
  await tester.pumpAndSettle();
}

Future<void> _name(WidgetTester tester, String text) async {
  await tester.enterText(find.widgetWithText(TextField, 'Name'), text);
  await tester.pump();
}

bool _canCreate(WidgetTester tester) =>
    tester
        .widget<FilledButton>(
          find.ancestor(
            of: find.text('Raum anlegen'),
            matching: find.byType(FilledButton),
          ),
        )
        .onPressed !=
    null;

void main() {
  setUpAll(initChatTests);

  for (final width in chatWidths) {
    for (final brightness in Brightness.values) {
      testWidgets('fits ${width.toInt()} px in ${brightness.name} with long '
          'names and large text', (tester) async {
        await _open(tester, width: width, brightness: brightness, textScale: 2);
        // The disabled button is exempt from contrast, so give the room a name.
        await _name(tester, _long);
        await _tap(tester, find.text('Bestimmte Personen'));
        await searchAndSelect(
          tester,
          find.widgetWithText(TextField, 'Person suchen'),
          _long,
        );
        expect(tester.takeException(), isNull);
        expect(
          lowContrastTexts(
            tester,
            page: Theme.of(tester.element(find.byType(AlertDialog)))
                .colorScheme
                .surfaceContainerHigh,
          ),
          isEmpty,
        );
      });
    }
  }

  testWidgets('offers the three kinds of membership and no team', (
    tester,
  ) async {
    await _open(tester);
    expect(find.byType(RadioListTile<ChatMembership>), findsNWidgets(3));
    for (final label in [
      'Alle Mitarbeitenden',
      'Bestimmte Rollen',
      'Bestimmte Personen',
    ]) {
      expect(find.text(label), findsOneWidget);
    }
    expect(find.textContaining('Team'), findsNothing);
  });

  testWidgets('needs a name and a chosen membership', (tester) async {
    await _open(tester);
    expect(_canCreate(tester), false);
    await _name(tester, 'Frühdienst');
    expect(_canCreate(tester), false);
    await _tap(tester, find.text('Alle Mitarbeitenden'));
    expect(_canCreate(tester), true);
    await _name(tester, '  ');
    expect(_canCreate(tester), false);
  });

  testWidgets('creates a room for all staff', (tester) async {
    final run = await _open(tester);
    await _name(tester, ' Allgemeines ');
    await tester.enterText(
      find.widgetWithText(TextField, 'Wofür ist der Raum?'),
      'Alles für alle',
    );
    await _tap(tester, find.text('Alle Mitarbeitenden'));
    expect(
      find.text(
        '4 Personen sind sofort dabei, du eingeschlossen. Neue '
        'Mitarbeitende kommen automatisch dazu.',
      ),
      findsOneWidget,
    );
    await _tap(tester, find.text('Raum anlegen'));
    final room = run.created.single;
    expect(room.name, 'Allgemeines');
    expect(room.purpose, 'Alles für alle');
    expect(room.membership, ChatMembership.all);
    expect(room.roleKeys, isEmpty);
    expect(room.personIds, isEmpty);
    expect(run.result, true);
  });

  testWidgets('counts who holds the chosen roles, the creator or not', (
    tester,
  ) async {
    final run = await _open(tester);
    await _name(tester, 'Betreuung');
    await _tap(tester, find.text('Bestimmte Rollen'));
    expect(find.text('Wähle mindestens eine Rolle.'), findsOneWidget);
    expect(_canCreate(tester), false);

    await searchAndSelect(
      tester,
      find.widgetWithText(TextField, 'Rollen'),
      'Betreuungskraft',
    );
    expect(
      find.textContaining(
        '3 Personen sind sofort dabei, du nicht eingeschlossen.',
      ),
      findsOneWidget,
    );
    await searchAndSelect(
      tester,
      find.widgetWithText(TextField, 'Rollen'),
      'Teamleitung',
    );
    expect(
      find.text(
        '4 Personen sind sofort dabei, du eingeschlossen. Wer eine dieser '
        'Rollen erhält, kommt automatisch dazu.',
      ),
      findsOneWidget,
    );
    await _tap(tester, find.text('Raum anlegen'));
    expect(run.created.single.membership, ChatMembership.roles);
    expect(run.created.single.roleKeys, ['betreuung', 'teamleitung']);
    expect(run.created.single.personIds, isEmpty);
  });

  testWidgets('always includes the creator among chosen people', (
    tester,
  ) async {
    final run = await _open(tester);
    await _name(tester, 'Frühdienst');
    await _tap(tester, find.text('Bestimmte Personen'));
    expect(find.text('Nicole Hartmann (du)'), findsOneWidget);
    expect(find.byTooltip('Nicole Hartmann entfernen'), findsNothing);
    expect(find.byTooltip('Nicole Hartmann (du) entfernen'), findsNothing);
    expect(
      find.text(
        '1 Person ist sofort dabei, du eingeschlossen. Neue Mitarbeitende '
        'kommen hier nicht automatisch dazu.',
      ),
      findsOneWidget,
    );

    await searchAndSelect(
      tester,
      find.widgetWithText(TextField, 'Person suchen'),
      'Petra Lindner',
    );
    await searchAndSelect(
      tester,
      find.widgetWithText(TextField, 'Person suchen'),
      'Thomas Klein',
    );
    expect(find.textContaining('3 Personen sind sofort dabei'), findsOneWidget);
    await _tap(tester, find.byTooltip('Petra Lindner entfernen'));
    expect(find.textContaining('2 Personen sind sofort dabei'), findsOneWidget);

    await _tap(tester, find.text('Raum anlegen'));
    expect(run.created.single.membership, ChatMembership.people);
    expect(run.created.single.personIds, ['nh', 'tk']);
  });

  testWidgets('stays open and shows why the server refused', (tester) async {
    final run = await _open(
      tester,
      failure: const ApiError('Diesen Raum gibt es schon.', status: 409),
    );
    await _name(tester, 'Frühdienst');
    await _tap(tester, find.text('Alle Mitarbeitenden'));
    await _tap(tester, find.text('Raum anlegen'));
    expect(find.text('Diesen Raum gibt es schon.'), findsOneWidget);
    expect(run.result, isNull);
    expect(find.byType(AlertDialog), findsOneWidget);
  });

  testWidgets('tells people of one name apart by their role', (tester) async {
    const namesakes = [
      ChatPerson(id: 'a', name: 'Petra Lindner', role: 'PDL'),
      ChatPerson(id: 'b', name: 'Petra Lindner', role: 'Betreuungskraft'),
    ];
    final run = await _open(tester, people: namesakes);
    await _name(tester, 'Frühdienst');
    await _tap(tester, find.text('Bestimmte Personen'));
    await searchAndSelect(
      tester,
      find.widgetWithText(TextField, 'Person suchen'),
      'Petra Lindner · Betreuungskraft',
    );
    await _tap(tester, find.text('Raum anlegen'));
    expect(run.created.single.personIds, ['nh', 'b']);
  });

  testWidgets('nothing changes while the room is being created', (
    tester,
  ) async {
    final saved = Completer<void>();
    final run = await _open(tester, saved: saved.future);
    await _name(tester, 'Frühdienst');
    await _tap(tester, find.text('Bestimmte Personen'));
    await searchAndSelect(
      tester,
      find.widgetWithText(TextField, 'Person suchen'),
      'Petra Lindner',
    );
    await tester.ensureVisible(find.text('Raum anlegen'));
    await tester.tap(find.text('Raum anlegen'));
    await tester.pump();

    final name = find.widgetWithText(TextField, 'Name');
    await tester.enterText(name, 'Spätdienst');
    await tester.tap(
      find.byTooltip('Petra Lindner entfernen'),
      warnIfMissed: false,
    );
    await tester.pump();
    expect(tester.widget<TextField>(name).controller!.text, 'Frühdienst');
    expect(find.byTooltip('Petra Lindner entfernen'), findsOneWidget);

    saved.complete();
    await tester.pumpAndSettle();
    expect(run.result, true);
    expect(run.created.single.personIds, ['nh', 'pl']);
  });

  testWidgets('returns false when cancelled', (tester) async {
    final run = await _open(tester);
    await _tap(tester, find.text('Abbrechen'));
    expect(run.result, false);
    expect(run.created, isEmpty);
  });
}
