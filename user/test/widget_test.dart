import 'package:flutter_test/flutter_test.dart';
import 'package:user/main.dart';

void main() {
  testWidgets('LION App load test', (WidgetTester tester) async {
    await tester.pumpWidget(const LionUserApp());
    expect(find.text('BADAN PEMERIKSA KEUANGAN'), findsOneWidget);
  });
}
