import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:mindwell_mobile/main.dart';

void main() {
  testWidgets('MindWellApp renders home shell and crisis button', (tester) async {
    await tester.pumpWidget(const ProviderScope(child: MindWellApp()));
    expect(find.text('MindWell Sri Lanka'), findsOneWidget);
    expect(find.text('Get help now'), findsOneWidget);
  });
}
