import 'dart:convert';
import 'package:flutter/foundation.dart';
import 'package:http/http.dart' as http;
import '../models/book_model.dart';
import '../models/collection_model.dart';

class ApiService {
  // Base URL untuk Backend Go (Gin & GORM)
  static String get defaultBaseUrl {
    if (!kIsWeb && defaultTargetPlatform == TargetPlatform.android) {
      return 'http://10.0.2.2:8080/api/v1';
    }
    return 'http://127.0.0.1:8080/api/v1';
  }

  static String baseUrl = defaultBaseUrl;

  static Map<String, String> get _headers => {
    'Content-Type': 'application/json',
    'Accept': 'application/json',
  };

  /// Resolve relative or absolute URLs to full URLs matching the active platform
  static String resolveUrl(String? path) {
    if (path == null || path.trim().isEmpty) return '';
    var trimmed = path.trim().replaceAll(r'\', '/');
    final serverRoot = baseUrl.replaceAll(RegExp(r'/api/v1/?$'), '');

    if (trimmed.startsWith('http://') || trimmed.startsWith('https://')) {
      if (!kIsWeb && defaultTargetPlatform == TargetPlatform.android) {
        trimmed = trimmed
            .replaceFirst('127.0.0.1:8080', '10.0.2.2:8080')
            .replaceFirst('localhost:8080', '10.0.2.2:8080')
            .replaceFirst('127.0.0.1:8000', '10.0.2.2:8080')
            .replaceFirst('localhost:8000', '10.0.2.2:8080');
      } else {
        trimmed = trimmed
            .replaceFirst(':8000', ':8080');
      }
      return trimmed;
    }

    // Clean leading slash
    final cleanPath = trimmed.startsWith('/') ? trimmed.substring(1) : trimmed;

    // Direct serve via Go static /assets/ or /static/
    return '$serverRoot/$cleanPath';
  }

  /// Track Card Click in Go CMS DB
  static Future<void> trackCardClick(String cardKey) async {
    try {
      await http.post(
        Uri.parse('$baseUrl/track-click'),
        headers: _headers,
        body: jsonEncode({'card_key': cardKey}),
      ).timeout(const Duration(seconds: 4));
    } catch (_) {}
  }

  /// Fetch physical books catalog
  static Future<List<BookModel>> getBooks({String? search, String? category}) async {
    try {
      final uri = Uri.parse('$baseUrl/books').replace(queryParameters: {
        if (search != null && search.isNotEmpty) 'search': search,
        if (category != null && category.isNotEmpty) 'category': category,
      });

      final response = await http.get(uri, headers: _headers).timeout(const Duration(seconds: 5));
      if (response.statusCode == 200) {
        final body = jsonDecode(response.body);
        final List data = body['data'] ?? [];
        return data.map((item) => BookModel.fromJson(item)).toList();
      }
    } catch (e) {
      debugPrint('Error getBooks: $e');
    }

    // Fallback Mock Data matching current DB for demo/offline
    return _mockBooks.where((b) {
      if (search != null && search.isNotEmpty) {
        final s = search.toLowerCase();
        final matchTitle = b.title.toLowerCase().contains(s);
        final matchAuthor = (b.author ?? '').toLowerCase().contains(s);
        if (!matchTitle && !matchAuthor) return false;
      }
      if (category != null && category.isNotEmpty && category != 'Semua Kategori & Subjek' && category != 'Semua') {
        if (b.category != category && b.subject != category) return false;
      }
      return true;
    }).toList();
  }

  /// Fetch master categories list
  static Future<List<Map<String, dynamic>>> getCategories() async {
    try {
      final response = await http.get(Uri.parse('$baseUrl/categories'), headers: _headers).timeout(const Duration(seconds: 5));
      if (response.statusCode == 200) {
        final body = jsonDecode(response.body);
        final List data = body['data'] ?? [];
        return data.cast<Map<String, dynamic>>();
      }
    } catch (e) {
      debugPrint('Error getCategories: $e');
    }
    return [];
  }

  /// Fetch digital PDF collections
  static Future<List<CollectionModel>> getCollections({String? search, String? category}) async {
    try {
      final uri = Uri.parse('$baseUrl/collections').replace(queryParameters: {
        if (search != null && search.isNotEmpty) 'search': search,
        if (category != null && category.isNotEmpty) 'category': category,
      });

      final response = await http.get(uri, headers: _headers).timeout(const Duration(seconds: 5));
      if (response.statusCode == 200) {
        final body = jsonDecode(response.body);
        final List data = body['data'] ?? [];
        return data.map((item) => CollectionModel.fromJson(item)).toList();
      }
    } catch (e) {
      debugPrint('Error getCollections: $e');
    }

    return _mockCollections;
  }

  /// Submit visitor check-in
  static Future<Map<String, dynamic>> submitAttendance(Map<String, dynamic> data) async {
    try {
      final response = await http.post(
        Uri.parse('$baseUrl/attendances'),
        headers: _headers,
        body: jsonEncode(data),
      ).timeout(const Duration(seconds: 6));

      if (response.statusCode == 200 || response.statusCode == 201) {
        return jsonDecode(response.body);
      } else {
        try {
          final err = jsonDecode(response.body);
          return {'status': 'error', 'message': err['message'] ?? 'Gagal menyimpan daftar hadir'};
        } catch (_) {
          return {'status': 'error', 'message': 'Gagal menyimpan daftar hadir (HTTP ${response.statusCode})'};
        }
      }
    } catch (e) {
      return {'status': 'error', 'message': 'Gagal terhubung ke database backend: $e'};
    }
  }

  /// Submit book loan booking
  static Future<Map<String, dynamic>> submitBooking(Map<String, dynamic> data) async {
    try {
      final response = await http.post(
        Uri.parse('$baseUrl/bookings'),
        headers: _headers,
        body: jsonEncode(data),
      ).timeout(const Duration(seconds: 6));

      if (response.statusCode == 200 || response.statusCode == 201) {
        return jsonDecode(response.body);
      } else {
        try {
          final err = jsonDecode(response.body);
          return {'status': 'error', 'message': err['message'] ?? 'Gagal memproses booking'};
        } catch (_) {
          return {'status': 'error', 'message': 'Gagal memproses booking (HTTP ${response.statusCode})'};
        }
      }
    } catch (e) {
      return {'status': 'error', 'message': 'Gagal terhubung ke database backend: $e'};
    }
  }

  /// Submit visit schedule
  static Future<Map<String, dynamic>> submitVisit(Map<String, dynamic> data) async {
    try {
      final response = await http.post(
        Uri.parse('$baseUrl/visits'),
        headers: _headers,
        body: jsonEncode(data),
      ).timeout(const Duration(seconds: 6));

      if (response.statusCode == 200 || response.statusCode == 201) {
        return jsonDecode(response.body);
      } else {
        try {
          final err = jsonDecode(response.body);
          return {'status': 'error', 'message': err['message'] ?? 'Gagal memproses pengajuan kunjungan'};
        } catch (_) {
          return {'status': 'error', 'message': 'Gagal memproses kunjungan (HTTP ${response.statusCode})'};
        }
      }
    } catch (e) {
      return {'status': 'error', 'message': 'Gagal terhubung ke database backend: $e'};
    }
  }

  /// Submit 5-Emoji Rating / Survey
  static Future<Map<String, dynamic>> submitRating(int score, {String? name, String? type, String? saran}) async {
    final vType = (type ?? '').toLowerCase() == 'eksternal' ? 'external' : 'internal';
    final payload = {
      'visitor_name': name ?? 'Pengunjung',
      'visitor_type': vType,
      'rating_emoji': score,
      'feedback_text': saran ?? '',
    };
    return submitSurvey(payload);
  }

  /// Submit Detailed Survey ke Go Backend
  static Future<Map<String, dynamic>> submitSurvey(Map<String, dynamic> data) async {
    try {
      final response = await http.post(
        Uri.parse('$baseUrl/surveys'),
        headers: _headers,
        body: jsonEncode(data),
      ).timeout(const Duration(seconds: 6));

      if (response.statusCode == 200 || response.statusCode == 201) {
        return jsonDecode(response.body);
      } else {
        try {
          final err = jsonDecode(response.body);
          return {'status': 'error', 'message': err['message'] ?? 'Gagal memproses survey'};
        } catch (_) {
          return {'status': 'error', 'message': 'Gagal memproses survey (HTTP ${response.statusCode})'};
        }
      }
    } catch (e) {
      return {'status': 'error', 'message': 'Gagal terhubung ke database backend: $e'};
    }
  }

  // Demo / Offline Mock Data (synchronized with live Go CMS DB)
  static final List<BookModel> _mockBooks = [
    BookModel(
      id: 1,
      bookNumber: 'BMN-BPK-2026-001',
      title: 'Standar Pemeriksaan Keuangan Negara (SPKN)',
      author: 'Badan Pemeriksa Keuangan RI',
      category: 'Audit Keuangan',
      subject: 'Audit Keuangan',
      publisher: 'Jakarta : BPK RI, 2024',
      bookYear: '2024',
      edition: 'Cetakan ke-2',
      physicalDescription: '340 Halaman ; 24 cm.',
      isbn: '978-602-446-2026',
      language: 'Indonesia',
      coverImage: 'http://127.0.0.1:8080/assets/uploads/covers/spkn.webp',
      stock: 3,
      status: 'Tersedia',
    ),
    BookModel(
      id: 2,
      bookNumber: 'BMN-BPK-2026-002',
      title: 'Hukum Pemeriksaan Pengelolaan dan Tanggung Jawab Keuangan Negara',
      author: 'Dr. Herman Santoso, S.H., M.Hum.',
      category: 'Ilmu Hukum',
      subject: 'Ilmu Hukum',
      publisher: 'Bandar Lampung : Unila Press, 2023',
      bookYear: '2023',
      edition: 'Cetakan pertama',
      physicalDescription: '280 Halaman ; 21 cm.',
      isbn: '978-602-555-1234',
      language: 'Indonesia',
      coverImage: 'http://127.0.0.1:8080/assets/uploads/covers/hukum_keuangan.webp',
      stock: 2,
      status: 'Tersedia',
    ),
  ];

  static final List<CollectionModel> _mockCollections = [
    CollectionModel(
      id: 1,
      title: 'LHP LKPD Provinsi Lampung TA 2024',
      category: 'LHP Keuangan Daerah',
      description: 'Laporan Hasil Pemeriksaan atas Laporan Keuangan Pemerintah Daerah Provinsi Lampung.',
      filePath: 'http://127.0.0.1:8080/assets/uploads/documents/LHP_LKPD_Lampung_2024.pdf',
      fileSize: '18.4 MB',
      createdAt: '2026-05-20 10:00:00',
    ),
  ];
}
