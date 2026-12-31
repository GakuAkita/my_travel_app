import 'package:my_travel_app/data/repositories/auth/auth_repository_go.dart';
import 'package:my_travel_app/data/repositories/email_auth/email_auth_repository_go.dart';
import 'package:my_travel_app/data/repositories/google_auth/google_auth_repository_go.dart';
import 'package:provider/provider.dart';
import 'package:provider/single_child_widget.dart';

import '../data/repositories/auth/auth_repository.dart';
import '../data/repositories/email_auth/email_auth_repository.dart';
import '../data/repositories/google_auth/google_auth_repository.dart';

List<SingleChildWidget> appProvidersGo() {
  return [];
}

List<SingleChildWidget> _appRepositoriesGo() {
  return [
    Provider<AuthRepository>(create: (_) => AuthRepositoryGo()),
    Provider<EmailAuthRepository>(create: (_) => EmailAuthRepositoryGo()),
    Provider<GoogleAuthRepository>(create: (_) => GoogleAuthRepositoryGo()),
    // Provider<UserSettingsRepository>(
    //   create: (_) => UserSettingsRepositoryFake(database: fake.database),
    //   lazy: false,
    // ),
  ];
}
