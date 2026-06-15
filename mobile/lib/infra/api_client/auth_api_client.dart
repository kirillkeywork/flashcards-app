import 'dart:convert';
import 'package:http/http.dart' as http;

class AuthTokens {
  final String accessToken;
  final String refreshToken;
  const AuthTokens({required this.accessToken, required this.refreshToken});

  factory AuthTokens.fromJson(Map<String, dynamic> j) => AuthTokens(
        accessToken: j['access_token'] as String,
        refreshToken: j['refresh_token'] as String,
      );
}

class AuthAPIClient {
  final String baseUrl;
  final http.Client httpClient;
  const AuthAPIClient({required this.baseUrl, required this.httpClient});

  Future<AuthTokens> register(String email, String password) =>
      _post('/auth/register', {'email': email, 'password': password});

  Future<AuthTokens> login(String email, String password) =>
      _post('/auth/login', {'email': email, 'password': password});

  Future<AuthTokens> refreshToken(String refreshToken) =>
      _post('/auth/refresh', {'refresh_token': refreshToken});

  Future<void> logout(String accessToken) async {
    await httpClient.post(
      Uri.parse('$baseUrl/auth/logout'),
      headers: {'Authorization': 'Bearer $accessToken', 'Content-Type': 'application/json'},
    );
  }

  Future<AuthTokens> _post(String path, Map<String, dynamic> body) async {
    final resp = await httpClient.post(
      Uri.parse('$baseUrl$path'),
      headers: {'Content-Type': 'application/json'},
      body: jsonEncode(body),
    );
    return AuthTokens.fromJson(jsonDecode(resp.body) as Map<String, dynamic>);
  }
}
