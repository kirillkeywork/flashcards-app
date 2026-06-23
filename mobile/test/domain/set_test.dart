import 'package:flutter_test/flutter_test.dart';
import 'package:flashcards_app/domain/set.dart';
import 'package:flashcards_app/domain/errors.dart';

void main() {
  group('FlashcardSet', () {
    test('validateName throws SetNameBlankError for blank name', () {
      expect(() => FlashcardSet.validateName(''), throwsA(isA<SetNameBlankError>()));
    });

    test('validateName throws SetNameBlankError for whitespace-only name', () {
      expect(() => FlashcardSet.validateName('   '), throwsA(isA<SetNameBlankError>()));
    });

    test('validateName accepts a non-blank name', () {
      expect(() => FlashcardSet.validateName('Spanish Vocab'), returnsNormally);
    });
  });
}
