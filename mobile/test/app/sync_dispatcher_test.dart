import 'package:flutter_test/flutter_test.dart';
import 'package:flashcards_app/app/ports.dart';
import 'package:flashcards_app/app/sync_dispatcher.dart';
import 'package:flashcards_app/domain/errors.dart';
import 'package:flashcards_app/domain/mutation_queue_item.dart';
import 'package:flashcards_app/domain/set.dart';

// ---- fakes ----

class FakeMutationQueue implements MutationQueue {
  final List<MutationQueueItem> pending;
  final Set<String> synced = {};
  final Set<String> failed = {};
  bool enqueued = false;

  FakeMutationQueue(this.pending);

  @override
  Future<void> enqueue(MutationQueueItem item) async => enqueued = true;

  @override
  Future<List<MutationQueueItem>> dequeuePending() async => pending;

  @override
  Future<void> markSynced(String id) async => synced.add(id);

  @override
  Future<void> markFailed(String id) async => failed.add(id);
}

class FakeSetStore implements SetStore {
  @override Future<void> save(FlashcardSet s) async {}
  @override Future<FlashcardSet?> findById(String id, String learnerId) async => null;
  @override Future<List<FlashcardSet>> findAll({String? learnerId}) async => [];
}

class FakeSyncClient implements SyncClient {
  int calls = 0;
  final int failFirst; // fail this many times before succeeding
  final Map<String, dynamic> pushResult;

  FakeSyncClient({this.failFirst = 0, this.pushResult = const {'results': []}});

  @override
  Future<Map<String, dynamic>> push(
      List<MutationQueueItem> mutations, List<String> acknowledgedConflictIds) async {
    calls++;
    if (calls <= failFirst) throw Exception('network error');
    return pushResult;
  }

  @override
  Future<Map<String, dynamic>> pull({DateTime? since}) async => {
    'sets': [], 'cards': [], 'sides': [], 'conflict_copies': [],
    'synced_at': DateTime.now().toIso8601String(),
  };
}

class FakeSetSyncer implements SetSyncer {
  @override
  Future<void> applySnapshot(Map<String, dynamic> pullData, String learnerId) async {}
}

// ---- helpers ----

MutationQueueItem makeMutation(String id) => MutationQueueItem(
  id: id,
  type: MutationType.setCreate,
  payload: {'set_id': 'set-$id', 'name': 'Test', 'version': 1},
  occurredAt: DateTime.now().toUtc(),
);

// ---- tests ----

void main() {
  test('SyncDispatcher drains queue and marks mutations synced on success', () async {
    final mut = makeMutation('m1');
    final queue = FakeMutationQueue([mut]);
    final client = FakeSyncClient();
    final syncer = FakeSetSyncer();

    final dispatcher = SyncDispatcher(queue: queue, client: client, syncer: syncer, learnerId: 'l-1');
    await dispatcher.sync();

    expect(queue.synced.contains('m1'), isTrue);
    expect(queue.failed.isEmpty, isTrue);
  });

  test('SyncDispatcher retries up to 3 times before marking failed', () async {
    final mut = makeMutation('m2');
    final queue = FakeMutationQueue([mut]);
    final client = FakeSyncClient(failFirst: 10); // always fails
    final syncer = FakeSetSyncer();

    final dispatcher = SyncDispatcher(
      queue: queue, client: client, syncer: syncer, learnerId: 'l-1',
      maxRetries: 3, retryDelay: Duration.zero,
    );
    await dispatcher.sync();

    expect(queue.failed.contains('m2'), isTrue);
    expect(client.calls, 3);
  });

  test('SyncDispatcher succeeds after transient failures within retry budget', () async {
    final mut = makeMutation('m3');
    final queue = FakeMutationQueue([mut]);
    final client = FakeSyncClient(failFirst: 2); // fails twice then succeeds
    final syncer = FakeSetSyncer();

    final dispatcher = SyncDispatcher(
      queue: queue, client: client, syncer: syncer, learnerId: 'l-1',
      maxRetries: 3, retryDelay: Duration.zero,
    );
    await dispatcher.sync();

    expect(queue.synced.contains('m3'), isTrue);
    expect(client.calls, 3);
  });

  test('SyncDispatcher with empty queue makes no push call', () async {
    final queue = FakeMutationQueue([]);
    final client = FakeSyncClient();
    final syncer = FakeSetSyncer();

    final dispatcher = SyncDispatcher(queue: queue, client: client, syncer: syncer, learnerId: 'l-1');
    await dispatcher.sync();

    expect(client.calls, 0);
  });

  test('SyncDispatcher refuses sync for a Guest and preserves local data (AC-13)', () async {
    final mut = makeMutation('g1');
    final queue = FakeMutationQueue([mut]);
    final client = FakeSyncClient();
    final syncer = FakeSetSyncer();

    final dispatcher = SyncDispatcher(
      queue: queue, client: client, syncer: syncer, learnerId: '', isGuest: true,
    );

    await expectLater(dispatcher.sync(), throwsA(isA<AccountRequiredError>()));
    // No network call, and the Guest's queued mutation is left intact on-device.
    expect(client.calls, 0);
    expect(queue.synced.isEmpty, isTrue);
    expect(queue.failed.isEmpty, isTrue);
  });
}
