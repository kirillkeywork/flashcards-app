import 'ports.dart';

class GuestImportUseCase {
  final MutationQueue queue;
  final SyncClient client;

  const GuestImportUseCase({required this.queue, required this.client});

  /// Pushes all pending local mutations to the server after the user authenticates.
  /// On success, marks each mutation as synced.
  Future<void> execute({required String learnerId}) async {
    final pending = await queue.dequeuePending();
    if (pending.isEmpty) return;

    final result = await client.push(pending, []);
    final results = (result['results'] as List?) ?? [];
    final failedIds = <String>{};
    for (final r in results) {
      final status = r['status'] as String? ?? '';
      if (status == 'rejected_not_owned' || status == 'rejected_validation') {
        failedIds.add(r['mutation_id'] as String);
      }
    }
    for (final m in pending) {
      if (failedIds.contains(m.id)) {
        await queue.markFailed(m.id);
      } else {
        await queue.markSynced(m.id);
      }
    }
  }
}
