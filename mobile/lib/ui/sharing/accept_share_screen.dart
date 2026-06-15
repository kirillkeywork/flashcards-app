import 'package:flutter/material.dart';

class AcceptShareScreen extends StatefulWidget {
  final String token;
  /// Returns preview data map or null if link unavailable (revoked/invalid — no distinction, AC-11b).
  final Future<Map<String, dynamic>?> Function(String token) onPreview;
  final Future<bool> Function(String token, String recipientSetId) onAccept;

  const AcceptShareScreen({
    super.key,
    required this.token,
    required this.onPreview,
    required this.onAccept,
  });

  @override
  State<AcceptShareScreen> createState() => _AcceptShareScreenState();
}

class _AcceptShareScreenState extends State<AcceptShareScreen> {
  Map<String, dynamic>? _preview;
  bool _unavailable = false;
  bool _accepting = false;

  @override
  void initState() {
    super.initState();
    _loadPreview();
  }

  Future<void> _loadPreview() async {
    final data = await widget.onPreview(widget.token);
    if (!mounted) return;
    setState(() {
      _preview = data;
      _unavailable = data == null;
    });
  }

  Future<void> _accept() async {
    setState(() => _accepting = true);
    try {
      final ok = await widget.onAccept(widget.token, 'new-set-${DateTime.now().millisecondsSinceEpoch}');
      if (!mounted) return;
      if (ok) {
        ScaffoldMessenger.of(context).showSnackBar(
          const SnackBar(content: Text('Set added to your library!')),
        );
        Navigator.of(context).pop();
      }
    } finally {
      if (mounted) setState(() => _accepting = false);
    }
  }

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      appBar: AppBar(title: const Text('Accept Shared Set')),
      body: Padding(
        padding: const EdgeInsets.all(24),
        child: _unavailable
            ? const Center(child: Text('This share link is not available.'))
            : _preview == null
                ? const Center(child: CircularProgressIndicator())
                : Column(
                    mainAxisAlignment: MainAxisAlignment.center,
                    children: [
                      Text(
                        _preview!['set_name'] as String? ?? '',
                        style: Theme.of(context).textTheme.headlineSmall,
                      ),
                      const SizedBox(height: 8),
                      Text('${_preview!['card_count'] ?? 0} cards'),
                      const SizedBox(height: 24),
                      ElevatedButton(
                        key: const Key('accept_button'),
                        onPressed: _accepting ? null : _accept,
                        child: _accepting
                            ? const CircularProgressIndicator()
                            : const Text('Add to My Library'),
                      ),
                    ],
                  ),
      ),
    );
  }
}
