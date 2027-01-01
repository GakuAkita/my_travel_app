import 'package:http/http.dart' as http;

class ApiClient {
  ApiClient({required http.Client client, required String baseUrl})
    : _client = client,
      _baseUrl = baseUrl;

  final http.Client _client;
  final String _baseUrl;

  Future<void> get(String url) async {
    await _client.get("localhost:", 19080, _baseUrl + url);
  }
}
