import 'package:flutter/material.dart';

/// Shown when the sync engine produced a conflict copy for a card.
/// The user can restore the losing version (re-queues it as a card.update)
/// or dismiss the notification.
class ConflictNotificationScreen extends StatelessWidget {
  final String conflictId;
  final String cardId;
  final Future<void> Function(String conflictId) onRestore;
  final VoidCallback onDismiss;

  const ConflictNotificationScreen({
    super.key,
    required this.conflictId,
    required this.cardId,
    required this.onRestore,
    required this.onDismiss,
  });

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      appBar: AppBar(title: const Text('Sync Conflict')),
      body: Padding(
        padding: const EdgeInsets.all(24),
        child: Column(
          mainAxisAlignment: MainAxisAlignment.center,
          children: [
            const Icon(Icons.warning_amber_rounded, size: 64, color: Colors.orange),
            const SizedBox(height: 16),
            const Text(
              'A conflict was detected while syncing this card. '
              'A backup copy was saved. Would you like to restore it?',
              textAlign: TextAlign.center,
            ),
            const SizedBox(height: 32),
            Row(
              mainAxisAlignment: MainAxisAlignment.spaceEvenly,
              children: [
                OutlinedButton(
                  key: const Key('dismiss_button'),
                  onPressed: onDismiss,
                  child: const Text('Dismiss'),
                ),
                ElevatedButton(
                  key: const Key('restore_button'),
                  onPressed: () => onRestore(conflictId),
                  child: const Text('Restore'),
                ),
              ],
            ),
          ],
        ),
      ),
    );
  }
}
