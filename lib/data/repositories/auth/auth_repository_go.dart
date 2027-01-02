import 'package:flutter_secure_storage/flutter_secure_storage.dart';
import 'package:my_travel_app/data/repositories/auth/auth_repository.dart';
import 'package:my_travel_app/data/services/api_client.dart';
import 'package:rxdart/rxdart.dart';
import 'package:universal_platform/universal_platform.dart';

import '../../model/app_user/app_user.dart';

class AuthRepositoryGo implements AuthRepository {
  final String _sessionKey = "sessionToken";

  final ApiClient _apiClient;
  final _storage = FlutterSecureStorage();

  final _authState = BehaviorSubject<AppUser?>();

  AuthRepositoryGo({required ApiClient apiClient}) : _apiClient = apiClient {}

  @override
  // TODO: implement authStateChanges
  Stream<AppUser?> get authStateChanges => _authState.stream;

  @override
  Future<void> signInWithEmail({
    required String email,
    required String password,
  }) async {
    Map<String, dynamic> postBody = {"email": email, "password": password};
    final ret = await _apiClient.postJson("/signin", null, postBody);
    final user = AppUser(
      uid: ret["user_id"],
      email: ret['email'],
      name: ret['name'],
    );
    final token = ret['token'];
    if (UniversalPlatform.isAndroid) {
      if (token == null || token == "") {
        throw Exception("Token was not issued. Coding error.");
      }
      await _storage.write(key: _sessionKey, value: token);
    } else if (UniversalPlatform.isWeb) {
      // Do nothing. Session is stored in Cookie.
    } else {
      throw Exception("Not supported.");
    }
    _apiClient.sessionToken = token;
    _authState.add(user);
  }

  @override
  Future<void> signUpWithEmail({
    required String email,
    required String password,
  }) async {
    Map<String, dynamic> posted = {"email": email, "password": password};
    final ret = await _apiClient.postJson("/signup", null, posted);
    // backend returns a user, but ignore here until signin.
    print("signed-in user=${ret['user_id']} email=${ret['email']}");
  }

  @override
  Future<void> sendResetPassword(String email) {
    // TODO: implement sendResetPassword
    throw UnimplementedError();
  }

  @override
  Future<void> signInWithGoogle() {
    // TODO: implement signInWithGoogle
    throw UnimplementedError();
  }

  @override
  Future<void> signOut() {
    // TODO: implement signOut
    throw UnimplementedError();
  }
}
