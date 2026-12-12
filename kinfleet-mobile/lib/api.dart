import 'dart:convert';
import 'dart:io';

/// Base URL of the Kinfleet backend. Override with
/// `--dart-define=API_URL=https://your-backend.onrender.com`.
///
/// The Android emulator reaches the host machine at 10.0.2.2, not localhost.
String get apiUrl {
  const fromEnv = String.fromEnvironment('API_URL');
  if (fromEnv.isNotEmpty) return fromEnv;
  return Platform.isAndroid ? 'http://10.0.2.2:8080' : 'http://localhost:8080';
}

class ApiException implements Exception {
  ApiException(this.message);
  final String message;

  @override
  String toString() => message;
}

/// Asks the backend whether it is up. Throws [ApiException] if it is not.
typedef HealthCheck = Future<void> Function();

Future<void> fetchHealth() async {
  final client = HttpClient()..connectionTimeout = const Duration(seconds: 5);
  try {
    final request = await client
        .getUrl(Uri.parse('$apiUrl/health'))
        .timeout(const Duration(seconds: 5));
    final response = await request.close().timeout(const Duration(seconds: 5));
    final body = await response.transform(utf8.decoder).join();
    if (response.statusCode != 200) {
      throw ApiException('Backend returned ${response.statusCode}');
    }
    final status = (jsonDecode(body) as Map<String, dynamic>)['status'];
    if (status != 'ok') {
      throw ApiException('Unexpected status: $status');
    }
  } on ApiException {
    rethrow;
  } catch (_) {
    throw ApiException('Cannot reach backend at $apiUrl');
  } finally {
    client.close(force: true);
  }
}
