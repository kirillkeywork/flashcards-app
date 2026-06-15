import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:flashcards_app/ui/conflicts/conflict_notification_screen.dart';

Widget wrap(Widget w) => MaterialApp(home: w);

void main() {
  group('ConflictNotificationScreen', () {
    testWidgets('shows conflict info and restore button', (tester) async {
      await tester.pumpWidget(wrap(ConflictNotificationScreen(
        conflictId: 'cc-1',
        cardId: 'card-1',
        onRestore: (conflictId) async {},
        onDismiss: () {},
      )));
      expect(find.byKey(const Key('restore_button')), findsOneWidget);
      expect(find.byKey(const Key('dismiss_button')), findsOneWidget);
    });

    testWidgets('calls onRestore with conflictId when restore tapped', (tester) async {
      String? restoredId;
      await tester.pumpWidget(wrap(ConflictNotificationScreen(
        conflictId: 'cc-2',
        cardId: 'card-2',
        onRestore: (id) async { restoredId = id; },
        onDismiss: () {},
      )));
      await tester.tap(find.byKey(const Key('restore_button')));
      await tester.pump();
      expect(restoredId, 'cc-2');
    });
  });
}
