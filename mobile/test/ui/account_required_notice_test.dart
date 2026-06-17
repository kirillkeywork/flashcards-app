import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:flashcards_app/ui/common/account_required_notice.dart';

void main() {
  Widget wrap(Widget child) => MaterialApp(home: Scaffold(body: child));

  testWidgets('explains an account is required and offers registration (AC-13)', (tester) async {
    var registered = false;
    await tester.pumpWidget(wrap(AccountRequiredNotice(
      onRegister: () => registered = true,
    )));

    expect(find.textContaining('account is required'), findsOneWidget);
    final cta = find.byKey(const Key('register_cta'));
    expect(cta, findsOneWidget);

    await tester.tap(cta);
    expect(registered, isTrue);
  });
}
