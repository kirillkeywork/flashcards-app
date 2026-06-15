import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:flashcards_app/ui/sharing/share_link_screen.dart';
import 'package:flashcards_app/ui/sharing/accept_share_screen.dart';

Widget wrap(Widget w) => MaterialApp(home: w);

void main() {
  group('ShareLinkScreen', () {
    testWidgets('shows share token when created successfully', (tester) async {
      await tester.pumpWidget(wrap(ShareLinkScreen(
        setId: 'set-1',
        onCreateLink: (setId) async => 'TOKEN_ABC',
      )));
      await tester.tap(find.byKey(const Key('create_link_button')));
      await tester.pump();
      expect(find.textContaining('TOKEN_ABC'), findsOneWidget);
    });
  });

  group('AcceptShareScreen', () {
    testWidgets('shows preview info and accept button', (tester) async {
      await tester.pumpWidget(wrap(AcceptShareScreen(
        token: 'tok123',
        onPreview: (_) async => {'set_name': 'Go Basics', 'card_count': 5},
        onAccept: (_, __) async => true,
      )));
      await tester.pump();
      expect(find.text('Go Basics'), findsOneWidget);
      expect(find.byKey(const Key('accept_button')), findsOneWidget);
    });

    testWidgets('shows error when preview fails (AC-11b: no existence signal)', (tester) async {
      await tester.pumpWidget(wrap(AcceptShareScreen(
        token: 'bad-token',
        onPreview: (_) async => null,
        onAccept: (_, __) async => false,
      )));
      await tester.pump();
      // Both revoked and invalid tokens return the same error (AC-11b)
      expect(find.text('This share link is not available.'), findsOneWidget);
    });
  });
}
