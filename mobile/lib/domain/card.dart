class FlashCard {
  final String id;
  final String setId;
  final String learnerId;
  final int position;
  final int version;
  final DateTime? deletedAt;
  final DateTime createdAt;
  final DateTime updatedAt;

  const FlashCard({
    required this.id,
    required this.setId,
    required this.learnerId,
    required this.position,
    required this.version,
    this.deletedAt,
    required this.createdAt,
    required this.updatedAt,
  });

  bool get isDeleted => deletedAt != null;
}
