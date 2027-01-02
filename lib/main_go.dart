import 'package:flutter/cupertino.dart';
import 'package:flutter_dotenv/flutter_dotenv.dart';
import 'package:my_travel_app/config/dependencies_go.dart';
import 'package:my_travel_app/main.dart';
import 'package:provider/provider.dart';

void main() async {
  WidgetsFlutterBinding.ensureInitialized();

  try {
    await dotenv.load(fileName: "env");
  } catch (e) {

  }
  runApp(
    MultiProvider(
      providers: appProvidersGo(dotenv.get('API_BASE_URL')),
      child: const MyApp(),
    ),
  );
}
