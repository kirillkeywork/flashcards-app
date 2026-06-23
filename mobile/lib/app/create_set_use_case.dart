import 'package:uuid/uuid.dart';
import '../domain/set.dart';
import '../domain/mutation_queue_item.dart';
import 'ports.dart';

class CreateSetUseCase {
  final SetStore sets;
  final MutationQueue queue;
  const CreateSetUseCase({required this.sets, required this.queue});

  Future<FlashcardSet> execute({required String learnerId, required String name}) async {
    FlashcardSet.validateName(name);
    final now = DateTime.now().toUtc();
    final id = const Uuid().v4();
    final s = FlashcardSet(
      id: id, learnerId: learnerId, name: name.trim(),
      version: 1, createdAt: now, updatedAt: now,
    );
    await sets.save(s);
    await queue.enqueue(MutationQueueItem(
      id: const Uuid().v4(),
      type: MutationType.setCreate,
      payload: {'set_id': id, 'name': s.name, 'version': 1},
      occurredAt: now,
    ));
    return s;
  }
}
