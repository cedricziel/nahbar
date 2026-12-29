import 'api_mapping.dart';

/// A message the privacy search found, in any room of the tenant.
class ChatPrivacyHit {
  ChatPrivacyHit.fromJson(Json data)
    : id = data['id'] as String,
      roomName = data['roomName'] as String,
      roomArchived = data['roomArchived'] as bool? ?? false,
      reply = data['parentId'] != null,
      at = DateTime.parse(data['at'] as String).toLocal(),
      author = (data['author'] as Json)['name'] as String,
      text = data['text'] as String;

  final String id;
  final String roomName;
  final bool roomArchived;
  final bool reply;
  final DateTime at;
  final String author;
  final String text;
}

/// The newest hits and the number of all matching messages.
typedef ChatPrivacyHits = ({List<ChatPrivacyHit> items, int total});
