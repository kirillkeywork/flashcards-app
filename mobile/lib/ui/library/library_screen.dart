import 'package:flutter/material.dart';
import '../../domain/set.dart';

class LibraryScreen extends StatelessWidget {
  final List<FlashcardSet> sets;
  final VoidCallback onCreateSet;
  final void Function(FlashcardSet)? onTapSet;

  const LibraryScreen({
    super.key,
    required this.sets,
    required this.onCreateSet,
    this.onTapSet,
  });

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      appBar: AppBar(title: const Text('My Flashcard Sets')),
      body: sets.isEmpty
          ? const Center(child: Text('No flashcard sets yet. Create one!'))
          : ListView.builder(
              itemCount: sets.length,
              itemBuilder: (context, i) {
                final s = sets[i];
                return ListTile(
                  title: Text(s.name),
                  onTap: onTapSet != null ? () => onTapSet!(s) : null,
                );
              },
            ),
      floatingActionButton: FloatingActionButton(
        onPressed: onCreateSet,
        child: const Icon(Icons.add),
      ),
    );
  }
}
