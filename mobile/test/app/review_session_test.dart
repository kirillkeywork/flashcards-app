import 'package:flutter_test/flutter_test.dart';
import 'package:flashcards_app/app/ports.dart';
import 'package:flashcards_app/app/review_session_use_case.dart';
import 'package:flashcards_app/domain/card.dart';
import 'package:flashcards_app/domain/side.dart';
import 'package:flashcards_app/domain/review_mark.dart';
import 'package:flashcards_app/domain/mutation_queue_item.dart';

// ---- fakes ----

class FakeCardStore implements CardStore {
  final _cards = <String, FlashCard>{};
  void add(FlashCard c) => _cards[c.id] = c;

  @override
  Future<List<FlashCard>> findBySet(String setId, String learnerId) async =>
      _cards.values.where((c) => c.setId == setId && !c.isDeleted).toList();

  @override
  Future<void> save(FlashCard c) async => _cards[c.id] = c;
}

class FakeSideStore implements SideStore {
  final _sides = <String, Side>{};
  void add(Side s) => _sides[s.id] = s;

  @override
  Future<List<Side>> findByCard(String cardId) async =>
      _sides.values.where((s) => s.cardId == cardId).toList();

  @override
  Future<void> saveAll(List<Side> sides) async {
    for (final s in sides) { _sides[s.id] = s; }
  }
}

class FakeReviewMarkStore implements ReviewMarkStore {
  final _marks = <ReviewMark>[];

  @override
  Future<void> save(ReviewMark m) async => _marks.add(m);
}

class FakeMutationQueue implements MutationQueue {
  final _items = <MutationQueueItem>[];
  List<MutationQueueItem> get items => List.unmodifiable(_items);

  @override
  Future<void> enqueue(MutationQueueItem item) async => _items.add(item);

  @override
  Future<List<MutationQueueItem>> dequeuePending() async => _items;

  @override
  Future<void> markSynced(String id) async {}

  @override
  Future<void> markFailed(String id) async {}
}

// ---- tests ----

void main() {
  const learnerId = 'learner-1';
  const setId = 'set-1';

  FlashCard makeCard(String id) {
    final now = DateTime.now().toUtc();
    return FlashCard(
      id: id, setId: setId, learnerId: learnerId,
      position: 1, version: 1, createdAt: now, updatedAt: now,
    );
  }

  test('ReviewSessionUseCase loads non-deleted cards for set', () async {
    final cards = FakeCardStore();
    final sides = FakeSideStore();
    final marks = FakeReviewMarkStore();
    final queue = FakeMutationQueue();
    cards.add(makeCard('card-1'));
    cards.add(makeCard('card-2'));

    final uc = ReviewSessionUseCase(cards: cards, sides: sides, marks: marks, queue: queue);
    final session = await uc.start(setId: setId, learnerId: learnerId);

    expect(session.cards.length, 2);
    expect(session.isComplete, isFalse);
  });

  test('ReviewSessionUseCase records known mark and enqueues review_mark.create', () async {
    final cards = FakeCardStore();
    final sides = FakeSideStore();
    final marks = FakeReviewMarkStore();
    final queue = FakeMutationQueue();
    cards.add(makeCard('card-1'));

    final uc = ReviewSessionUseCase(cards: cards, sides: sides, marks: marks, queue: queue);
    final session = await uc.start(setId: setId, learnerId: learnerId);
    await uc.recordMark(session: session, cardId: 'card-1', learnerId: learnerId, known: true);

    expect(queue.items.length, 1);
    expect(queue.items.first.type, MutationType.reviewMarkCreate);
    expect(queue.items.first.payload['known'], isTrue);
  });

  test('ReviewSessionUseCase isComplete when all cards marked', () async {
    final cards = FakeCardStore();
    final sides = FakeSideStore();
    final marks = FakeReviewMarkStore();
    final queue = FakeMutationQueue();
    cards.add(makeCard('card-1'));

    final uc = ReviewSessionUseCase(cards: cards, sides: sides, marks: marks, queue: queue);
    final session = await uc.start(setId: setId, learnerId: learnerId);
    await uc.recordMark(session: session, cardId: 'card-1', learnerId: learnerId, known: false);

    expect(session.isComplete, isTrue);
  });
}
