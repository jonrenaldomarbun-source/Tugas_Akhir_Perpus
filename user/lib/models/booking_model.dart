import 'package:flutter/material.dart';

enum BookingStatus {
  menungguPersetujuan,
  siapDiambil,
  sedangDipinjam,
  selesai,
  dibatalkan,
}

class BookingModel {
  final int id;
  final String bookingCode;
  final int bookId;
  final String bookTitle;
  final String bookCode;
  final String bookAuthor;
  final String borrowerName;
  final String borrowerPhone;
  final String borrowerEmail;
  final DateTime borrowDate;
  final DateTime dueDate;
  final DateTime? returnDate;
  final String receiptNumber;
  final String rawStatus;
  final BookingStatus status;
  final String notes;
  final bool isOverdue;

  BookingModel({
    required this.id,
    required this.bookingCode,
    required this.bookId,
    required this.bookTitle,
    required this.bookCode,
    required this.bookAuthor,
    required this.borrowerName,
    required this.borrowerPhone,
    required this.borrowerEmail,
    required this.borrowDate,
    required this.dueDate,
    this.returnDate,
    required this.receiptNumber,
    required this.rawStatus,
    required this.status,
    required this.notes,
    this.isOverdue = false,
  });

  String get statusLabel {
    switch (status) {
      case BookingStatus.menungguPersetujuan:
        return 'Menunggu Persetujuan';
      case BookingStatus.siapDiambil:
        return 'Disetujui / Siap Diambil';
      case BookingStatus.sedangDipinjam:
        return isOverdue ? 'Sedang Dipinjam (Terlambat)' : 'Sedang Dipinjam';
      case BookingStatus.selesai:
        return 'Selesai / Dikembalikan';
      case BookingStatus.dibatalkan:
        return 'Dibatalkan';
    }
  }

  String get statusActionHint {
    switch (status) {
      case BookingStatus.menungguPersetujuan:
        return 'Menunggu pemberitahuan dari pustakawan';
      case BookingStatus.siapDiambil:
        return 'Segera datang ke perpustakaan untuk mengambil buku';
      case BookingStatus.sedangDipinjam:
        return 'Baca dan kembalikan tepat waktu sebelum jatuh tempo';
      case BookingStatus.selesai:
        return 'Buku telah dikembalikan';
      case BookingStatus.dibatalkan:
        return 'Booking dibatalkan atau ditolak; ajukan kembali bila perlu';
    }
  }

  Color get statusColor {
    switch (status) {
      case BookingStatus.menungguPersetujuan:
        return const Color(0xFFD97706); // Amber 600
      case BookingStatus.siapDiambil:
        return const Color(0xFF0D9488); // Teal 600
      case BookingStatus.sedangDipinjam:
        return isOverdue ? const Color(0xFFDC2626) : const Color(0xFF2563EB);
      case BookingStatus.selesai:
        return const Color(0xFF059669); // Emerald 600
      case BookingStatus.dibatalkan:
        return const Color(0xFFDC2626); // Red 600
    }
  }

  Color get statusBgColor {
    switch (status) {
      case BookingStatus.menungguPersetujuan:
        return const Color(0xFFFEF3C7);
      case BookingStatus.siapDiambil:
        return const Color(0xFFCCFBF1);
      case BookingStatus.sedangDipinjam:
        return isOverdue ? const Color(0xFFFEE2E2) : const Color(0xFFDBEAFE);
      case BookingStatus.selesai:
        return const Color(0xFFD1FAE5);
      case BookingStatus.dibatalkan:
        return const Color(0xFFFEE2E2);
    }
  }

  IconData get statusIcon {
    switch (status) {
      case BookingStatus.menungguPersetujuan:
        return Icons.hourglass_top_rounded;
      case BookingStatus.siapDiambil:
        return Icons.inventory_2_rounded;
      case BookingStatus.sedangDipinjam:
        return Icons.menu_book_rounded;
      case BookingStatus.selesai:
        return Icons.task_alt_rounded;
      case BookingStatus.dibatalkan:
        return Icons.cancel_outlined;
    }
  }

  static BookingStatus parseStatus(String raw) {
    final s = raw.trim().toLowerCase();
    if (s == 'returned' || s.contains('selesai') || s.contains('dikembalikan')) {
      return BookingStatus.selesai;
    }
    if (s == 'cancelled' || s == 'canceled' || s == 'rejected' || s.contains('batal') || s.contains('tolak')) {
      return BookingStatus.dibatalkan;
    }
    return BookingStatus.sedangDipinjam;
  }

  factory BookingModel.fromJson(Map<String, dynamic> json) {
    final book = json['book'] is Map<String, dynamic>
        ? json['book'] as Map<String, dynamic>
        : <String, dynamic>{};

    final bmn = (book['bmn_code'] ?? '').toString();
    final ddc = (book['ddc_code'] ?? '').toString();
    final resolvedCode = bmn.isNotEmpty
        ? bmn
        : (ddc.isNotEmpty ? ddc : (json['book_code'] ?? '-').toString());

    final rawStatus = (json['status'] ?? 'borrowed').toString();
    final parsedStatus = parseStatus(rawStatus);

    DateTime parseDate(dynamic val, DateTime fallback) {
      if (val == null) return fallback;
      return DateTime.tryParse(val.toString()) ?? fallback;
    }

    final now = DateTime.now();
    final borrowDate = parseDate(json['borrow_date'], now);
    final dueDate = parseDate(json['due_date'], borrowDate.add(const Duration(days: 21)));
    final today = DateTime(now.year, now.month, now.day);
    final dueDay = DateTime(dueDate.year, dueDate.month, dueDate.day);
    final isOverdue = rawStatus.trim().toLowerCase() == 'overdue' ||
        (parsedStatus == BookingStatus.sedangDipinjam && dueDay.isBefore(today));
    final returnDate = json['return_date'] != null
        ? DateTime.tryParse(json['return_date'].toString())
        : null;

    return BookingModel(
      id: json['id'] is int ? json['id'] : int.tryParse('${json['id']}') ?? 0,
      bookingCode: (json['booking_code'] ?? '-').toString(),
      bookId: json['book_id'] is int ? json['book_id'] : int.tryParse('${json['book_id']}') ?? 0,
      bookTitle: (book['title'] ?? json['book_title'] ?? 'Judul Buku').toString(),
      bookCode: resolvedCode,
      bookAuthor: (book['author'] ?? json['book_author'] ?? '-').toString(),
      borrowerName: (json['borrower_name'] ?? '').toString(),
      borrowerPhone: (json['borrower_phone'] ?? '').toString(),
      borrowerEmail: (json['borrower_email'] ?? '').toString(),
      borrowDate: borrowDate,
      dueDate: dueDate,
      returnDate: returnDate,
      receiptNumber: (json['receipt_number'] ?? '-').toString(),
      rawStatus: rawStatus,
      status: parsedStatus,
      notes: (json['notes'] ?? '').toString(),
      isOverdue: isOverdue,
    );
  }

  Map<String, dynamic> toJson() {
    return {
      'id': id,
      'booking_code': bookingCode,
      'book_id': bookId,
      'book_title': bookTitle,
      'book_code': bookCode,
      'book_author': bookAuthor,
      'borrower_name': borrowerName,
      'borrower_phone': borrowerPhone,
      'borrower_email': borrowerEmail,
      'borrow_date': borrowDate.toIso8601String(),
      'due_date': dueDate.toIso8601String(),
      'return_date': returnDate?.toIso8601String(),
      'receipt_number': receiptNumber,
      'status': rawStatus,
      'notes': notes,
    };
  }

  /// Data contoh untuk memperlihatkan seluruh variasi status booking (Gambar 1.5.3)
  static List<BookingModel> sampleBookings({String borrowerName = 'Pegawai Demo BPK', String borrowerEmail = 'pegawai.demo@bpk.go.id'}) {
    final now = DateTime.now();
    return [
      BookingModel(
        id: 101,
        bookingCode: 'BK-20261216-101',
        bookId: 1,
        bookTitle: 'Investigasi & Audit Forensik Keuangan Negara',
        bookCode: '301.02',
        bookAuthor: 'Prof. Dr. Suwardi, M.Acc., CFrA.',
        borrowerName: borrowerName,
        borrowerPhone: '08212121211',
        borrowerEmail: borrowerEmail,
        borrowDate: now,
        dueDate: now.add(const Duration(days: 21)),
        receiptNumber: 'STT-BPK-2026/12/101',
        rawStatus: 'approved',
        status: BookingStatus.siapDiambil,
        notes: 'Buku telah disiapkan di meja sirkulasi Lt. 1. Harap diambil maksimal 2 hari kerja.',
      ),
      BookingModel(
        id: 102,
        bookingCode: 'BK-20261216-102',
        bookId: 2,
        bookTitle: 'Akuntansi Sektor Publik & Standar Akuntansi Pemerintahan',
        bookCode: '301.05',
        bookAuthor: 'Prof. Dr. Indra Bastian, MBA., Akt.',
        borrowerName: borrowerName,
        borrowerPhone: '08212121211',
        borrowerEmail: borrowerEmail,
        borrowDate: now,
        dueDate: now.add(const Duration(days: 21)),
        receiptNumber: 'STT-BPK-2026/12/102',
        rawStatus: 'pending',
        status: BookingStatus.menungguPersetujuan,
        notes: 'Pengajuan booking sedang ditinjau oleh pustakawan untuk verifikasi ketersediaan fisik.',
      ),
      BookingModel(
        id: 103,
        bookingCode: 'BK-20261205-087',
        bookId: 3,
        bookTitle: 'Standar Pemeriksaan Keuangan Negara (SPKN)',
        bookCode: 'BMN-BPK-2026-001',
        bookAuthor: 'Badan Pemeriksa Keuangan RI',
        borrowerName: borrowerName,
        borrowerPhone: '08212121211',
        borrowerEmail: borrowerEmail,
        borrowDate: now.subtract(const Duration(days: 10)),
        dueDate: now.add(const Duration(days: 11)),
        receiptNumber: 'STT-BPK-2026/12/087',
        rawStatus: 'borrowed',
        status: BookingStatus.sedangDipinjam,
        notes: 'Peminjaman standar 21 hari kalender. Mohon kembalikan sebelum tanggal jatuh tempo.',
      ),
      BookingModel(
        id: 104,
        bookingCode: 'BK-20261110-042',
        bookId: 4,
        bookTitle: 'Hukum Pemeriksaan Pengelolaan & Tanggung Jawab Keuangan Negara',
        bookCode: 'BMN-BPK-2026-002',
        bookAuthor: 'Dr. Herman Santoso, S.H., M.Hum.',
        borrowerName: borrowerName,
        borrowerPhone: '08212121211',
        borrowerEmail: borrowerEmail,
        borrowDate: now.subtract(const Duration(days: 35)),
        dueDate: now.subtract(const Duration(days: 14)),
        returnDate: now.subtract(const Duration(days: 16)),
        receiptNumber: 'STT-BPK-2026/11/042',
        rawStatus: 'returned',
        status: BookingStatus.selesai,
        notes: 'Buku dikembalikan tepat waktu dalam kondisi baik.',
      ),
      BookingModel(
        id: 105,
        bookingCode: 'BK-20261102-019',
        bookId: 5,
        bookTitle: 'Cybersecurity & Data Privacy in Government Agencies',
        bookCode: '301.18',
        bookAuthor: 'Dr. R. Pratama, M.T., CISA',
        borrowerName: borrowerName,
        borrowerPhone: '08212121211',
        borrowerEmail: borrowerEmail,
        borrowDate: now.subtract(const Duration(days: 42)),
        dueDate: now.subtract(const Duration(days: 21)),
        receiptNumber: 'STT-BPK-2026/11/019',
        rawStatus: 'cancelled',
        status: BookingStatus.dibatalkan,
        notes: 'Dibatalkan otomatis karena buku tidak diambil melewati batas waktu pengambilan.',
      ),
    ];
  }
}

