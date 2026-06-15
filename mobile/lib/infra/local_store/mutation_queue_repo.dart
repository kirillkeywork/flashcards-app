import 'dart:convert';
import 'package:sqflite/sqflite.dart';
import '../../domain/mutation_queue_item.dart';

class MutationQueueRepo {
  final Database db;
  const MutationQueueRepo(this.db);

  Future<void> enqueue(MutationQueueItem item) => db.insert(
        'mutation_queue',
        {
          'id': item.id,
          'type': item.type.value,
          'payload': jsonEncode(item.payload),
          'occurred_at': item.occurredAt.toIso8601String(),
          'synced': 0,
        },
        conflictAlgorithm: ConflictAlgorithm.ignore,
      );

  Future<List<MutationQueueItem>> dequeuePending() async {
    final rows = await db.query('mutation_queue', where: 'synced = 0', orderBy: 'occurred_at');
    return rows.map(_fromRow).toList();
  }

  Future<void> markSynced(String id) =>
      db.update('mutation_queue', {'synced': 1}, where: 'id = ?', whereArgs: [id]);

  Future<void> markFailed(String id) =>
      db.update('mutation_queue', {'synced': -1}, where: 'id = ?', whereArgs: [id]);

  MutationQueueItem _fromRow(Map<String, dynamic> r) {
    final typeStr = r['type'] as String;
    final type = MutationType.values.firstWhere((t) => t.value == typeStr);
    return MutationQueueItem(
      id: r['id'] as String,
      type: type,
      payload: jsonDecode(r['payload'] as String) as Map<String, dynamic>,
      occurredAt: DateTime.parse(r['occurred_at'] as String),
    );
  }
}
