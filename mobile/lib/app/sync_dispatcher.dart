import 'ports.dart';

class SyncDispatcher {
  final MutationQueue queue;
  final SyncClient client;
  final SetSyncer syncer;
  final String learnerId;
  final int maxRetries;
  final Duration retryDelay;

  const SyncDispatcher({
    required this.queue,
    required this.client,
    required this.syncer,
    required this.learnerId,
    this.maxRetries = 3,
    this.retryDelay = const Duration(seconds: 2),
  });

  Future<void> sync() async {
    final pending = await queue.dequeuePending();
    if (pending.isEmpty) return;

    int attempt = 0;
    while (attempt < maxRetries) {
      attempt++;
      try {
        final result = await client.push(pending, []);
        // Mark all mutations based on per-mutation results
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

        // Pull latest state
        final snap = await client.pull();
        await syncer.applySnapshot(snap, learnerId);
        return;
      } catch (_) {
        if (attempt >= maxRetries) {
          for (final m in pending) {
            await queue.markFailed(m.id);
          }
          return;
        }
        if (retryDelay > Duration.zero) {
          await Future.delayed(retryDelay * attempt);
        }
      }
    }
  }
}
