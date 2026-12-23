import 'package:flutter/material.dart';
import 'package:intl/intl.dart';
import '../models/notification_model.dart';
import '../services/api_service.dart';
import '../theme/app_theme.dart';
import '../widgets/responsive_layout.dart';

class NotificationsScreen extends StatefulWidget {
  const NotificationsScreen({super.key});

  @override
  State<NotificationsScreen> createState() => _NotificationsScreenState();
}

class _NotificationsScreenState extends State<NotificationsScreen> {
  List<NotificationModel> _items = [];
  bool _isLoading = true;

  @override
  void initState() {
    super.initState();
    _loadNotifications();
  }

  Future<void> _loadNotifications() async {
    setState(() => _isLoading = true);
    final res = await ApiService.getNotifications();
    if (!mounted) return;
    setState(() {
      _items = (res['items'] as List<NotificationModel>?) ?? [];
      _isLoading = false;
    });
  }

  Future<void> _markAllRead() async {
    final ok = await ApiService.markAllNotificationsRead();
    if (!mounted) return;
    if (ok) {
      setState(() {
        _items = _items
            .map((e) => NotificationModel(
                  id: e.id,
                  userId: e.userId,
                  bookingId: e.bookingId,
                  reminderStage: e.reminderStage,
                  title: e.title,
                  message: e.message,
                  isRead: true,
                  readAt: DateTime.now(),
                  createdAt: e.createdAt,
                ))
            .toList();
      });
    }
  }

  Future<void> _openDetail(NotificationModel item) async {
    if (!item.isRead) {
      await ApiService.markNotificationRead(item.id);
      if (mounted) {
        setState(() {
          final idx = _items.indexWhere((e) => e.id == item.id);
          if (idx != -1) {
            _items[idx] = NotificationModel(
              id: item.id,
              userId: item.userId,
              bookingId: item.bookingId,
              reminderStage: item.reminderStage,
              title: item.title,
              message: item.message,
              isRead: true,
              readAt: DateTime.now(),
              createdAt: item.createdAt,
            );
          }
        });
      }
    }

    if (!mounted) return;
    final dateFmt = DateFormat('dd MMM yyyy, HH:mm');
    final style = _stageStyle(item.reminderStage);

    showModalBottomSheet(
      context: context,
      isScrollControlled: true,
      backgroundColor: Colors.transparent,
      builder: (ctx) => Container(
        padding: const EdgeInsets.fromLTRB(20, 14, 20, 24),
        decoration: const BoxDecoration(
          color: Colors.white,
          borderRadius: BorderRadius.vertical(top: Radius.circular(24)),
        ),
        child: SafeArea(
          top: false,
          child: Column(
            mainAxisSize: MainAxisSize.min,
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Center(
                child: Container(
                  width: 40,
                  height: 4,
                  decoration: BoxDecoration(
                    color: const Color(0xFFD1D5DB),
                    borderRadius: BorderRadius.circular(4),
                  ),
                ),
              ),
              const SizedBox(height: 16),
              Row(
                children: [
                  Container(
                    padding: const EdgeInsets.symmetric(horizontal: 10, vertical: 5),
                    decoration: BoxDecoration(
                      color: style.bg,
                      borderRadius: BorderRadius.circular(999),
                    ),
                    child: Text(
                      item.stageLabel,
                      style: TextStyle(
                        fontSize: 11,
                        fontWeight: FontWeight.w700,
                        color: style.fg,
                      ),
                    ),
                  ),
                  const Spacer(),
                  Text(
                    dateFmt.format(item.createdAt.toLocal()),
                    style: const TextStyle(fontSize: 11, color: AppTheme.onSurfaceVariant),
                  ),
                ],
              ),
              const SizedBox(height: 12),
              Text(
                item.title,
                style: const TextStyle(
                  fontSize: 17,
                  fontWeight: FontWeight.w800,
                  color: AppTheme.dark,
                ),
              ),
              const SizedBox(height: 12),
              Container(
                width: double.infinity,
                padding: const EdgeInsets.all(14),
                decoration: BoxDecoration(
                  color: const Color(0xFFF9FAFB),
                  borderRadius: BorderRadius.circular(14),
                  border: Border.all(color: const Color(0xFFE5E7EB)),
                ),
                child: SelectableText(
                  item.message,
                  style: const TextStyle(
                    fontSize: 13,
                    height: 1.5,
                    color: AppTheme.onSurface,
                  ),
                ),
              ),
              const SizedBox(height: 16),
              SizedBox(
                width: double.infinity,
                height: 44,
                child: ElevatedButton(
                  onPressed: () => Navigator.pop(ctx),
                  style: ElevatedButton.styleFrom(
                    backgroundColor: AppTheme.maroon,
                    foregroundColor: Colors.white,
                    shape: RoundedRectangleBorder(borderRadius: BorderRadius.circular(12)),
                  ),
                  child: const Text('Tutup', style: TextStyle(fontWeight: FontWeight.bold)),
                ),
              ),
            ],
          ),
        ),
      ),
    );
  }

  _StageStyle _stageStyle(String stage) {
    switch (stage) {
      case 'overdue':
        return const _StageStyle(Color(0xFFFEE2E2), Color(0xFFB91C1C), Icons.warning_amber_rounded);
      case 'h1':
        return const _StageStyle(Color(0xFFFFEDD5), Color(0xFFC2410C), Icons.schedule);
      case 'h3':
        return const _StageStyle(Color(0xFFFEF3C7), Color(0xFFB45309), Icons.notifications_active_outlined);
      case 'returned':
        return const _StageStyle(Color(0xFFDCFCE7), Color(0xFF15803D), Icons.check_circle_outline);
      default:
        return const _StageStyle(Color(0xFFE0F2FE), Color(0xFF0369A1), Icons.mark_email_unread_outlined);
    }
  }

  @override
  Widget build(BuildContext context) {
    final hasUnread = _items.any((e) => !e.isRead);
    final dateFmt = DateFormat('dd MMM yyyy, HH:mm');

    return Scaffold(
      backgroundColor: AppTheme.surface,
      appBar: AppBar(
        title: const Text('Kotak Masuk'),
        backgroundColor: AppTheme.maroon,
        foregroundColor: Colors.white,
        elevation: 0,
        actions: [
          if (hasUnread)
            TextButton(
              onPressed: _markAllRead,
              child: const Text(
                'Tandai Dibaca',
                style: TextStyle(color: Colors.white, fontWeight: FontWeight.w700, fontSize: 12),
              ),
            ),
        ],
      ),
      body: ResponsiveContainer(
        child: RefreshIndicator(
          onRefresh: _loadNotifications,
          color: AppTheme.maroon,
          child: _isLoading
              ? const Center(child: CircularProgressIndicator(color: AppTheme.maroon))
              : _items.isEmpty
                  ? ListView(
                      padding: const EdgeInsets.all(32),
                      children: [
                        const SizedBox(height: 80),
                        Icon(Icons.inbox_outlined, size: 64, color: Colors.grey.shade400),
                        const SizedBox(height: 16),
                        const Text(
                          'Belum Ada Pesan Masuk',
                          textAlign: TextAlign.center,
                          style: TextStyle(fontSize: 16, fontWeight: FontWeight.bold, color: AppTheme.dark),
                        ),
                        const SizedBox(height: 6),
                        const Text(
                          'Pengingat masa peminjaman buku (H-3, H-1, terlambat) dan konfirmasi pengembalian akan muncul di sini.',
                          textAlign: TextAlign.center,
                          style: TextStyle(fontSize: 13, color: AppTheme.onSurfaceVariant),
                        ),
                      ],
                    )
                  : ListView.separated(
                      padding: const EdgeInsets.all(16),
                      itemCount: _items.length,
                      separatorBuilder: (_, __) => const SizedBox(height: 10),
                      itemBuilder: (context, index) {
                        final item = _items[index];
                        final style = _stageStyle(item.reminderStage);

                        return InkWell(
                          onTap: () => _openDetail(item),
                          borderRadius: BorderRadius.circular(16),
                          child: Container(
                            padding: const EdgeInsets.all(14),
                            decoration: BoxDecoration(
                              color: item.isRead ? Colors.white : const Color(0xFFFFFBF2),
                              borderRadius: BorderRadius.circular(16),
                              border: Border.all(
                                color: item.isRead ? const Color(0xFFE5E7EB) : AppTheme.gold.withValues(alpha: 0.7),
                                width: item.isRead ? 1 : 1.4,
                              ),
                            ),
                            child: Row(
                              crossAxisAlignment: CrossAxisAlignment.start,
                              children: [
                                Container(
                                  width: 42,
                                  height: 42,
                                  decoration: BoxDecoration(
                                    color: style.bg,
                                    borderRadius: BorderRadius.circular(12),
                                  ),
                                  child: Icon(style.icon, color: style.fg, size: 22),
                                ),
                                const SizedBox(width: 12),
                                Expanded(
                                  child: Column(
                                    crossAxisAlignment: CrossAxisAlignment.start,
                                    children: [
                                      Row(
                                        children: [
                                          Container(
                                            padding: const EdgeInsets.symmetric(horizontal: 8, vertical: 3),
                                            decoration: BoxDecoration(
                                              color: style.bg,
                                              borderRadius: BorderRadius.circular(999),
                                            ),
                                            child: Text(
                                              item.stageLabel,
                                              style: TextStyle(
                                                fontSize: 10,
                                                fontWeight: FontWeight.w700,
                                                color: style.fg,
                                              ),
                                            ),
                                          ),
                                          const Spacer(),
                                          if (!item.isRead)
                                            Container(
                                              width: 8,
                                              height: 8,
                                              decoration: const BoxDecoration(
                                                color: AppTheme.maroon,
                                                shape: BoxShape.circle,
                                              ),
                                            ),
                                        ],
                                      ),
                                      const SizedBox(height: 6),
                                      Text(
                                        item.title,
                                        style: TextStyle(
                                          fontSize: 14,
                                          fontWeight: item.isRead ? FontWeight.w600 : FontWeight.w800,
                                          color: AppTheme.dark,
                                        ),
                                      ),
                                      const SizedBox(height: 4),
                                      Text(
                                        item.message.replaceAll('\n', ' '),
                                        maxLines: 2,
                                        overflow: TextOverflow.ellipsis,
                                        style: const TextStyle(fontSize: 12, color: AppTheme.onSurfaceVariant),
                                      ),
                                      const SizedBox(height: 6),
                                      Text(
                                        dateFmt.format(item.createdAt.toLocal()),
                                        style: const TextStyle(fontSize: 11, color: AppTheme.onSurfaceVariant),
                                      ),
                                    ],
                                  ),
                                ),
                              ],
                            ),
                          ),
                        );
                      },
                    ),
        ),
      ),
    );
  }
}

class _StageStyle {
  final Color bg;
  final Color fg;
  final IconData icon;
  const _StageStyle(this.bg, this.fg, this.icon);
}

