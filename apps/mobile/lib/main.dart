import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

void main() {
  runApp(const ProviderScope(child: MindWellApp()));
}

class MindWellApp extends StatelessWidget {
  const MindWellApp({super.key});

  @override
  Widget build(BuildContext context) {
    return MaterialApp(
      title: 'MindWell Sri Lanka',
      theme: ThemeData(
        colorScheme: ColorScheme.fromSeed(seedColor: const Color(0xFF1D5B54)),
        scaffoldBackgroundColor: const Color(0xFFFAF8F5),
        useMaterial3: true,
      ),
      home: const ClientHomeShell(),
    );
  }
}

class ClientHomeShell extends StatefulWidget {
  const ClientHomeShell({super.key});

  @override
  State<ClientHomeShell> createState() => _ClientHomeShellState();
}

class _ClientHomeShellState extends State<ClientHomeShell> {
  int _index = 0;

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      appBar: AppBar(
        title: const Text('MindWell Sri Lanka'),
        actions: [
          TextButton(
            onPressed: () {
              showDialog<void>(
                context: context,
                builder: (ctx) => AlertDialog(
                  title: const Text('Immediate crisis support'),
                  content: const Text(
                    'MindWell is not an emergency service.\n'
                    '1333 — CCCline (24/7)\n'
                    '1926 — National Mental Health Helpline\n'
                    '1990 — Suwa Seriya Ambulance\n'
                    '119 — Emergency Police',
                  ),
                  actions: [
                    TextButton(
                      onPressed: () => Navigator.of(ctx).pop(),
                      child: const Text('Close'),
                    ),
                  ],
                ),
              );
            },
            child: const Text('Get help now'),
          ),
        ],
      ),
      body: IndexedStack(
        index: _index,
        children: const [
          Center(child: Text('24/7 Care Room')),
          Center(child: Text('Booked Sessions & LiveKit Calls')),
          Center(child: Text('Session Credits Wallet')),
        ],
      ),
      bottomNavigationBar: NavigationBar(
        selectedIndex: _index,
        onDestinationSelected: (i) => setState(() => _index = i),
        destinations: const [
          NavigationDestination(icon: Icon(Icons.chat_bubble_outline), label: 'Room'),
          NavigationDestination(icon: Icon(Icons.calendar_today_outlined), label: 'Sessions'),
          NavigationDestination(icon: Icon(Icons.account_balance_wallet_outlined), label: 'Wallet'),
        ],
      ),
    );
  }
}
