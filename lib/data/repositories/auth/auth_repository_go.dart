import 'package:my_travel_app/data/repositories/auth/auth_repository.dart';

import '../../model/app_user/app_user.dart';

class AuthRepositoryGo implements AuthRepository {
  @override
  // TODO: implement authStateChanges
  Stream<AppUser?> get authStateChanges => throw UnimplementedError();

  @override
  Future<void> signOut() {
    throw UnimplementedError();
  }
}
