import 'package:flutter/material.dart';
import '../../domain/card.dart';

class SetDetailScreen extends StatelessWidget {
  final String setName;
  final List<FlashCard> cards;
  final VoidCallback? onStartReview;
  final VoidCallback? onAddCard;

  /// Deletes the whole Set. AC-15 requires the Owner to confirm a deletion
  /// before it takes effect, so this is only invoked after the confirmation
  /// dialog is accepted. Optional: no delete action is shown when absent.
  final Future<void> Function()? onDelete;

  const SetDetailScreen({
    super.key,
    required this.setName,
    required this.cards,
    this.onStartReview,
    this.onAddCard,
    this.onDelete,
  });

  Future<void> _confirmAndDelete(BuildContext context) async {
    final confirmed = await showDialog<bool>(
      context: context,
      builder: (dialogContext) => AlertDialog(
        key: const Key('confirm_delete_dialog'),
        title: const Text('Delete this Set?'),
        content: const Text(
          'The Set and its Cards will be removed. This can be recovered for a '
          'limited time before it becomes permanent.',
        ),
        actions: [
          TextButton(
            key: const Key('cancel_delete_button'),
            onPressed: () => Navigator.of(dialogContext).pop(false),
            child: const Text('Cancel'),
          ),
          TextButton(
            key: const Key('confirm_delete_button'),
            onPressed: () => Navigator.of(dialogContext).pop(true),
            child: const Text('Delete'),
          ),
        ],
      ),
    );
    if (confirmed == true) {
      await onDelete!();
    }
  }

  @override
  Widget build(BuildContext context) {
    final activeCards = cards.where((c) => !c.isDeleted).toList();
    return Scaffold(
      appBar: AppBar(
        title: Text(setName),
        actions: [
          if (activeCards.isNotEmpty)
            IconButton(
              icon: const Icon(Icons.play_arrow),
              tooltip: 'Start Review',
              onPressed: onStartReview,
            ),
          if (onDelete != null)
            IconButton(
              key: const Key('delete_set_button'),
              icon: const Icon(Icons.delete_outline),
              tooltip: 'Delete Set',
              onPressed: () => _confirmAndDelete(context),
            ),
        ],
      ),
      body: activeCards.isEmpty
          ? const Center(child: Text('No cards yet. Add one!'))
          : ListView.builder(
              itemCount: activeCards.length,
              itemBuilder: (context, i) {
                return ListTile(
                  leading: Text('${i + 1}'),
                  title: Text('Card ${activeCards[i].id}'),
                );
              },
            ),
      floatingActionButton: FloatingActionButton(
        onPressed: onAddCard,
        child: const Icon(Icons.add),
      ),
    );
  }
}
