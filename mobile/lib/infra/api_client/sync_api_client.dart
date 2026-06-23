import 'dart:convert';
import 'package:http/http.dart' as http;
import '../../domain/mutation_queue_item.dart';

class SyncAPIClient {
  final String baseUrl;
  final http.Client httpClient;
  final Future<String?> Function() getAccessToken;

  const SyncAPIClient({
    required this.baseUrl,
    required this.httpClient,
    required this.getAccessToken,
  });

  Future<Map<String, dynamic>> push(
      List<MutationQueueItem> mutations, List<String> acknowledgedConflictIds) async {
    final token = await getAccessToken();
    final body = jsonEncode({
      'mutations': mutations.map((m) => m.toJson()).toList(),
      'acknowledged_conflict_ids': acknowledgedConflictIds,
    });
    final resp = await httpClient.post(
      Uri.parse('$baseUrl/sync/push'),
      headers: {
        'Content-Type': 'application/json',
        if (token != null) 'Authorization': 'Bearer $token',
      },
      body: body,
    );
    return jsonDecode(resp.body) as Map<String, dynamic>;
  }

  Future<Map<String, dynamic>> pull({DateTime? since}) async {
    final token = await getAccessToken();
    final uri = Uri.parse('$baseUrl/sync/pull').replace(
      queryParameters: since != null ? {'since': since.toIso8601String()} : null,
    );
    final resp = await httpClient.get(uri, headers: {
      if (token != null) 'Authorization': 'Bearer $token',
    });
    return jsonDecode(resp.body) as Map<String, dynamic>;
  }
}
