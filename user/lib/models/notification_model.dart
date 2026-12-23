class NotificationModel {
  final int id;
  final int userId;
  final int? bookingId;
  final String reminderStage; // 'h3', 'h1', 'overdue', 'returned', 'manual'
  final String title;
  final String message;
  final bool isRead;
  final DateTime? readAt;
  final DateTime createdAt;

  NotificationModel({
    required this.id,
    required this.userId,
    this.bookingId,
    required this.reminderStage,
    required this.title,
    required this.message,
    required this.isRead,
    this.readAt,
    required this.createdAt,
  });

  factory NotificationModel.fromJson(Map<String, dynamic> json) {
    return NotificationModel(
      id: json['id'] is int ? json['id'] : int.tryParse('${json['id']}') ?? 0,
      userId: json['user_id'] is int ? json['user_id'] : int.tryParse('${json['user_id']}') ?? 0,
      bookingId: json['booking_id'] is int ? json['booking_id'] : int.tryParse('${json['booking_id']}'),
      reminderStage: (json['reminder_stage'] ?? 'manual').toString(),
      title: (json['title'] ?? 'Notifikasi Perpustakaan').toString(),
      message: (json['message'] ?? '').toString(),
      isRead: json['is_read'] == true,
      readAt: json['read_at'] != null ? DateTime.tryParse(json['read_at'].toString()) : null,
      createdAt: DateTime.tryParse((json['created_at'] ?? '').toString()) ?? DateTime.now(),
    );
  }

  String get stageLabel {
    switch (reminderStage) {
      case 'h3':
        return 'H-3 Jatuh Tempo';
      case 'h1':
        return 'H-1 Jatuh Tempo';
      case 'overdue':
        return 'Terlambat';
      case 'returned':
        return 'Dikembalikan';
      default:
        return 'Info Admin';
    }
  }
}

