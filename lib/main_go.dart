import 'package:flutter/cupertino.dart';
import 'package:my_travel_app/config/dependencies_go.dart';
import 'package:my_travel_app/main.dart';
import 'package:provider/provider.dart';

void main() {
  WidgetsFlutterBinding.ensureInitialized();
  runApp(MultiProvider(providers: appProvidersGo()), child: const MyApp());
}
