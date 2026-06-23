import 'package:uuid/uuid.dart';
import '../domain/card.dart';
import '../domain/side.dart';
import '../domain/review_mark.dart';
import '../domain/mutation_queue_item.dart';
import 'ports.dart';

class ReviewSession {
  final List<FlashCard> cards;
  final Map<String, List<Side>> sidesByCard;
  final Set<String> _marked = {};

  ReviewSession({required this.cards, required this.sidesByCard});

  bool get isComplete => _marked.length >= cards.length;

  void markCard(String cardId) => _marked.add(cardId);
}

class ReviewSessionUseCase {
  final CardStore cards;
  final SideStore sides;
  final ReviewMarkStore marks;
  final MutationQueue queue;

  const ReviewSessionUseCase({
    required this.cards,
    required this.sides,
    required this.marks,
    required this.queue,
  });

  Future<ReviewSession> start({required String setId, required String learnerId}) async {
    final sessionCards = await cards.findBySet(setId, learnerId);
    final sidesByCard = <String, List<Side>>{};
    for (final c in sessionCards) {
      sidesByCard[c.id] = await sides.findByCard(c.id);
    }
    return ReviewSession(cards: sessionCards, sidesByCard: sidesByCard);
  }

  Future<void> recordMark({
    required ReviewSession session,
    required String cardId,
    required String learnerId,
    required bool known,
  }) async {
    final now = DateTime.now().toUtc();
    final markId = const Uuid().v4();
    final mark = ReviewMark(
      id: markId, learnerId: learnerId, cardId: cardId, known: known, createdAt: now,
    );
    await marks.save(mark);
    await queue.enqueue(MutationQueueItem(
      id: markId,
      type: MutationType.reviewMarkCreate,
      payload: {'mark_id': markId, 'card_id': cardId, 'known': known},
      occurredAt: now,
    ));
    session.markCard(cardId);
  }
}
