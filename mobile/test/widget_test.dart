// Boot smoke test: the app must come up as the real Flashcards product (a guest
// Library), not the scaffolded counter demo, and a guest must be able to create
// and open a Set locally (AC-12 path) without an account.

import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';

import 'package:flashcards_app/main.dart';

void main() {
  testWidgets('app boots into the guest Library, not the counter demo', (tester) async {
    await tester.pumpWidget(const FlashcardsApp());
    await tester.pumpAndSettle();

    // The real product shell, not the Flutter counter scaffold.
    expect(find.text('My Flashcard Sets'), findsOneWidget);
    expect(find.textContaining('You have pushed the button'), findsNothing);
  });

  testWidgets('a guest can create and open a Set locally (AC-12)', (tester) async {
    await tester.pumpWidget(const FlashcardsApp());
    await tester.pumpAndSettle();

    // Create a Set via the FAB + name dialog.
    await tester.tap(find.byType(FloatingActionButton));
    await tester.pumpAndSettle();
    await tester.enterText(find.byKey(const Key('set_name_field')), 'Spanish');
    await tester.tap(find.byKey(const Key('create_set_confirm')));
    await tester.pumpAndSettle();

    // The new Set appears in the library and opens to its detail.
    expect(find.text('Spanish'), findsOneWidget);
    await tester.tap(find.text('Spanish'));
    await tester.pumpAndSettle();
    expect(find.text('Spanish'), findsWidgets); // app bar title on detail
  });
}
