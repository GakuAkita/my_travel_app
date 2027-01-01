import '../../model/app_user/app_user.dart';

abstract class AuthRepository {
  Stream<AppUser?> get authStateChanges;

  Future<void> signInWithEmail({required String email, required String password});

  Future<void> signUpWithEmail({required String email, required String password});

  Future<void> sendResetPassword(String email);

  Future<void> signInWithGoogle();

  Future<void> signOut();
}
