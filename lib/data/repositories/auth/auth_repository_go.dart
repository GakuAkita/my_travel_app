import 'package:http/http.dart' as http;
import 'package:my_travel_app/data/repositories/auth/auth_repository.dart';

import '../../model/app_user/app_user.dart';

class AuthRepositoryGo implements AuthRepository {
  final http.Client _client;
  AuthRepositoryGo({required http.Client client}) : _client = client;

  @override
  // TODO: implement authStateChanges
  Stream<AppUser?> get authStateChanges => throw UnimplementedError();

  @override
  Future<void> signOut() {
    throw UnimplementedError();
  }
}
