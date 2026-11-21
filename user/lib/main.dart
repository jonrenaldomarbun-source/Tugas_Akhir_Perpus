import 'package:flutter/material.dart';
import 'theme/app_theme.dart';
import 'screens/home_screen.dart';

void main() {
  WidgetsFlutterBinding.ensureInitialized();
  runApp(const LionUserApp());
}

class LionUserApp extends StatelessWidget {
  const LionUserApp({super.key});

  @override
  Widget build(BuildContext context) {
    return MaterialApp(
      title: 'LION Perpustakaan BPK Lampung',
      debugShowCheckedModeBanner: false,
      theme: AppTheme.lightTheme,
      home: const HomeScreen(),
    );
  }
}
