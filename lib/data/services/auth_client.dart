import 'package:http/http.dart' as http;

// Always attach session id.
class AuthClient extends http.BaseClient {
  final String sessionId;
  final http.Client _inner;

  AuthClient({required http.Client client, required this.sessionId})
    : _inner = client;

  @override
  Future<http.StreamedResponse> send(http.BaseRequest request) {
    request.headers["Authorization"] = "Bearer $sessionId";
    return _inner.send(request);
  }

  @override
  void close() {
    // TODO: implement close
    super.close();
  }
}
