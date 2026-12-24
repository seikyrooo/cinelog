import 'package:flutter/material.dart';
import '../models/media_item.dart';
import '../services/api_service.dart';
import '../theme/app_theme.dart';

class NotificationsScreen extends StatefulWidget {
  const NotificationsScreen({super.key});

  @override
  State<NotificationsScreen> createState() => _NotificationsScreenState();
}

class _NotificationsScreenState extends State<NotificationsScreen> {
  List<AppNotification>? _items;
  bool _failed = false;

  @override
  void initState() {
    super.initState();
    _load();
  }

  Future<void> _load() async {
    final items = await ApiService.fetchNotifications();
    if (!mounted) return;
    setState(() {
      _failed = items == null;
      _items = items ?? _items;
    });
  }

  Future<void> _markAllRead() async {
    if (await ApiService.markAllNotificationsRead()) await _load();
  }

  static String _ago(DateTime? t) {
    if (t == null) return '';
    final d = DateTime.now().difference(t.toLocal());
    if (d.inMinutes < 1) return 'just now';
    if (d.inHours < 1) return '${d.inMinutes} min ago';
    if (d.inDays < 1) return '${d.inHours} h ago';
    if (d.inDays < 30) return '${d.inDays} d ago';
    return '${t.day}/${t.month}/${t.year}';
  }

  static IconData _icon(String type) {
    switch (type) {
      case 'like':
        return Icons.favorite_rounded;
      case 'comment':
        return Icons.chat_bubble_rounded;
      case 'follow':
        return Icons.person_add_alt_1_rounded;
      default:
        return Icons.notifications_rounded;
    }
  }

  @override
  Widget build(BuildContext context) {
    final items = _items;
    final hasUnread = items?.any((n) => !n.isRead) ?? false;

    return Scaffold(
      appBar: AppBar(
        title: const Text('Notifications'),
        actions: [
          if (hasUnread)
            TextButton(onPressed: _markAllRead, child: const Text('Mark all read')),
        ],
      ),
      body: items == null
          ? Center(
              child: _failed
                  ? Column(
                      mainAxisSize: MainAxisSize.min,
                      children: [
                        const Text('Could not load notifications.', style: TextStyle(color: AppColors.textSecondary)),
                        TextButton(onPressed: _load, child: const Text('Try again')),
                      ],
                    )
                  : const CircularProgressIndicator(),
            )
          : RefreshIndicator(
              onRefresh: _load,
              child: items.isEmpty
                  ? ListView(
                      children: const [
                        SizedBox(height: 120),
                        Center(
                          child: Text(
                            'Likes, comments and new followers show up here.',
                            style: TextStyle(color: AppColors.textSecondary, fontSize: 14),
                          ),
                        ),
                      ],
                    )
                  : ListView.separated(
                      itemCount: items.length,
                      separatorBuilder: (_, __) => const Divider(height: 1, color: AppColors.borderSubtle),
                      itemBuilder: (_, i) {
                        final n = items[i];
                        return ListTile(
                          contentPadding: const EdgeInsets.symmetric(horizontal: 20, vertical: 4),
                          leading: Icon(_icon(n.type), color: n.isRead ? AppColors.textMuted : AppColors.accent, size: 20),
                          title: Text(
                            n.message.isNotEmpty ? n.message : '@${n.actor?.username ?? ''}',
                            style: TextStyle(
                              fontSize: 14,
                              color: n.isRead ? AppColors.textSecondary : AppColors.textPrimary,
                              fontWeight: n.isRead ? FontWeight.w500 : FontWeight.w600,
                            ),
                          ),
                          subtitle: Text(_ago(n.createdAt), style: const TextStyle(color: AppColors.textMuted, fontSize: 12)),
                          trailing: n.isRead
                              ? null
                              : Container(
                                  width: 8,
                                  height: 8,
                                  decoration: const BoxDecoration(color: AppColors.accent, shape: BoxShape.circle),
                                ),
                        );
                      },
                    ),
            ),
    );
  }
}
