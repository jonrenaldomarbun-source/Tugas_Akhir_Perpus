import 'package:flutter/material.dart';

enum VisitStatus {
  pending,
  confirmed,
  rejected,
}

class VisitModel {
  final int id;
  final String institutionName;
  final String personInCharge;
  final String phone;
  final String email;
  final int totalVisitor;
  final DateTime? visitDate;
  final String timeSlot;
  final String roomLocation;
  final String purpose;
  final VisitStatus status;
  final String notes;
  final DateTime? createdAt;

  VisitModel({
    required this.id,
    required this.institutionName,
    required this.personInCharge,
    this.phone = '',
    this.email = '',
    this.totalVisitor = 1,
    this.visitDate,
    this.timeSlot = '',
    this.roomLocation = '',
    this.purpose = '',
    required this.status,
    this.notes = '',
    this.createdAt,
  });

  String get statusLabel {
    switch (status) {
      case VisitStatus.pending:
        return 'Menunggu Persetujuan';
      case VisitStatus.confirmed:
        return 'Diterima Admin';
      case VisitStatus.rejected:
        return 'Ditolak Admin';
    }
  }

  Color get statusColor {
    switch (status) {
      case VisitStatus.pending:
        return const Color(0xFFD97706);
      case VisitStatus.confirmed:
        return const Color(0xFF059669);
      case VisitStatus.rejected:
        return const Color(0xFFDC2626);
    }
  }

  Color get statusBgColor {
    switch (status) {
      case VisitStatus.pending:
        return const Color(0xFFFFFBEB);
      case VisitStatus.confirmed:
        return const Color(0xFFECFDF5);
      case VisitStatus.rejected:
        return const Color(0xFFFEF2F2);
    }
  }

  Color get statusBorderColor {
    switch (status) {
      case VisitStatus.pending:
        return const Color(0xFFFDE68A);
      case VisitStatus.confirmed:
        return const Color(0xFFA7F3D0);
      case VisitStatus.rejected:
        return const Color(0xFFFECACA);
    }
  }

  IconData get statusIcon {
    switch (status) {
      case VisitStatus.pending:
        return Icons.hourglass_top_rounded;
      case VisitStatus.confirmed:
        return Icons.check_circle_rounded;
      case VisitStatus.rejected:
        return Icons.cancel_rounded;
    }
  }

  static VisitStatus _parseStatus(String? raw) {
    switch ((raw ?? '').toLowerCase().trim()) {
      case 'confirmed':
      case 'approved':
        return VisitStatus.confirmed;
      case 'rejected':
      case 'declined':
        return VisitStatus.rejected;
      default:
        return VisitStatus.pending;
    }
  }

  factory VisitModel.fromJson(Map<String, dynamic> json) {
    return VisitModel(
      id: (json['id'] as num?)?.toInt() ?? 0,
      institutionName: json['institution_name']?.toString() ?? '-',
      personInCharge: json['person_in_charge']?.toString() ?? '-',
      phone: json['phone']?.toString() ?? '',
      email: json['email']?.toString() ?? '',
      totalVisitor: (json['total_visitor'] as num?)?.toInt() ?? 1,
      visitDate: json['visit_date'] != null
          ? DateTime.tryParse(json['visit_date'].toString())
          : null,
      timeSlot: json['time_slot']?.toString() ?? '',
      roomLocation: json['room_location']?.toString() ?? 'Ruang Baca LION',
      purpose: json['purpose']?.toString() ?? '-',
      status: _parseStatus(json['status']?.toString()),
      notes: json['notes']?.toString() ?? '',
      createdAt: json['created_at'] != null
          ? DateTime.tryParse(json['created_at'].toString())
          : null,
    );
  }
}

