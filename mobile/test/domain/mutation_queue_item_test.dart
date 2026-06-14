import 'dart:convert';
import 'package:flutter_test/flutter_test.dart';
import 'package:flashcards_app/domain/mutation_queue_item.dart';

void main() {
  group('MutationQueueItem', () {
    test('serialises card.create to JSON without loss', () {
      final item = MutationQueueItem(
        id: 'mut-1',
        type: MutationType.cardCreate,
        payload: {
          'card_id': 'card-uuid',
          'set_id': 'set-uuid',
          'position': 0,
          'version': 1,
          'sides': [
            {'id': 'side-1', 'position': 1, 'content': 'front'},
          ],
        },
        occurredAt: DateTime.utc(2026, 6, 14),
      );

      final json = item.toJson();
      final decoded = jsonDecode(jsonEncode(json));

      expect(decoded['id'], 'mut-1');
      expect(decoded['type'], 'card.create');
      expect(decoded['payload']['card_id'], 'card-uuid');
      expect(decoded['payload']['sides'][0]['content'], 'front');
    });
  });
}
