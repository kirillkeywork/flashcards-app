import 'dart:io';
import 'package:flutter_test/flutter_test.dart';

/// AC-16: the study flow shows no advertising. The strongest regression guard is
/// build-time — no ad-network SDK may enter the dependency tree at all, so an ad
/// cannot be rendered anywhere, including the review session.
void main() {
  test('no advertising SDK is present in the resolved dependency tree (AC-16)', () {
    final lock = File('pubspec.lock');
    expect(lock.existsSync(), isTrue,
        reason: 'pubspec.lock must exist to verify the dependency tree');
    final resolved = lock.readAsStringSync().toLowerCase();

    const adSdks = [
      'google_mobile_ads',
      'firebase_admob',
      'admob_flutter',
      'unity_ads',
      'applovin',
      'ironsource',
      'facebook_audience_network',
      'appodeal',
      'vungle',
      'chartboost',
    ];
    for (final sdk in adSdks) {
      expect(resolved.contains(sdk), isFalse,
          reason: 'ad SDK "$sdk" must not be in the build — AC-16 forbids ads in the study flow');
    }
  });
}
