import 'package:flutter_test/flutter_test.dart';
import 'package:tcloud_avatar_example/main.dart';

void main() {
  testWidgets('首页表单能渲染', (WidgetTester tester) async {
    await tester.pumpWidget(const AvatarDemoApp());
    await tester.pump();

    // 首页三段：凭证 / 人设与形象 / 语音
    expect(find.text('凭证'), findsOneWidget);
    expect(find.text('人设与形象'), findsOneWidget);
    expect(find.text('语音'), findsOneWidget);
    // 底部主按钮
    expect(find.text('开始数字人'), findsOneWidget);
  });
}
