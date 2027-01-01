import 'package:my_travel_app/data/repositories/email_auth/email_auth_repository.dart';
import 'package:my_travel_app/data/services/api_client.dart';

class EmailAuthRepositoryGo extends EmailAuthRepository {
  EmailAuthRepositoryGo({required apiClient}) : _apiClient = apiClient;
  final ApiClient _apiClient;

  @override
  Future<void> signUp({required String email, required String password}) {
    // TODO: implement signUp
    throw UnimplementedError();
  }

  @override
  Future<void> signIn({required String email, required String password}) {
    Map<String, String> req = {"email": email, "password": password};
    //final res = await _apiClient
  }

  @override
  Future<void> sendResetPassword(String email) {
    // TODO: implement sendResetPassword
    throw UnimplementedError();
  }
}
