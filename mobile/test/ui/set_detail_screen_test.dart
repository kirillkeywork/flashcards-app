import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:flashcards_app/ui/set_detail/set_detail_screen.dart';

void main() {
  Widget wrap(Widget child) => MaterialApp(home: child);

  testWidgets('deleting a Set requires confirmation before it takes effect (AC-15)', (tester) async {
    var deleteCalled = false;
    await tester.pumpWidget(wrap(SetDetailScreen(
      setName: 'My Set',
      cards: const [],
      onDelete: () async {
        deleteCalled = true;
      },
    )));

    // Trigger delete — a confirmation dialog must appear and nothing is deleted yet.
    await tester.tap(find.byKey(const Key('delete_set_button')));
    await tester.pumpAndSettle();
    expect(find.byKey(const Key('confirm_delete_dialog')), findsOneWidget);
    expect(deleteCalled, isFalse);

    // Cancelling the confirmation must NOT delete.
    await tester.tap(find.byKey(const Key('cancel_delete_button')));
    await tester.pumpAndSettle();
    expect(deleteCalled, isFalse);

    // Trigger again and confirm — only now does the deletion take effect.
    await tester.tap(find.byKey(const Key('delete_set_button')));
    await tester.pumpAndSettle();
    await tester.tap(find.byKey(const Key('confirm_delete_button')));
    await tester.pumpAndSettle();
    expect(deleteCalled, isTrue);
  });

  testWidgets('no delete action is shown when onDelete is not provided', (tester) async {
    await tester.pumpWidget(wrap(const SetDetailScreen(setName: 'X', cards: [])));
    expect(find.byKey(const Key('delete_set_button')), findsNothing);
  });
}
