import 'package:flutter_test/flutter_test.dart';
import 'package:flashcards_app/domain/side.dart';
import 'package:flashcards_app/domain/errors.dart';

void main() {
  group('Side.validateSides', () {
    test('throws AllSidesBlankError when all sides are blank', () {
      final sides = [
        Side(id: 's1', cardId: 'c1', position: 1, content: ''),
        Side(id: 's2', cardId: 'c1', position: 2, content: '   '),
      ];
      expect(
        () => Side.validateSides(sides),
        throwsA(isA<AllSidesBlankError>()),
      );
    });

    test('accepts a single-sided card with non-blank content', () {
      final sides = [
        Side(id: 's1', cardId: 'c1', position: 1, content: 'front'),
      ];
      expect(() => Side.validateSides(sides), returnsNormally);
    });

    test('accepts double-sided card where only one side is non-blank', () {
      final sides = [
        Side(id: 's1', cardId: 'c1', position: 1, content: ''),
        Side(id: 's2', cardId: 'c1', position: 2, content: 'back'),
      ];
      expect(() => Side.validateSides(sides), returnsNormally);
    });
  });
}
