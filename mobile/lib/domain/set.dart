import 'errors.dart';

class FlashcardSet {
  final String id;
  final String learnerId;
  final String name;
  final int version;
  final DateTime? deletedAt;
  final DateTime createdAt;
  final DateTime updatedAt;

  const FlashcardSet({
    required this.id,
    required this.learnerId,
    required this.name,
    required this.version,
    this.deletedAt,
    required this.createdAt,
    required this.updatedAt,
  });

  bool get isDeleted => deletedAt != null;

  static void validateName(String name) {
    if (name.trim().isEmpty) throw const SetNameBlankError();
  }
}
