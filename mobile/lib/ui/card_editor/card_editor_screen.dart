import 'package:flutter/material.dart';

class CardEditorScreen extends StatefulWidget {
  final String? initialFront;
  final String? initialBack;
  final Future<void> Function(String front, String back) onSave;

  const CardEditorScreen({
    super.key,
    this.initialFront,
    this.initialBack,
    required this.onSave,
  });

  @override
  State<CardEditorScreen> createState() => _CardEditorScreenState();
}

class _CardEditorScreenState extends State<CardEditorScreen> {
  late final TextEditingController _frontCtrl;
  late final TextEditingController _backCtrl;
  bool _saving = false;

  @override
  void initState() {
    super.initState();
    _frontCtrl = TextEditingController(text: widget.initialFront ?? '');
    _backCtrl = TextEditingController(text: widget.initialBack ?? '');
  }

  @override
  void dispose() {
    _frontCtrl.dispose();
    _backCtrl.dispose();
    super.dispose();
  }

  Future<void> _save() async {
    if (_frontCtrl.text.trim().isEmpty && _backCtrl.text.trim().isEmpty) {
      ScaffoldMessenger.of(context).showSnackBar(
        const SnackBar(content: Text('At least one side must have content.')),
      );
      return;
    }
    setState(() => _saving = true);
    try {
      await widget.onSave(_frontCtrl.text, _backCtrl.text);
      if (mounted) Navigator.of(context).pop();
    } finally {
      if (mounted) setState(() => _saving = false);
    }
  }

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      appBar: AppBar(
        title: const Text('Edit Card'),
        actions: [
          IconButton(
            key: const Key('save_button'),
            onPressed: _saving ? null : _save,
            icon: const Icon(Icons.save),
          ),
        ],
      ),
      body: Padding(
        padding: const EdgeInsets.all(16),
        child: Column(
          children: [
            TextField(
              key: const Key('front_field'),
              controller: _frontCtrl,
              decoration: const InputDecoration(labelText: 'Front'),
              maxLines: 4,
            ),
            const SizedBox(height: 16),
            TextField(
              key: const Key('back_field'),
              controller: _backCtrl,
              decoration: const InputDecoration(labelText: 'Back'),
              maxLines: 4,
            ),
          ],
        ),
      ),
    );
  }
}
