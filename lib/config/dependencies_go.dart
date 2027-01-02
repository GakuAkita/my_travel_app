import 'package:http/http.dart' as http;
import 'package:my_travel_app/data/repositories/auth/auth_repository_go.dart';
import 'package:provider/provider.dart';
import 'package:provider/single_child_widget.dart';

import '../data/repositories/auth/auth_repository.dart';
import '../data/services/api_client.dart';

List<SingleChildWidget> appProvidersGo(String baseUrl) {
  return [
    Provider<http.Client>(create: (_) => http.Client()),
    Provider<ApiClient>(
      create: (innerContext) =>
          ApiClient(client: innerContext.read(), baseUrl: baseUrl),
    ),
  ];
}

List<SingleChildWidget> _appRepositoriesGo(ApiClient apiClient) {
  return [
    Provider<AuthRepository>(
      create: (_) => AuthRepositoryGo(apiClient: apiClient),
    ),
    // Provider<UserSettingsRepository>(
    //   create: (_) => UserSettingsRepositoryFake(database: fake.database),
    //   lazy: false,
    // ),
  ];
}
