import 'package:my_travel_app/data/repositories/auth/auth_repository.dart';
import 'package:my_travel_app/data/services/api_client.dart';

import '../../model/app_user/app_user.dart';

class AuthRepositoryGo implements AuthRepository {
  final ApiClient _apiClient;

  AuthRepositoryGo({required ApiClient apiClient}) : _apiClient = apiClient;

  @override
  // TODO: implement authStateChanges
  Stream<AppUser?> get authStateChanges => throw UnimplementedError();

  @override
  Future<void> signInWithEmail({required String email, required String password}) {
    Map<String,>
    // TODO: implement signInWithEmail
    throw UnimplementedError();
  }

  @override
  Future<void> signUpWithEmail({required String email, required String password}) {
    // TODO: implement signUpWithEmail
    throw UnimplementedError();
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
