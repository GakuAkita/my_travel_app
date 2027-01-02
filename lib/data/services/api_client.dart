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

  bool _isHttpSuccess(int statusCode) => statusCode >= 200 && statusCode < 300;

  String _getErrorMessage(http.Response res) {
    try {
      return jsonDecode(res.body)['message'] as String;
    } catch (_) {
      throw Exception("Request failed (${res.statusCode})");
    }
  }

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
    if (_isHttpSuccess(res.statusCode)) {
      return _decode(res.body);
    } else {
      throw ApiException(
        statusCode: res.statusCode,
        message: _getErrorMessage(res),
      );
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

    if (_isHttpSuccess(res.statusCode)) {
      return _decode(res.body);
    } else {
      throw ApiException(
        statusCode: res.statusCode,
        message: _getErrorMessage(res),
      );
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
    if (_isHttpSuccess(res.statusCode)) {
      return _decode(res.body);
    } else {
      throw ApiException(
        statusCode: res.statusCode,
        message: _getErrorMessage(res),
      );
    }
  }
}
