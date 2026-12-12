import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';

import 'package:kinfleet_mobile/api.dart';
import 'package:kinfleet_mobile/main.dart';

void main() {
  testWidgets('shows Connected when the backend is healthy', (tester) async {
    await tester.pumpWidget(KinfleetApp(checkHealth: () async {}));
    expect(find.text('Checking backend…'), findsOneWidget);

    await tester.pumpAndSettle();

    expect(find.text('Kinfleet'), findsOneWidget);
    expect(find.text('Connected'), findsOneWidget);
  });

  testWidgets('shows the error when the backend is down', (tester) async {
    await tester.pumpWidget(
      KinfleetApp(
        checkHealth: () async => throw ApiException('Cannot reach backend'),
      ),
    );
    await tester.pumpAndSettle();

    expect(find.text('Cannot reach backend'), findsOneWidget);
    expect(find.text('Connected'), findsNothing);
  });

  testWidgets('refresh button checks again', (tester) async {
    var calls = 0;
    await tester.pumpWidget(
      KinfleetApp(
        checkHealth: () async {
          calls++;
          if (calls == 1) throw ApiException('Cannot reach backend');
        },
      ),
    );
    await tester.pumpAndSettle();
    expect(find.text('Cannot reach backend'), findsOneWidget);

    await tester.tap(find.byIcon(Icons.refresh));
    await tester.pumpAndSettle();

    expect(calls, 2);
    expect(find.text('Connected'), findsOneWidget);
  });
}
