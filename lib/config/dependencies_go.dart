import 'package:provider/provider.dart';
import 'package:provider/single_child_widget.dart';

import '../data/repositories/auth/auth_repository.dart';
import '../data/repositories/auth/auth_repository_fake.dart';

List<SingleChildWidget> appProvidersGo() {

}

List<SingleChildWidget> _appRepositoriesGo(){
  return [
    Provider<AuthRepository>(create: (_) => ),
    Provider<EmailAuthRepository>(
      create: (_) => EmailAuthRepositoryFake(auth: fake.auth, database: fake.database),
    ),
    // Provider<GoogleAuthRepository>(
    //   create: (_) => GoogleAuthRepositoryFake(auth: fake.auth, database: fake.database),
    // ),
    // Provider<UserSettingsRepository>(
    //   create: (_) => UserSettingsRepositoryFake(database: fake.database),
    //   lazy: false,
    // ),
  ];
}
