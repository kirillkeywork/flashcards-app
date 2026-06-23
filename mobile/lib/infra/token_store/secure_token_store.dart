import 'package:flutter_secure_storage/flutter_secure_storage.dart';

const _keyAccess = 'access_token';
const _keyRefresh = 'refresh_token';

class SecureTokenStore {
  final FlutterSecureStorage _storage;
  const SecureTokenStore(this._storage);

  Future<void> save({required String accessToken, required String refreshToken}) async {
    await _storage.write(key: _keyAccess, value: accessToken);
    await _storage.write(key: _keyRefresh, value: refreshToken);
  }

  Future<String?> loadAccessToken() => _storage.read(key: _keyAccess);
  Future<String?> loadRefreshToken() => _storage.read(key: _keyRefresh);

  Future<void> clear() async {
    await _storage.delete(key: _keyAccess);
    await _storage.delete(key: _keyRefresh);
  }
}
