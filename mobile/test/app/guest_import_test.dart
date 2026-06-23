import 'package:flutter_test/flutter_test.dart';
import 'package:flashcards_app/app/ports.dart';
import 'package:flashcards_app/app/guest_import_use_case.dart';
import 'package:flashcards_app/domain/mutation_queue_item.dart';
import 'package:flashcards_app/domain/set.dart';

// ---- fakes ----

class FakeMutationQueue implements MutationQueue {
  final List<MutationQueueItem> _items;
  final Set<String> _synced = {};

  FakeMutationQueue(this._items);

  @override
  Future<void> enqueue(MutationQueueItem item) async => _items.add(item);

  @override
  Future<List<MutationQueueItem>> dequeuePending() async =>
      _items.where((i) => !_synced.contains(i.id)).toList();

  @override
  Future<void> markSynced(String id) async => _synced.add(id);

  @override
  Future<void> markFailed(String id) async {}

  Set<String> get synced => _synced;
}

class FakeSetStore implements SetStore {
  @override Future<void> save(FlashcardSet s) async {}
  @override Future<FlashcardSet?> findById(String id, String learnerId) async => null;
  @override Future<List<FlashcardSet>> findAll({String? learnerId}) async => [];
}

class FakeSyncClient implements SyncClient {
  List<MutationQueueItem>? pushedMutations;

  @override
  Future<Map<String, dynamic>> push(
      List<MutationQueueItem> mutations, List<String> acknowledgedConflictIds) async {
    pushedMutations = mutations;
    return {'results': mutations.map((m) => {'mutation_id': m.id, 'status': 'applied'}).toList()};
  }

  @override
  Future<Map<String, dynamic>> pull({DateTime? since}) async =>
      {'sets': [], 'cards': [], 'sides': [], 'conflict_copies': [],
       'synced_at': DateTime.now().toIso8601String()};
}

// ---- tests ----

void main() {
  MutationQueueItem makeItem(String id) => MutationQueueItem(
    id: id, type: MutationType.setCreate,
    payload: {'set_id': 'set-$id', 'name': 'Imported', 'version': 1},
    occurredAt: DateTime.now().toUtc(),
  );

  test('GuestImportUseCase pushes all pending mutations and marks them synced', () async {
    final items = [makeItem('m1'), makeItem('m2')];
    final queue = FakeMutationQueue(items);
    final client = FakeSyncClient();

    final uc = GuestImportUseCase(queue: queue, client: client);
    await uc.execute(learnerId: 'learner-1');

    expect(client.pushedMutations!.length, 2);
    expect(queue.synced, containsAll(['m1', 'm2']));
  });

  test('GuestImportUseCase with empty queue pushes nothing', () async {
    final queue = FakeMutationQueue([]);
    final client = FakeSyncClient();

    final uc = GuestImportUseCase(queue: queue, client: client);
    await uc.execute(learnerId: 'learner-1');

    expect(client.pushedMutations, isNull);
  });
}
