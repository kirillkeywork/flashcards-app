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
