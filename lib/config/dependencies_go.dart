import 'package:my_travel_app/data/repositories/auth/auth_repository_go.dart';
import 'package:provider/provider.dart';
import 'package:provider/single_child_widget.dart';

import '../data/repositories/auth/auth_repository.dart';
import '../data/services/api_client.dart';

class HostInfo {
  final String host;
  final int port;
  HostInfo({required this.host, required this.port});
}

List<SingleChildWidget> appProvidersGo(HostInfo hostInfo) {
  return [];
}

List<SingleChildWidget> _appRepositoriesGo(ApiClient apiClient) {
  return [
    Provider<AuthRepository>(create: (_) => AuthRepositoryGo(apiClient: apiClient)),
    // Provider<UserSettingsRepository>(
    //   create: (_) => UserSettingsRepositoryFake(database: fake.database),
    //   lazy: false,
    // ),
  ];
}
