import 'package:sqflite/sqflite.dart';
import '../../domain/set.dart';

class SetLocalRepo {
  final Database db;
  const SetLocalRepo(this.db);

  Future<void> save(FlashcardSet s) => db.insert(
        'sets',
        {
          'id': s.id,
          'learner_id': s.learnerId,
          'name': s.name,
          'version': s.version,
          'deleted_at': s.deletedAt?.toIso8601String(),
          'created_at': s.createdAt.toIso8601String(),
          'updated_at': s.updatedAt.toIso8601String(),
        },
        conflictAlgorithm: ConflictAlgorithm.replace,
      );

  Future<List<FlashcardSet>> findAll({DateTime? since}) async {
    String where = '';
    List<Object?> args = [];
    if (since != null) {
      where = 'WHERE updated_at > ?';
      args = [since.toIso8601String()];
    }
    final rows = await db.rawQuery('SELECT * FROM sets $where ORDER BY created_at', args);
    return rows.map(_fromRow).toList();
  }

  FlashcardSet _fromRow(Map<String, dynamic> r) => FlashcardSet(
        id: r['id'] as String,
        learnerId: r['learner_id'] as String,
        name: r['name'] as String,
        version: r['version'] as int,
        deletedAt: r['deleted_at'] != null ? DateTime.parse(r['deleted_at'] as String) : null,
        createdAt: DateTime.parse(r['created_at'] as String),
        updatedAt: DateTime.parse(r['updated_at'] as String),
      );
}
