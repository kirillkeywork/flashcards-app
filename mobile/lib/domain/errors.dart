class SetNameBlankError implements Exception {
  const SetNameBlankError();
  @override
  String toString() => 'Set name must not be blank';
}

class AllSidesBlankError implements Exception {
  const AllSidesBlankError();
  @override
  String toString() => 'At least one side must have non-blank content';
}

/// Raised when a Guest attempts an account-only action (sync or share). AC-13:
/// the system explains an account is required and offers registration while
/// keeping the Guest's local data on the device untouched.
class AccountRequiredError implements Exception {
  const AccountRequiredError();
  @override
  String toString() => 'An account is required to sync or share';
}
