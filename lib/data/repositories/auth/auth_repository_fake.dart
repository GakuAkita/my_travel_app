import 'package:my_travel_app/core/exceptions/app_exception.dart';
import 'package:my_travel_app/data/repositories/auth/auth_repository.dart';
import 'package:my_travel_app/data/services/fake/fake_auth.dart';
import 'package:my_travel_app/data/services/fake/fake_cloud_functions.dart';
import 'package:my_travel_app/data/services/fake/fake_database.dart';

import '../../../ui/start/reset_pass/auth_error_codes.dart';
import '../../model/app_user/app_user.dart';

class AuthRepositoryFake implements AuthRepository {
  static const googleEmail = "google-user@example.com";

  final FakeAuth _auth;
  final FakeDatabase _database;

  AuthRepositoryFake({required FakeAuth auth, required FakeDatabase database})
    : _auth = auth,
      _database = database;

  @override
  Stream<AppUser?> get authStateChanges => _auth.authStateChanges;

  @override
  Future<void> signInWithEmail({required String email, required String password}) async {
    _auth.signInWithEmail(email, password);
  }

  @override
  Future<void> signUpWithEmail({required String email, required String password}) async {
    /* 本物と同じく、作成したらそのままサインインした状態になる */
    final account = _auth.createAccount(email: email, password: password);
    FakeCloudFunctions.onUserCreate(_database, account.uid, account.email);
    _auth.signIn(account);
  }

  @override
  Future<void> sendResetPassword(String email) async {
    if (_auth.findAccount(email) == null) {
      throw AppException("指定されたメールアドレスのユーザーが存在しません", code: AuthErrorCodes.userNotFound);
    }
    print("[Fake] Password reset mail was sent to $email");
  }

  /// Googleのアカウント選択はせず、固定のGoogleユーザーでサインインする
  @override
  Future<void> signInWithGoogle() async {
    var account = _auth.findAccount(googleEmail);
    if (account == null) {
      account = _auth.createAccount(email: googleEmail, password: "");
      FakeCloudFunctions.onUserCreate(_database, account.uid, account.email);
    }
    _auth.signIn(account);
  }

  @override
  Future<void> signOut() async => _auth.signOut();
}
