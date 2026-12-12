import 'package:flutter/material.dart';

import 'api.dart';

void main() {
  runApp(const KinfleetApp());
}

class KinfleetApp extends StatelessWidget {
  const KinfleetApp({super.key, this.checkHealth = fetchHealth});

  /// Injectable so tests don't need a real backend.
  final HealthCheck checkHealth;

  @override
  Widget build(BuildContext context) {
    return MaterialApp(
      title: 'Kinfleet',
      debugShowCheckedModeBanner: false,
      theme: ThemeData(
        // Resolves to SF Pro Display on iOS/macOS; falls back to the platform
        // default (Roboto) elsewhere. SF Pro can't be bundled on other platforms.
        fontFamily: 'CupertinoSystemDisplay',
        colorScheme: ColorScheme.fromSeed(seedColor: Colors.indigo),
      ),
      home: HomePage(checkHealth: checkHealth),
    );
  }
}

class HomePage extends StatefulWidget {
  const HomePage({super.key, required this.checkHealth});

  final HealthCheck checkHealth;

  @override
  State<HomePage> createState() => _HomePageState();
}

enum _Status { checking, connected, failed }

class _HomePageState extends State<HomePage> {
  _Status _status = _Status.checking;
  String _detail = 'Checking backend…';

  @override
  void initState() {
    super.initState();
    _check();
  }

  Future<void> _check() async {
    setState(() {
      _status = _Status.checking;
      _detail = 'Checking backend…';
    });
    try {
      await widget.checkHealth();
      if (!mounted) return;
      setState(() {
        _status = _Status.connected;
        _detail = 'Connected';
      });
    } on ApiException catch (e) {
      if (!mounted) return;
      setState(() {
        _status = _Status.failed;
        _detail = e.message;
      });
    }
  }

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);
    final color = switch (_status) {
      _Status.checking => Colors.grey,
      _Status.connected => Colors.green,
      _Status.failed => Colors.red,
    };

    return Scaffold(
      body: SafeArea(
        child: Padding(
          padding: const EdgeInsets.all(24),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            mainAxisAlignment: MainAxisAlignment.center,
            children: [
              Text(
                'Kinfleet',
                style: theme.textTheme.displaySmall?.copyWith(
                  fontWeight: FontWeight.w600,
                ),
              ),
              const SizedBox(height: 8),
              Text(
                'Logistics and resource management, built on Odoo.',
                style: theme.textTheme.bodyLarge?.copyWith(
                  color: theme.colorScheme.onSurfaceVariant,
                ),
              ),
              const SizedBox(height: 32),
              Container(
                padding: const EdgeInsets.symmetric(
                  horizontal: 16,
                  vertical: 12,
                ),
                decoration: BoxDecoration(
                  border: Border.all(color: theme.colorScheme.outlineVariant),
                  borderRadius: BorderRadius.circular(12),
                ),
                child: Row(
                  children: [
                    Container(
                      key: const Key('status-dot'),
                      width: 10,
                      height: 10,
                      decoration: BoxDecoration(
                        color: color,
                        shape: BoxShape.circle,
                      ),
                    ),
                    const SizedBox(width: 12),
                    Expanded(
                      child: Column(
                        crossAxisAlignment: CrossAxisAlignment.start,
                        children: [
                          Text('Backend', style: theme.textTheme.titleSmall),
                          Text(
                            _detail,
                            style: theme.textTheme.bodySmall?.copyWith(
                              color: theme.colorScheme.onSurfaceVariant,
                            ),
                          ),
                        ],
                      ),
                    ),
                    IconButton(
                      tooltip: 'Check again',
                      onPressed: _status == _Status.checking ? null : _check,
                      icon: const Icon(Icons.refresh),
                    ),
                  ],
                ),
              ),
            ],
          ),
        ),
      ),
    );
  }
}
