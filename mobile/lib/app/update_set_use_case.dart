import 'package:uuid/uuid.dart';
import '../domain/set.dart';
import '../domain/mutation_queue_item.dart';
import 'ports.dart';

class UpdateSetUseCase {
  final SetStore sets;
  final MutationQueue queue;
  const UpdateSetUseCase({required this.sets, required this.queue});

  Future<FlashcardSet> execute({
    required String setId,
    required String learnerId,
    required String newName,
  }) async {
    FlashcardSet.validateName(newName);
    final existing = await sets.findById(setId, learnerId);
    final now = DateTime.now().toUtc();
    final updated = FlashcardSet(
      id: setId,
      learnerId: learnerId,
      name: newName.trim(),
      version: (existing?.version ?? 0) + 1,
      deletedAt: existing?.deletedAt,
      createdAt: existing?.createdAt ?? now,
      updatedAt: now,
    );
    await sets.save(updated);
    await queue.enqueue(MutationQueueItem(
      id: const Uuid().v4(),
      type: MutationType.setUpdate,
      payload: {'set_id': setId, 'name': updated.name, 'version': updated.version},
      occurredAt: now,
    ));
    return updated;
  }
}
