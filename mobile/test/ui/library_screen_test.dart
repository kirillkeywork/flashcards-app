import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:flashcards_app/ui/library/library_screen.dart';
import 'package:flashcards_app/domain/set.dart';

void main() {
  final now = DateTime.utc(2026, 6, 15, 10);

  FlashcardSet makeSet(String id, String name) => FlashcardSet(
    id: id, learnerId: 'l-1', name: name, version: 1,
    createdAt: now, updatedAt: now,
  );

  Widget wrap(Widget child) => MaterialApp(home: child);

  group('LibraryScreen', () {
    testWidgets('shows empty-state message when no sets', (tester) async {
      await tester.pumpWidget(wrap(LibraryScreen(sets: const [], onCreateSet: () {})));
      expect(find.text('No flashcard sets yet. Create one!'), findsOneWidget);
    });

    testWidgets('shows set names when sets exist', (tester) async {
      final sets = [makeSet('s1', 'Go Basics'), makeSet('s2', 'Dart Patterns')];
      await tester.pumpWidget(wrap(LibraryScreen(sets: sets, onCreateSet: () {})));
      expect(find.text('Go Basics'), findsOneWidget);
      expect(find.text('Dart Patterns'), findsOneWidget);
    });

    testWidgets('does not show empty-state when sets exist', (tester) async {
      final sets = [makeSet('s1', 'Go Basics')];
      await tester.pumpWidget(wrap(LibraryScreen(sets: sets, onCreateSet: () {})));
      expect(find.text('No flashcard sets yet. Create one!'), findsNothing);
    });

    testWidgets('shows create FAB', (tester) async {
      await tester.pumpWidget(wrap(LibraryScreen(sets: const [], onCreateSet: () {})));
      expect(find.byType(FloatingActionButton), findsOneWidget);
    });
  });
}
