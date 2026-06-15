import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:flashcards_app/ui/auth/login_screen.dart';
import 'package:flashcards_app/ui/auth/register_screen.dart';

Widget wrap(Widget w) => MaterialApp(home: w);

void main() {
  group('LoginScreen', () {
    testWidgets('shows email and password fields', (tester) async {
      await tester.pumpWidget(wrap(LoginScreen(
        onLogin: (_, __) async => 'access',
        onNavigateToRegister: () {},
      )));
      expect(find.byKey(const Key('email_field')), findsOneWidget);
      expect(find.byKey(const Key('password_field')), findsOneWidget);
      expect(find.byKey(const Key('login_button')), findsOneWidget);
    });

    testWidgets('shows error when login returns null', (tester) async {
      await tester.pumpWidget(wrap(LoginScreen(
        onLogin: (_, __) async => null,
        onNavigateToRegister: () {},
      )));
      await tester.enterText(find.byKey(const Key('email_field')), 'a@b.com');
      await tester.enterText(find.byKey(const Key('password_field')), 'wrong');
      await tester.tap(find.byKey(const Key('login_button')));
      await tester.pump();
      expect(find.text('Invalid email or password.'), findsOneWidget);
    });
  });

  group('RegisterScreen', () {
    testWidgets('shows email and password fields', (tester) async {
      await tester.pumpWidget(wrap(RegisterScreen(
        onRegister: (_, __) async => 'access',
        onNavigateToLogin: () {},
      )));
      expect(find.byKey(const Key('email_field')), findsOneWidget);
      expect(find.byKey(const Key('password_field')), findsOneWidget);
      expect(find.byKey(const Key('register_button')), findsOneWidget);
    });
  });
}
