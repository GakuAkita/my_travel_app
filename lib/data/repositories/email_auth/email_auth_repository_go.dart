import 'package:my_travel_app/data/repositories/email_auth/email_auth_repository.dart';

class EmailAuthRepositoryGo extends EmailAuthRepository {
  @override
  Future<void> signUp({required String email, required String password}) {
    // TODO: implement signUp
    throw UnimplementedError();
  }

  @override
  Future<void> signIn({required String email, required String password}) {
    // TODO: implement signIn
    throw UnimplementedError();
  }

  @override
  Future<void> sendResetPassword(String email) {
    // TODO: implement sendResetPassword
    throw UnimplementedError();
  }
}
