import '../domain/errors.dart';
import 'ports.dart';

class SyncDispatcher {
  final MutationQueue queue;
  final SyncClient client;
  final SetSyncer syncer;
  final String learnerId;

  /// True when the current session is a Guest (no account). Sync is an
  /// account-only action; a Guest attempt is refused without touching the
  /// local queue so on-device data is preserved (AC-13).
  final bool isGuest;
  final int maxRetries;
  final Duration retryDelay;

  const SyncDispatcher({
    required this.queue,
    required this.client,
    required this.syncer,
    required this.learnerId,
    this.isGuest = false,
    this.maxRetries = 3,
    this.retryDelay = const Duration(seconds: 2),
  });

  Future<void> sync() async {
    if (isGuest) {
      // Refuse before dequeuing — the Guest's local mutations stay on-device.
      throw const AccountRequiredError();
    }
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
