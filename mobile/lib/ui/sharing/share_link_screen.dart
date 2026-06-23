import 'package:flutter/material.dart';
import 'package:flutter/services.dart';

class ShareLinkScreen extends StatefulWidget {
  final String setId;
  final Future<String?> Function(String setId) onCreateLink;

  const ShareLinkScreen({
    super.key,
    required this.setId,
    required this.onCreateLink,
  });

  @override
  State<ShareLinkScreen> createState() => _ShareLinkScreenState();
}

class _ShareLinkScreenState extends State<ShareLinkScreen> {
  String? _token;
  String? _error;
  bool _loading = false;

  Future<void> _create() async {
    setState(() { _error = null; _loading = true; });
    try {
      final token = await widget.onCreateLink(widget.setId);
      if (!mounted) return;
      if (token != null) {
        setState(() => _token = token);
      } else {
        setState(() => _error = 'Failed to create share link.');
      }
    } finally {
      if (mounted) setState(() => _loading = false);
    }
  }

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      appBar: AppBar(title: const Text('Share Set')),
      body: Padding(
        padding: const EdgeInsets.all(24),
        child: Column(
          mainAxisAlignment: MainAxisAlignment.center,
          children: [
            if (_token == null) ...[
              ElevatedButton(
                key: const Key('create_link_button'),
                onPressed: _loading ? null : _create,
                child: _loading
                    ? const CircularProgressIndicator()
                    : const Text('Generate Share Link'),
              ),
              if (_error != null)
                Padding(
                  padding: const EdgeInsets.only(top: 12),
                  child: Text(_error!, style: const TextStyle(color: Colors.red)),
                ),
            ] else ...[
              const Text('Share this token:'),
              const SizedBox(height: 8),
              SelectableText(
                _token!,
                style: const TextStyle(fontSize: 16, fontWeight: FontWeight.bold),
              ),
              const SizedBox(height: 16),
              ElevatedButton.icon(
                onPressed: () {
                  Clipboard.setData(ClipboardData(text: _token!));
                  ScaffoldMessenger.of(context).showSnackBar(
                    const SnackBar(content: Text('Copied to clipboard!')),
                  );
                },
                icon: const Icon(Icons.copy),
                label: const Text('Copy'),
              ),
            ],
          ],
        ),
      ),
    );
  }
}
