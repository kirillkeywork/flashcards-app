import 'package:flutter/material.dart';
import 'package:uuid/uuid.dart';

import 'app/review_session_use_case.dart';
import 'domain/card.dart';
import 'domain/set.dart';
import 'domain/side.dart';
import 'ui/card_editor/card_editor_screen.dart';
import 'ui/common/account_required_notice.dart';
import 'ui/library/library_screen.dart';
import 'ui/review/review_session_screen.dart';
import 'ui/set_detail/set_detail_screen.dart';

void main() {
  runApp(const FlashcardsApp());
}

/// Root of the app. Boots into a Guest session (no account required) so a
/// learner can create and review Cards locally before registering (AC-12); the
/// Library offers an account-only path that surfaces the registration prompt
/// (AC-13). Account-backed sync wiring (token store + API client) layers on top
/// of this shell once the learner registers.
class FlashcardsApp extends StatelessWidget {
  const FlashcardsApp({super.key});

  @override
  Widget build(BuildContext context) {
    return MaterialApp(
      title: 'Flashcards',
      theme: ThemeData(colorScheme: ColorScheme.fromSeed(seedColor: Colors.indigo)),
      home: const GuestHome(),
    );
  }
}

/// In-memory guest session. Holds the learner's Sets/Cards/Sides on-device and
/// wires the navigation graph Library → SetDetail → CardEditor / Review.
class GuestHome extends StatefulWidget {
  const GuestHome({super.key});

  @override
  State<GuestHome> createState() => _GuestHomeState();
}

class _GuestHomeState extends State<GuestHome> {
  static const _guestLearnerId = 'guest';
  final _uuid = const Uuid();

  final List<FlashcardSet> _sets = [];
  final Map<String, List<FlashCard>> _cardsBySet = {};
  final Map<String, List<Side>> _sidesByCard = {};

  DateTime get _now => DateTime.now().toUtc();

  Future<void> _createSet() async {
    final name = await _promptSetName();
    if (name == null || name.trim().isEmpty) return;
    setState(() {
      _sets.add(FlashcardSet(
        id: _uuid.v4(),
        learnerId: _guestLearnerId,
        name: name.trim(),
        version: 1,
        createdAt: _now,
        updatedAt: _now,
      ));
    });
  }

  Future<String?> _promptSetName() {
    final ctrl = TextEditingController();
    return showDialog<String>(
      context: context,
      builder: (dialogContext) => AlertDialog(
        title: const Text('New Set'),
        content: TextField(
          key: const Key('set_name_field'),
          controller: ctrl,
          autofocus: true,
          decoration: const InputDecoration(labelText: 'Set name'),
        ),
        actions: [
          TextButton(
            onPressed: () => Navigator.of(dialogContext).pop(),
            child: const Text('Cancel'),
          ),
          TextButton(
            key: const Key('create_set_confirm'),
            onPressed: () => Navigator.of(dialogContext).pop(ctrl.text),
            child: const Text('Create'),
          ),
        ],
      ),
    );
  }

  void _openSet(FlashcardSet set) {
    Navigator.of(context).push(MaterialPageRoute(
      builder: (_) => _SetDetailRoute(
        set: set,
        cards: List.of(_cardsBySet[set.id] ?? const []),
        onAddCard: (front, back) => _addCard(set, front, back),
        buildReviewSession: () => ReviewSession(
          cards: List.of(_cardsBySet[set.id] ?? const []),
          sidesByCard: Map.of(_sidesByCard),
        ),
        onMark: (cardId, known) async {},
        onDelete: () async => _deleteSet(set),
      ),
    ));
  }

  Future<void> _addCard(FlashcardSet set, String front, String back) async {
    final cardId = _uuid.v4();
    final existing = _cardsBySet[set.id] ?? [];
    final card = FlashCard(
      id: cardId,
      setId: set.id,
      learnerId: _guestLearnerId,
      position: existing.length + 1,
      version: 1,
      createdAt: _now,
      updatedAt: _now,
    );
    final sides = <Side>[
      if (front.trim().isNotEmpty) Side(id: _uuid.v4(), cardId: cardId, position: 1, content: front),
      if (back.trim().isNotEmpty) Side(id: _uuid.v4(), cardId: cardId, position: 2, content: back),
    ];
    setState(() {
      _cardsBySet[set.id] = [...existing, card];
      _sidesByCard[cardId] = sides;
    });
  }

  void _deleteSet(FlashcardSet set) {
    setState(() => _sets.removeWhere((s) => s.id == set.id));
  }

  void _offerRegistration() {
    showModalBottomSheet<void>(
      context: context,
      builder: (sheetContext) => Padding(
        padding: const EdgeInsets.all(24),
        child: AccountRequiredNotice(
          onRegister: () => Navigator.of(sheetContext).pop(),
        ),
      ),
    );
  }

  @override
  Widget build(BuildContext context) {
    final activeSets = _sets.where((s) => !s.isDeleted).toList();
    return Scaffold(
      body: LibraryScreen(
        sets: activeSets,
        onCreateSet: _createSet,
        onTapSet: _openSet,
      ),
      // Guest account-only entry point: sync/share requires registration (AC-13).
      bottomNavigationBar: SafeArea(
        child: Padding(
          padding: const EdgeInsets.all(8),
          child: OutlinedButton.icon(
            key: const Key('register_entry'),
            onPressed: _offerRegistration,
            icon: const Icon(Icons.cloud_upload_outlined),
            label: const Text('Sync across devices (account required)'),
          ),
        ),
      ),
    );
  }
}

/// Set-detail route that owns its own list of cards so add/delete reflect
/// immediately, delegating persistence back to the guest session.
class _SetDetailRoute extends StatefulWidget {
  final FlashcardSet set;
  final List<FlashCard> cards;
  final Future<void> Function(String front, String back) onAddCard;
  final ReviewSession Function() buildReviewSession;
  final Future<void> Function(String cardId, bool known) onMark;
  final Future<void> Function() onDelete;

  const _SetDetailRoute({
    required this.set,
    required this.cards,
    required this.onAddCard,
    required this.buildReviewSession,
    required this.onMark,
    required this.onDelete,
  });

  @override
  State<_SetDetailRoute> createState() => _SetDetailRouteState();
}

class _SetDetailRouteState extends State<_SetDetailRoute> {
  late List<FlashCard> _cards = List.of(widget.cards);

  Future<void> _addCard() async {
    await Navigator.of(context).push(MaterialPageRoute(
      builder: (_) => CardEditorScreen(
        onSave: (front, back) async {
          await widget.onAddCard(front, back);
          setState(() => _cards = List.of(widget.buildReviewSession().cards));
        },
      ),
    ));
  }

  void _startReview() {
    Navigator.of(context).push(MaterialPageRoute(
      builder: (_) => ReviewSessionScreen(
        session: widget.buildReviewSession(),
        onMark: widget.onMark,
        onAddCards: () {
          Navigator.of(context).pop();
          _addCard();
        },
      ),
    ));
  }

  Future<void> _delete() async {
    await widget.onDelete();
    if (mounted) Navigator.of(context).pop();
  }

  @override
  Widget build(BuildContext context) {
    return SetDetailScreen(
      setName: widget.set.name,
      cards: _cards,
      onAddCard: _addCard,
      onStartReview: _startReview,
      onDelete: _delete,
    );
  }
}
