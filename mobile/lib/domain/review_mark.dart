class ReviewMark {
  final String id;
  final String learnerId;
  final String cardId;
  final bool known;
  final DateTime createdAt;

  const ReviewMark({
    required this.id,
    required this.learnerId,
    required this.cardId,
    required this.known,
    required this.createdAt,
  });
}
