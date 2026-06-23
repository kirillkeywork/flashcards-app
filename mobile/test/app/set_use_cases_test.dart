import 'package:flutter_test/flutter_test.dart';
import 'package:flashcards_app/app/ports.dart';
import 'package:flashcards_app/app/create_set_use_case.dart';
import 'package:flashcards_app/app/update_set_use_case.dart';
import 'package:flashcards_app/app/delete_set_use_case.dart';
import 'package:flashcards_app/domain/set.dart';
import 'package:flashcards_app/domain/errors.dart';
import 'package:flashcards_app/domain/mutation_queue_item.dart';

// ---- fakes ----

class FakeSetStore implements SetStore {
  final _sets = <String, FlashcardSet>{};

  @override
  Future<void> save(FlashcardSet s) async => _sets[s.id] = s;

  @override
  Future<FlashcardSet?> findById(String id, String learnerId) async => _sets[id];

  @override
  Future<List<FlashcardSet>> findAll({String? learnerId}) async =>
      _sets.values.where((s) => learnerId == null || s.learnerId == learnerId).toList();
}

class FakeMutationQueue implements MutationQueue {
  final _items = <MutationQueueItem>[];
  final _synced = <String>{};
  List<MutationQueueItem> get items => List.unmodifiable(_items);

  @override
  Future<void> enqueue(MutationQueueItem item) async => _items.add(item);

  @override
  Future<List<MutationQueueItem>> dequeuePending() async =>
      _items.where((i) => !_synced.contains(i.id)).toList();

  @override
  Future<void> markSynced(String id) async => _synced.add(id);

  @override
  Future<void> markFailed(String id) async {}
}

// ---- tests ----

void main() {
  const learnerId = 'learner-1';

  group('CreateSetUseCase', () {
    test('creates set locally and enqueues set.create mutation', () async {
      final store = FakeSetStore();
      final queue = FakeMutationQueue();
      final uc = CreateSetUseCase(sets: store, queue: queue);

      await uc.execute(learnerId: learnerId, name: 'Go Flashcards');

      final sets = await store.findAll(learnerId: learnerId);
      expect(sets.length, 1);
      expect(sets.first.name, 'Go Flashcards');
      expect(sets.first.isDeleted, isFalse);

      expect(queue.items.length, 1);
      expect(queue.items.first.type, MutationType.setCreate);
    });

    test('throws SetNameBlankError when name is blank', () async {
      final uc = CreateSetUseCase(sets: FakeSetStore(), queue: FakeMutationQueue());
      expect(() => uc.execute(learnerId: learnerId, name: '   '),
          throwsA(isA<SetNameBlankError>()));
    });
  });

  group('UpdateSetUseCase', () {
    test('updates name locally and enqueues set.update mutation', () async {
      final store = FakeSetStore();
      final queue = FakeMutationQueue();
      final now = DateTime.now().toUtc();
      final existing = FlashcardSet(
        id: 'set-1', learnerId: learnerId, name: 'Old Name', version: 1,
        createdAt: now, updatedAt: now,
      );
      await store.save(existing);
      final uc = UpdateSetUseCase(sets: store, queue: queue);

      await uc.execute(setId: 'set-1', learnerId: learnerId, newName: 'New Name');

      final updated = await store.findById('set-1', learnerId);
      expect(updated!.name, 'New Name');
      expect(queue.items.first.type, MutationType.setUpdate);
    });

    test('throws SetNameBlankError when name is blank', () async {
      final uc = UpdateSetUseCase(sets: FakeSetStore(), queue: FakeMutationQueue());
      expect(() => uc.execute(setId: 'set-1', learnerId: learnerId, newName: ''),
          throwsA(isA<SetNameBlankError>()));
    });
  });

  group('DeleteSetUseCase', () {
    test('soft-deletes set and enqueues set.delete mutation', () async {
      final store = FakeSetStore();
      final queue = FakeMutationQueue();
      final now = DateTime.now().toUtc();
      await store.save(FlashcardSet(
        id: 'set-2', learnerId: learnerId, name: 'My Set', version: 1,
        createdAt: now, updatedAt: now,
      ));
      final uc = DeleteSetUseCase(sets: store, queue: queue);

      await uc.execute(setId: 'set-2', learnerId: learnerId);

      final deleted = await store.findById('set-2', learnerId);
      expect(deleted!.isDeleted, isTrue);
      expect(queue.items.first.type, MutationType.setDelete);
    });
  });
}
