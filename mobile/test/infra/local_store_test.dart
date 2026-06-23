import 'package:flutter_test/flutter_test.dart';
import 'package:sqflite_common_ffi/sqflite_ffi.dart';
import 'package:flashcards_app/domain/set.dart';
import 'package:flashcards_app/domain/mutation_queue_item.dart';
import 'package:flashcards_app/infra/local_store/set_local_repo.dart';
import 'package:flashcards_app/infra/local_store/mutation_queue_repo.dart';

Future<dynamic> openTestDb() async {
  sqfliteFfiInit();
  databaseFactory = databaseFactoryFfi;
  final db = await openDatabase(
    inMemoryDatabasePath,
    version: 1,
    onCreate: (db, _) async {
      await db.execute('''CREATE TABLE sets (
        id TEXT PRIMARY KEY, learner_id TEXT NOT NULL, name TEXT NOT NULL,
        version INTEGER NOT NULL DEFAULT 0, deleted_at TEXT,
        created_at TEXT NOT NULL, updated_at TEXT NOT NULL)''');
      await db.execute('''CREATE TABLE mutation_queue (
        id TEXT PRIMARY KEY, type TEXT NOT NULL, payload TEXT NOT NULL,
        occurred_at TEXT NOT NULL, synced INTEGER NOT NULL DEFAULT 0)''');
    },
  );
  return db;
}

void main() {
  late dynamic db;

  setUpAll(() async { db = await openTestDb(); });

  group('SetLocalRepo', () {
    test('save + findAll returns set including tombstone', () async {
      final repo = SetLocalRepo(db);
      final now = DateTime.utc(2026, 6, 14, 12);
      final s = FlashcardSet(
        id: 'set-1', learnerId: 'l-1', name: 'Test', version: 1,
        createdAt: now, updatedAt: now,
      );
      await repo.save(s);
      final found = await repo.findAll();
      expect(found, hasLength(1));
      expect(found.first.name, 'Test');

      // Tombstone
      final deleted = FlashcardSet(
        id: 'set-1', learnerId: 'l-1', name: 'Test', version: 2,
        deletedAt: DateTime.utc(2026, 6, 15),
        createdAt: now, updatedAt: DateTime.utc(2026, 6, 15),
      );
      await repo.save(deleted);
      final withTombstone = await repo.findAll();
      expect(withTombstone.first.isDeleted, isTrue);
    });
  });

  group('MutationQueueRepo', () {
    test('enqueue → dequeuePending → markSynced removes from pending', () async {
      final repo = MutationQueueRepo(db);
      final item = MutationQueueItem(
        id: 'mut-1',
        type: MutationType.cardCreate,
        payload: {'card_id': 'c1', 'set_id': 's1', 'position': 0, 'version': 1, 'sides': []},
        occurredAt: DateTime.utc(2026, 6, 14),
      );
      await repo.enqueue(item);
      final pending = await repo.dequeuePending();
      expect(pending, hasLength(greaterThanOrEqualTo(1)));

      await repo.markSynced('mut-1');
      final afterSync = await repo.dequeuePending();
      expect(afterSync.where((m) => m.id == 'mut-1'), isEmpty);
    });
  });
}
