import 'errors.dart';

class Side {
  final String id;
  final String cardId;
  final int position; // 1 = front, 2 = back
  final String content;

  const Side({
    required this.id,
    required this.cardId,
    required this.position,
    required this.content,
  });

  static void validateSides(List<Side> sides) {
    for (final s in sides) {
      if (s.content.trim().isNotEmpty) return;
    }
    throw const AllSidesBlankError();
  }
}
