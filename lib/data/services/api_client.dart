import 'dart:convert';

import 'package:http/http.dart' as http;
import 'package:my_travel_app/core/exceptions/api_exception.dart';
import 'package:universal_platform/universal_platform.dart';

class ApiClient {
  ApiClient({required http.Client client, required String baseUrl})
    : _client = client,
      _baseUrl = baseUrl;

  final http.Client _client;
  final String _baseUrl;

  Map<String, String> get headers => {
    'Content-Type': 'application/json',
    if (UniversalPlatform.isWeb) 'X-Client': 'web',
    if (sessionToken != null) 'Authorization': 'Bearer $sessionToken',
  };

  // This should be populated from outside
  String? sessionToken;

  Map<String, dynamic> _decode(String body) {
    if (body.isEmpty) {
      return {};
    }
    return jsonDecode(body);
  }

  Future<Map<String, dynamic>> get(
    String url,
    Map<String, String>? extraHeaders,
  ) async {
    final res = await _client.get(
      Uri.parse(_baseUrl + url),
      headers: extraHeaders == null ? headers : {...headers, ...extraHeaders},
    );
    if (res.statusCode >= 200 && res.statusCode > 300) {
      return _decode(res.body);
    } else {
      throw ApiException(statusCode: res.statusCode, message: res.body);
    }
  }

  Future<Map<String, dynamic>> postJson(
    String url,
    Map<String, String>? extraHeaders,
    Map<String, dynamic>? body,
  ) async {
    final res = await _client.post(
      Uri.parse(_baseUrl + url),
      headers: extraHeaders == null ? headers : {...headers, ...extraHeaders},
      body: body == null ? null : jsonEncode(body),
    );
    // Json should always be UTF-8, which is already the default.

    if (res.statusCode >= 200 && res.statusCode < 300) {
      return _decode(res.body);
    } else {
      throw ApiException(statusCode: res.statusCode, message: res.body);
    }
  }

  Future<Map<String, dynamic>> deleteJson(
    String url,
    Map<String, String>? extraHeaders,
    Map<String, dynamic>? body,
  ) async {
    final res = await _client.delete(
      Uri.parse(_baseUrl + url),
      headers: extraHeaders == null ? headers : {...headers, ...extraHeaders},
      body: body == null ? null : jsonEncode(body),
    );
    if (res.statusCode >= 200 && res.statusCode < 300) {
      return _decode(res.body);
    } else {
      throw ApiException(statusCode: res.statusCode, message: res.body);
    }
  }
}
