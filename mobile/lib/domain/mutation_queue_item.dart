enum MutationType {
  setCreate('set.create'),
  setUpdate('set.update'),
  setDelete('set.delete'),
  cardCreate('card.create'),
  cardUpdate('card.update'),
  cardDelete('card.delete'),
  reviewMarkCreate('review_mark.create');

  const MutationType(this.value);
  final String value;
}

class MutationQueueItem {
  final String id;
  final MutationType type;
  final Map<String, dynamic> payload;
  final DateTime occurredAt;

  const MutationQueueItem({
    required this.id,
    required this.type,
    required this.payload,
    required this.occurredAt,
  });

  Map<String, dynamic> toJson() => {
        'id': id,
        'type': type.value,
        'occurred_at': occurredAt.toIso8601String(),
        'payload': payload,
      };
}
