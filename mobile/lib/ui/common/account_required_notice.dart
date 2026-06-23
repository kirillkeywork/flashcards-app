import 'package:flutter/material.dart';

/// Shown when a Guest attempts an account-only action (sync or share). AC-13:
/// explain that an account is required and offer registration; the Guest's
/// local Cards stay on the device until they register.
class AccountRequiredNotice extends StatelessWidget {
  final VoidCallback onRegister;

  const AccountRequiredNotice({super.key, required this.onRegister});

  @override
  Widget build(BuildContext context) {
    return Column(
      mainAxisSize: MainAxisSize.min,
      children: [
        const Text(
          'An account is required to sync or share your Sets. '
          'Your Cards stay on this device until you register.',
          textAlign: TextAlign.center,
        ),
        const SizedBox(height: 12),
        ElevatedButton(
          key: const Key('register_cta'),
          onPressed: onRegister,
          child: const Text('Register'),
        ),
      ],
    );
  }
}
