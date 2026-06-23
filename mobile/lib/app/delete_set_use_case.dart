import 'package:uuid/uuid.dart';
import '../domain/set.dart';
import '../domain/mutation_queue_item.dart';
import 'ports.dart';

class DeleteSetUseCase {
  final SetStore sets;
  final MutationQueue queue;
  const DeleteSetUseCase({required this.sets, required this.queue});

  Future<void> execute({required String setId, required String learnerId}) async {
    final existing = await sets.findById(setId, learnerId);
    final now = DateTime.now().toUtc();
    final nextVersion = (existing?.version ?? 0) + 1;
    final deleted = FlashcardSet(
      id: setId,
      learnerId: learnerId,
      name: existing?.name ?? '',
      version: nextVersion,
      deletedAt: now,
      createdAt: existing?.createdAt ?? now,
      updatedAt: now,
    );
    await sets.save(deleted);
    await queue.enqueue(MutationQueueItem(
      id: const Uuid().v4(),
      type: MutationType.setDelete,
      payload: {'set_id': setId, 'version': nextVersion},
      occurredAt: now,
    ));
  }
}
