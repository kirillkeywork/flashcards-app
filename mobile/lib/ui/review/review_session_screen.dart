import 'package:flutter/material.dart';
import '../../app/review_session_use_case.dart';
import '../../domain/card.dart';

class ReviewSessionScreen extends StatefulWidget {
  final ReviewSession session;
  final Future<void> Function(String cardId, bool known) onMark;

  /// Invoked from the empty-Set state's "Add Cards" offer (AC-06). Optional so
  /// the component can be exercised in isolation.
  final VoidCallback? onAddCards;

  const ReviewSessionScreen({
    super.key,
    required this.session,
    required this.onMark,
    this.onAddCards,
  });

  @override
  State<ReviewSessionScreen> createState() => _ReviewSessionScreenState();
}

class _ReviewSessionScreenState extends State<ReviewSessionScreen>
    with SingleTickerProviderStateMixin {
  int _index = 0;
  bool _showingFront = true;
  late AnimationController _flipController;
  late Animation<double> _flipAnimation;

  @override
  void initState() {
    super.initState();
    // 60fps flip animation — 250ms with a simple curve is well within budget
    _flipController = AnimationController(
      vsync: this,
      duration: const Duration(milliseconds: 250),
    );
    _flipAnimation = Tween<double>(begin: 0, end: 1).animate(
      CurvedAnimation(parent: _flipController, curve: Curves.easeInOut),
    );
  }

  @override
  void dispose() {
    _flipController.dispose();
    super.dispose();
  }

  void _flip() {
    if (_showingFront) {
      _flipController.forward();
    } else {
      _flipController.reverse();
    }
    setState(() => _showingFront = !_showingFront);
  }

  Future<void> _mark(bool known) async {
    final card = widget.session.cards[_index];
    await widget.onMark(card.id, known);
    if (_index + 1 < widget.session.cards.length) {
      setState(() {
        _index++;
        _showingFront = true;
        _flipController.reset();
      });
    } else {
      setState(() {});
    }
  }

  @override
  Widget build(BuildContext context) {
    // AC-06: an empty Set in review mode must show distinct guidance and an
    // add-Cards offer — not an empty/broken screen and not the end-of-session
    // message (which only applies after reviewing at least one Card).
    if (widget.session.cards.isEmpty) {
      return Scaffold(
        appBar: AppBar(title: const Text('Review')),
        body: Center(
          child: Column(
            mainAxisAlignment: MainAxisAlignment.center,
            children: [
              const Text('This Set has no Cards yet'),
              const SizedBox(height: 16),
              if (widget.onAddCards != null)
                ElevatedButton(
                  key: const Key('add_cards_button'),
                  onPressed: widget.onAddCards,
                  child: const Text('Add Cards'),
                ),
            ],
          ),
        ),
      );
    }

    if (widget.session.isComplete) {
      return Scaffold(
        appBar: AppBar(title: const Text('Review')),
        body: const Center(child: Text('Session complete!')),
      );
    }

    final FlashCard card = widget.session.cards[_index];
    final sides = widget.session.sidesByCard[card.id] ?? [];
    final hasTwoSides = sides.length >= 2;
    final front = sides.isNotEmpty ? sides.first.content : '';
    final back = sides.length > 1 ? sides[1].content : '';
    final displayContent = _showingFront ? front : back;

    return Scaffold(
      appBar: AppBar(
        title: Text('Card ${_index + 1} / ${widget.session.cards.length}'),
      ),
      body: Column(
        mainAxisAlignment: MainAxisAlignment.center,
        children: [
          Expanded(
            child: Center(
              child: AnimatedBuilder(
                animation: _flipAnimation,
                builder: (context, child) {
                  // Simple perspective-based flip using Transform
                  final angle = _flipAnimation.value * 3.14159;
                  final transform = Matrix4.identity()
                    ..setEntry(3, 2, 0.001)
                    ..rotateY(angle);
                  return Transform(
                    transform: transform,
                    alignment: Alignment.center,
                    child: Card(
                      margin: const EdgeInsets.all(24),
                      elevation: 4,
                      child: Padding(
                        padding: const EdgeInsets.all(32),
                        child: Text(
                          displayContent,
                          style: Theme.of(context).textTheme.headlineMedium,
                          textAlign: TextAlign.center,
                        ),
                      ),
                    ),
                  );
                },
              ),
            ),
          ),
          if (hasTwoSides)
            Padding(
              padding: const EdgeInsets.symmetric(vertical: 8),
              child: ElevatedButton(
                key: const Key('flip_button'),
                onPressed: _flip,
                child: const Text('Flip'),
              ),
            ),
          Padding(
            padding: const EdgeInsets.all(16),
            child: Row(
              mainAxisAlignment: MainAxisAlignment.spaceEvenly,
              children: [
                ElevatedButton.icon(
                  onPressed: () => _mark(false),
                  icon: const Icon(Icons.close),
                  label: const Text('Didn\'t know'),
                  style: ElevatedButton.styleFrom(backgroundColor: Colors.red),
                ),
                ElevatedButton.icon(
                  onPressed: () => _mark(true),
                  icon: const Icon(Icons.check),
                  label: const Text('Knew it'),
                  style: ElevatedButton.styleFrom(backgroundColor: Colors.green),
                ),
              ],
            ),
          ),
        ],
      ),
    );
  }
}
