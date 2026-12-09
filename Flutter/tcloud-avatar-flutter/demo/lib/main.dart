import 'package:flutter/material.dart';

import 'home_page.dart';

void main() {
  runApp(const AvatarDemoApp());
}

class AvatarDemoApp extends StatelessWidget {
  const AvatarDemoApp({super.key});

  @override
  Widget build(BuildContext context) {
    const Color seed = Color(0xFF534AB7);
    return MaterialApp(
      title: 'AI 数字人',
      debugShowCheckedModeBanner: false,
      theme: ThemeData(
        useMaterial3: true,
        colorSchemeSeed: seed,
        scaffoldBackgroundColor: const Color(0xFFF6F6FA),
        appBarTheme: const AppBarTheme(centerTitle: false),
        inputDecorationTheme: InputDecorationTheme(
          filled: true,
          fillColor: const Color(0xFFFAFAFD),
          isDense: true,
          contentPadding: const EdgeInsets.symmetric(horizontal: 12, vertical: 14),
          border: OutlineInputBorder(
            borderRadius: BorderRadius.circular(10),
            borderSide: const BorderSide(color: Color(0xFFE3E3EC)),
          ),
          enabledBorder: OutlineInputBorder(
            borderRadius: BorderRadius.circular(10),
            borderSide: const BorderSide(color: Color(0xFFE3E3EC)),
          ),
          focusedBorder: OutlineInputBorder(
            borderRadius: BorderRadius.circular(10),
            borderSide: const BorderSide(color: seed, width: 1.5),
          ),
          labelStyle: const TextStyle(fontSize: 13),
          helperStyle: const TextStyle(fontSize: 11, color: Color(0xFF8A8A9E)),
          helperMaxLines: 3,
        ),
      ),
      // 首页只收集参数；点「开始」后 push 到数字人页，返回即结束会话
      home: const HomePage(),
    );
  }
}
