import '../domain/set.dart';
import '../domain/card.dart';
import '../domain/side.dart';
import '../domain/review_mark.dart';
import '../domain/mutation_queue_item.dart';

abstract class SetStore {
  Future<void> save(FlashcardSet s);
  Future<FlashcardSet?> findById(String id, String learnerId);
  Future<List<FlashcardSet>> findAll({String? learnerId});
}

abstract class CardStore {
  Future<void> save(FlashCard c);
  Future<List<FlashCard>> findBySet(String setId, String learnerId);
}

abstract class SideStore {
  Future<void> saveAll(List<Side> sides);
  Future<List<Side>> findByCard(String cardId);
}

abstract class ReviewMarkStore {
  Future<void> save(ReviewMark m);
}

abstract class MutationQueue {
  Future<void> enqueue(MutationQueueItem item);
  Future<List<MutationQueueItem>> dequeuePending();
  Future<void> markSynced(String id);
  Future<void> markFailed(String id);
}

abstract class SyncClient {
  Future<Map<String, dynamic>> push(
      List<MutationQueueItem> mutations, List<String> acknowledgedConflictIds);
  Future<Map<String, dynamic>> pull({DateTime? since});
}

abstract class SetSyncer {
  Future<void> applySnapshot(Map<String, dynamic> pullData, String learnerId);
}
