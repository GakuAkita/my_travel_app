import 'package:http/http.dart' as http;
import 'package:universal_platform/universal_platform.dart';

class ApiClient {
  ApiClient({required http.Client client, required String baseUrl})
    : _client = client,
      _baseUrl = baseUrl;

  final http.Client _client;
  final String _baseUrl;

  Map<String, String> get headers {
    final Map<String,String> head = {};
    if(UniversalPlatform.isWeb){
      head['X-Client'] = 'web';
    }

    if(sessionToken != null){
      head["Authorization"] = "Bearer ${sessionToken}";
    }
    return head;
  }

  String? sessionToken;
  
  Future<void> post(String url, >){
    _client.post(Uri.parse(_baseUrl+url), )
  }
}
