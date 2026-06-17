import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:flashcards_app/ui/review/review_session_screen.dart';
import 'package:flashcards_app/app/review_session_use_case.dart';
import 'package:flashcards_app/domain/card.dart';
import 'package:flashcards_app/domain/side.dart';

void main() {
  final now = DateTime.utc(2026, 6, 15);

  FlashCard makeCard(String id) => FlashCard(
    id: id, setId: 'set-1', learnerId: 'l-1',
    position: 1, version: 1, createdAt: now, updatedAt: now,
  );

  Side makeSide(String cardId, int pos, String content) =>
      Side(id: '$cardId-s$pos', cardId: cardId, position: pos, content: content);

  Widget wrap(Widget child) => MaterialApp(home: child);

  testWidgets('shows front side content initially', (tester) async {
    final card = makeCard('c1');
    final sides = [makeSide('c1', 1, 'Front'), makeSide('c1', 2, 'Back')];
    final session = ReviewSession(
      cards: [card],
      sidesByCard: {'c1': sides},
    );
    await tester.pumpWidget(wrap(ReviewSessionScreen(
      session: session,
      onMark: (_, __) async {},
    )));
    expect(find.text('Front'), findsOneWidget);
  });

  testWidgets('shows flip button for two-sided card', (tester) async {
    final card = makeCard('c1');
    final sides = [makeSide('c1', 1, 'Front'), makeSide('c1', 2, 'Back')];
    final session = ReviewSession(
      cards: [card],
      sidesByCard: {'c1': sides},
    );
    await tester.pumpWidget(wrap(ReviewSessionScreen(
      session: session,
      onMark: (_, __) async {},
    )));
    expect(find.byKey(const Key('flip_button')), findsOneWidget);
  });

  testWidgets('does NOT show flip button for single-sided card (DoD)', (tester) async {
    final card = makeCard('c2');
    final sides = [makeSide('c2', 1, 'Only front')];
    final session = ReviewSession(
      cards: [card],
      sidesByCard: {'c2': sides},
    );
    await tester.pumpWidget(wrap(ReviewSessionScreen(
      session: session,
      onMark: (_, __) async {},
    )));
    expect(find.byKey(const Key('flip_button')), findsNothing);
  });

  testWidgets('empty Set shows a no-Cards message and an add-Cards offer (AC-06)', (tester) async {
    final session = ReviewSession(cards: const [], sidesByCard: const {});
    var addPressed = false;
    await tester.pumpWidget(wrap(ReviewSessionScreen(
      session: session,
      onMark: (_, __) async {},
      onAddCards: () => addPressed = true,
    )));
    // Not the generic end-of-session message — a distinct empty-Set guidance.
    expect(find.text('Session complete!'), findsNothing);
    expect(find.textContaining('no Cards yet'), findsOneWidget);
    final addButton = find.byKey(const Key('add_cards_button'));
    expect(addButton, findsOneWidget);
    await tester.tap(addButton);
    expect(addPressed, isTrue);
  });

  testWidgets('flipping reveals the back Side and marking fires onMark (AC-05)', (tester) async {
    final card = makeCard('c1');
    final sides = [makeSide('c1', 1, 'Front'), makeSide('c1', 2, 'Back')];
    final session = ReviewSession(cards: [card], sidesByCard: {'c1': sides});
    String? markedCard;
    bool? markedKnown;
    await tester.pumpWidget(wrap(ReviewSessionScreen(
      session: session,
      onMark: (id, known) async {
        markedCard = id;
        markedKnown = known;
      },
    )));

    // Front shown, back hidden until the flip.
    expect(find.text('Front'), findsOneWidget);
    expect(find.text('Back'), findsNothing);

    await tester.tap(find.byKey(const Key('flip_button')));
    await tester.pumpAndSettle();
    expect(find.text('Back'), findsOneWidget);

    await tester.tap(find.text('Knew it'));
    await tester.pumpAndSettle();
    expect(markedCard, 'c1');
    expect(markedKnown, isTrue);
  });
}
