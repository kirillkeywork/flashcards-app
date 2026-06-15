import 'package:flutter/material.dart';
import '../../domain/card.dart';

class SetDetailScreen extends StatelessWidget {
  final String setName;
  final List<FlashCard> cards;
  final VoidCallback? onStartReview;
  final VoidCallback? onAddCard;

  const SetDetailScreen({
    super.key,
    required this.setName,
    required this.cards,
    this.onStartReview,
    this.onAddCard,
  });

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
