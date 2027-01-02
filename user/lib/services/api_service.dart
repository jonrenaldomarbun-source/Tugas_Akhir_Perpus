import 'dart:async';
import 'dart:convert';
import 'package:flutter/foundation.dart';
import 'package:http/http.dart' as http;
import '../models/auth_user_model.dart';
import '../models/book_model.dart';
import '../models/booking_model.dart';
import '../models/collection_model.dart';
import '../models/notification_model.dart';
import '../models/visit_model.dart';
import 'session_service.dart';

class ApiService {
  // Override opsional saat build/run via: --dart-define=API_BASE_URL=https://.../api/v1
  static const String _envBaseUrl = String.fromEnvironment('API_BASE_URL');

  // Base URL untuk Backend Go (Gin & GORM)
  static String get defaultBaseUrl {
    final envUrl = _envBaseUrl.trim();
    if (envUrl.isNotEmpty) {
      return envUrl.replaceAll(RegExp(r'/+$'), '');
    }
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
    final rawTrimmed = path.trim();
    if (rawTrimmed.startsWith('data:')) {
      return rawTrimmed;
    }
    var trimmed = rawTrimmed.replaceAll(r'\', '/');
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

  // =========================================================================
  // AUTENTIKASI PENGGUNA (Internal BPK & Eksternal Publik)
  // =========================================================================

  static String get googleOAuthUrl => '$baseUrl/external/auth/google';

  /// Memulai sesi OAuth Google untuk aplikasi Flutter (mengembalikan auth_url dan poll_token)
  static Future<Map<String, dynamic>> initGoogleOAuth() async {
    try {
      final response = await http
          .get(Uri.parse('$baseUrl/external/auth/google/init'), headers: _headers)
          .timeout(const Duration(seconds: 8));
      final body = jsonDecode(response.body) as Map<String, dynamic>;
      if (response.statusCode == 200 && body['success'] == true && body['data'] is Map<String, dynamic>) {
        final data = body['data'] as Map<String, dynamic>;
        return {
          'success': true,
          'auth_url': (data['auth_url'] ?? '').toString(),
          'poll_token': (data['poll_token'] ?? '').toString(),
        };
      }
      return {
        'success': false,
        'message': (body['message'] ?? 'Gagal memulai login Google').toString(),
      };
    } catch (e) {
      return {'success': false, 'message': 'Gagal terhubung ke server: $e'};
    }
  }

  /// Memeriksa apakah login OAuth di browser sudah selesai dan menyimpan token sesi
  static Future<Map<String, dynamic>> pollOAuthResult(String pollToken) async {
    try {
      final response = await http
          .get(
            Uri.parse('$baseUrl/external/auth/poll?token=${Uri.encodeQueryComponent(pollToken)}'),
            headers: _headers,
          )
          .timeout(const Duration(seconds: 6));
      if (response.statusCode == 200) {
        final body = jsonDecode(response.body) as Map<String, dynamic>;
        final data = body['data'];
        if (data is Map<String, dynamic>) {
          final status = (data['status'] ?? 'pending').toString();
          if (status == 'completed' && data['auth'] is Map<String, dynamic>) {
            await _saveTokensIfPresent({'success': true, 'data': data['auth']});
          }
          return {
            'status': status,
            'message': (data['message'] ?? '').toString(),
          };
        }
      }
    } catch (_) {}
    return {'status': 'pending'};
  }

  /// Cek apakah kredensial OAuth Google & Facebook sudah diisi di .env backend
  static Future<Map<String, bool>> getOAuthProviders() async {
    try {
      final response = await http
          .get(Uri.parse('$baseUrl/external/auth/providers'), headers: _headers)
          .timeout(const Duration(seconds: 5));
      if (response.statusCode == 200) {
        final body = jsonDecode(response.body) as Map<String, dynamic>;
        final data = body['data'];
        if (data is Map<String, dynamic>) {
          return {
            'google': data['google'] == true,
            'facebook': data['facebook'] == true,
          };
        }
      }
    } catch (_) {}
    return {'google': false, 'facebook': false};
  }

  static Future<Map<String, dynamic>> _postAuth(String path, Map<String, dynamic> payload) async {
    try {
      final response = await http
          .post(
            Uri.parse('$baseUrl$path'),
            headers: _headers,
            body: jsonEncode(payload),
          )
          .timeout(const Duration(seconds: 10));

      final body = jsonDecode(response.body) as Map<String, dynamic>;
      if (response.statusCode >= 200 && response.statusCode < 300 && body['success'] == true) {
        return body;
      }
      return {
        'success': false,
        'message': body['message'] ?? 'Permintaan gagal (HTTP ${response.statusCode})',
        'errors': body['errors'],
      };
    } catch (e) {
      return {
        'success': false,
        'message': 'Gagal terhubung ke server backend ($baseUrl): $e',
      };
    }
  }

  static Future<Map<String, dynamic>> _saveTokensIfPresent(Map<String, dynamic> res) async {
    if (res['success'] == true && res['data'] is Map<String, dynamic>) {
      final data = res['data'] as Map<String, dynamic>;
      final access = (data['access_token'] ?? '').toString();
      final refresh = (data['refresh_token'] ?? '').toString();
      final userJson = data['user'];
      if (access.isNotEmpty && refresh.isNotEmpty && userJson is Map<String, dynamic>) {
        await SessionService.saveAuthSession(
          accessToken: access,
          refreshToken: refresh,
          user: AuthUserModel.fromJson(userJson),
        );
      }
    }
    return res;
  }

  /// Registrasi Internal Pegawai BPK (@bpk.go.id)
  static Future<Map<String, dynamic>> registerInternal({
    required String fullName,
    required String email,
    required String nip,
    required String unitKerja,
    required String password,
    required String confirmPassword,
  }) {
    return _postAuth('/internal/register', {
      'full_name': fullName,
      'email': email,
      'nip': nip,
      'unit_kerja': unitKerja,
      'password': password,
      'confirm_password': confirmPassword,
    });
  }

  /// Login Internal Pegawai BPK
  static Future<Map<String, dynamic>> loginInternal({
    required String email,
    required String password,
  }) async {
    final res = await _postAuth('/internal/login', {
      'email': email,
      'password': password,
    });
    return _saveTokensIfPresent(res);
  }

  /// Ambil tantangan liveness acak untuk login wajah internal
  static Future<Map<String, dynamic>> getFaceChallenge() async {
    try {
      final response = await http
          .get(Uri.parse('$baseUrl/internal/face/challenge'), headers: _headers)
          .timeout(const Duration(seconds: 8));
      final body = jsonDecode(response.body) as Map<String, dynamic>;
      if (response.statusCode >= 200 && response.statusCode < 300 && body['success'] == true) {
        return body;
      }
      return {'success': false, 'message': body['message'] ?? 'Gagal memuat tantangan liveness'};
    } catch (e) {
      return {'success': false, 'message': 'Gagal terhubung ke server: $e'};
    }
  }

  /// Login Internal menggunakan pengenalan wajah (1:1 dengan email)
  static Future<Map<String, dynamic>> loginInternalWithFace({
    required String email,
    required List<String> images,
    required String challengeToken,
  }) async {
    try {
      final response = await http
          .post(
            Uri.parse('$baseUrl/internal/face/login'),
            headers: _headers,
            body: jsonEncode({
              'email': email,
              'images': images,
              'challenge_token': challengeToken,
            }),
          )
          .timeout(const Duration(seconds: 65));

      final body = jsonDecode(response.body) as Map<String, dynamic>;
      if (response.statusCode >= 200 && response.statusCode < 300 && body['success'] == true) {
        return await _saveTokensIfPresent(body);
      }
      return {
        'success': false,
        'message': body['message'] ?? 'Verifikasi wajah gagal (HTTP ${response.statusCode})',
      };
    } on TimeoutException {
      return {
        'success': false,
        'message': 'Verifikasi wajah melebihi batas waktu. Pastikan server backend dan layanan pengenalan wajah aktif, lalu coba lagi.',
      };
    } catch (e) {
      return {'success': false, 'message': 'Gagal terhubung ke server ($baseUrl): $e'};
    }
  }

  /// Cek status pendaftaran wajah milik user internal yang sedang login
  static Future<Map<String, dynamic>> getFaceStatus() async {
    try {
      final token = await SessionService.getAccessToken();
      if (token == null || token.isEmpty) {
        return {'success': false, 'message': 'Sesi login tidak ditemukan'};
      }
      final response = await http
          .get(
            Uri.parse('$baseUrl/me/face/status'),
            headers: {..._headers, 'Authorization': 'Bearer $token'},
          )
          .timeout(const Duration(seconds: 8));
      final body = jsonDecode(response.body) as Map<String, dynamic>;
      if (response.statusCode >= 200 && response.statusCode < 300 && body['success'] == true) {
        return body;
      }
      return {'success': false, 'message': body['message'] ?? 'Gagal memuat status biometrik'};
    } catch (e) {
      return {'success': false, 'message': 'Gagal terhubung ke server: $e'};
    }
  }

  /// Daftarkan atau perbarui template wajah (wajib persetujuan UU PDP)
  static Future<Map<String, dynamic>> enrollFace({
    required List<String> images,
    required bool consentAccepted,
  }) async {
    try {
      final token = await SessionService.getAccessToken();
      if (token == null || token.isEmpty) {
        return {'success': false, 'message': 'Sesi login tidak ditemukan'};
      }
      final response = await http
          .post(
            Uri.parse('$baseUrl/me/face/enroll'),
            headers: {..._headers, 'Authorization': 'Bearer $token'},
            body: jsonEncode({
              'images': images,
              'consent_accepted': consentAccepted,
              'consent_version': '1.0',
            }),
          )
          .timeout(const Duration(seconds: 65));
      final body = jsonDecode(response.body) as Map<String, dynamic>;
      if (response.statusCode >= 200 && response.statusCode < 300 && body['success'] == true) {
        return body;
      }
      return {'success': false, 'message': body['message'] ?? 'Pendaftaran wajah gagal'};
    } on TimeoutException {
      return {
        'success': false,
        'message': 'Pendaftaran wajah melebihi batas waktu. Pastikan server backend dan layanan pengenalan wajah aktif, lalu coba lagi.',
      };
    } catch (e) {
      return {'success': false, 'message': 'Gagal terhubung ke server: $e'};
    }
  }

  /// Hapus permanen data biometrik wajah milik user (UU PDP)
  static Future<Map<String, dynamic>> deleteFace() async {
    try {
      final token = await SessionService.getAccessToken();
      if (token == null || token.isEmpty) {
        return {'success': false, 'message': 'Sesi login tidak ditemukan'};
      }
      final response = await http
          .delete(
            Uri.parse('$baseUrl/me/face'),
            headers: {..._headers, 'Authorization': 'Bearer $token'},
          )
          .timeout(const Duration(seconds: 10));
      final body = jsonDecode(response.body) as Map<String, dynamic>;
      if (response.statusCode >= 200 && response.statusCode < 300 && body['success'] == true) {
        return body;
      }
      return {'success': false, 'message': body['message'] ?? 'Gagal menghapus data wajah'};
    } catch (e) {
      return {'success': false, 'message': 'Gagal terhubung ke server: $e'};
    }
  }

  /// Registrasi Eksternal (Publik)
  static Future<Map<String, dynamic>> registerExternal({
    required String fullName,
    required String email,
    String? phone,
    required String password,
    required String confirmPassword,
  }) {
    return _postAuth('/external/register', {
      'full_name': fullName,
      'email': email,
      'phone': phone ?? '',
      'password': password,
      'confirm_password': confirmPassword,
    });
  }

  /// Login Eksternal (Publik)
  static Future<Map<String, dynamic>> loginExternal({
    required String email,
    required String password,
  }) async {
    final res = await _postAuth('/external/login', {
      'email': email,
      'password': password,
    });
    return _saveTokensIfPresent(res);
  }

  /// Refresh Access Token
  static Future<Map<String, dynamic>> refreshAuthToken() async {
    final refresh = await SessionService.getRefreshToken();
    if (refresh == null || refresh.isEmpty) {
      return {'success': false, 'message': 'Refresh token tidak tersedia'};
    }
    final res = await _postAuth('/auth/refresh', {'refresh_token': refresh});
    return _saveTokensIfPresent(res);
  }

  /// Logout Pengguna & Revoke Refresh Token
  static Future<void> logoutUser() async {
    final refresh = await SessionService.getRefreshToken();
    if (refresh != null && refresh.isNotEmpty) {
      await _postAuth('/auth/user-logout', {'refresh_token': refresh});
    }
    await SessionService.clearAuthSession();
  }

  /// Lupa Kata Sandi
  static Future<Map<String, dynamic>> forgotPassword(String email) {
    return _postAuth('/auth/forgot-password', {'email': email});
  }

  /// Kirim Ulang Email Verifikasi
  static Future<Map<String, dynamic>> resendVerification({
    required String email,
    String? userType,
  }) {
    return _postAuth('/auth/resend-verification', {
      'email': email,
      if (userType != null && userType.isNotEmpty) 'user_type': userType,
    });
  }

  /// Reset Kata Sandi dengan Token
  static Future<Map<String, dynamic>> resetPassword({
    required String token,
    required String password,
    required String confirmPassword,
  }) {
    return _postAuth('/auth/reset-password', {
      'token': token,
      'password': password,
      'confirm_password': confirmPassword,
    });
  }

  /// Ambil Profil Aktif (GET /api/v1/me) dengan Bearer Token
  static Future<Map<String, dynamic>> getMyProfile() async {
    var access = await SessionService.getAccessToken();
    if (access == null || access.isEmpty) {
      return {'success': false, 'message': 'Belum login'};
    }

    try {
      var response = await http.get(
        Uri.parse('$baseUrl/me'),
        headers: {
          ..._headers,
          'Authorization': 'Bearer $access',
        },
      ).timeout(const Duration(seconds: 8));

      // Jika access token kedaluwarsa, coba refresh otomatis sekali
      if (response.statusCode == 401) {
        final refreshed = await refreshAuthToken();
        if (refreshed['success'] == true) {
          access = await SessionService.getAccessToken();
          if (access != null && access.isNotEmpty) {
            response = await http.get(
              Uri.parse('$baseUrl/me'),
              headers: {
                ..._headers,
                'Authorization': 'Bearer $access',
              },
            ).timeout(const Duration(seconds: 8));
          }
        }
      }

      final body = jsonDecode(response.body) as Map<String, dynamic>;
      return body;
    } catch (e) {
      return {'success': false, 'message': 'Gagal memuat profil: $e'};
    }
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

  /// Fetch physical books catalog (with automatic retry for serverless cold starts)
  static Future<List<BookModel>> getBooks({String? search, String? category}) async {
    final uri = Uri.parse('$baseUrl/books').replace(queryParameters: {
      if (search != null && search.isNotEmpty) 'search': search,
      if (category != null && category.isNotEmpty) 'category': category,
    });

    for (int attempt = 0; attempt < 2; attempt++) {
      try {
        final response = await http.get(uri, headers: _headers).timeout(const Duration(seconds: 25));
        if (response.statusCode == 200) {
          final body = jsonDecode(response.body);
          final List data = body['data'] ?? [];
          return data.map((item) => BookModel.fromJson(item)).toList();
        }
      } catch (e) {
        debugPrint('Error getBooks (attempt ${attempt + 1}): $e');
      }
    }

    return [];
  }

  /// Fetch master categories list
  static Future<List<Map<String, dynamic>>> getCategories() async {
    for (int attempt = 0; attempt < 2; attempt++) {
      try {
        final response = await http.get(Uri.parse('$baseUrl/categories'), headers: _headers).timeout(const Duration(seconds: 20));
        if (response.statusCode == 200) {
          final body = jsonDecode(response.body);
          final List data = body['data'] ?? [];
          return data.cast<Map<String, dynamic>>();
        }
      } catch (e) {
        debugPrint('Error getCategories (attempt ${attempt + 1}): $e');
      }
    }
    return [];
  }

  /// Fetch digital PDF collections
  static Future<List<CollectionModel>> getCollections({String? search, String? category}) async {
    final uri = Uri.parse('$baseUrl/collections').replace(queryParameters: {
      if (search != null && search.isNotEmpty) 'search': search,
      if (category != null && category.isNotEmpty) 'category': category,
    });

    for (int attempt = 0; attempt < 2; attempt++) {
      try {
        final response = await http.get(uri, headers: _headers).timeout(const Duration(seconds: 25));
        if (response.statusCode == 200) {
          final body = jsonDecode(response.body);
          final List data = body['data'] ?? [];
          return data.map((item) => CollectionModel.fromJson(item)).toList();
        }
      } catch (e) {
        debugPrint('Error getCollections (attempt ${attempt + 1}): $e');
      }
    }

    return [];
  }

  /// Check today's attendance status for logged-in user
  static Future<bool> getTodayAttendanceStatus() async {
    try {
      final response = await _authorizedGet('/attendances/today');
      if (response != null && response.statusCode == 200) {
        final body = jsonDecode(response.body);
        return body['checked_in_today'] == true;
      }
    } catch (e) {
      debugPrint('Error getTodayAttendanceStatus: $e');
    }
    return false;
  }

  /// Submit visitor check-in
  static Future<Map<String, dynamic>> submitAttendance(Map<String, dynamic> data) async {
    try {
      final token = await SessionService.getAccessToken();
      final headers = Map<String, String>.from(_headers);
      if (token != null && token.isNotEmpty) {
        headers['Authorization'] = 'Bearer $token';
      }

      final response = await http.post(
        Uri.parse('$baseUrl/attendances'),
        headers: headers,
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

  /// Helper GET dengan Bearer token + auto-refresh jika 401 + retry cold start
  static Future<http.Response?> _authorizedGet(String path) async {
    for (int attempt = 0; attempt < 2; attempt++) {
      try {
        var token = await SessionService.getAccessToken();
        final headers = Map<String, String>.from(_headers);
        if (token != null && token.isNotEmpty) {
          headers['Authorization'] = 'Bearer $token';
        }

        var response = await http
            .get(Uri.parse('$baseUrl$path'), headers: headers)
            .timeout(const Duration(seconds: 20));

        if (response.statusCode == 401) {
          final refreshed = await refreshAuthToken();
          if (refreshed['success'] == true) {
            token = await SessionService.getAccessToken();
            if (token != null && token.isNotEmpty) {
              headers['Authorization'] = 'Bearer $token';
              response = await http
                  .get(Uri.parse('$baseUrl$path'), headers: headers)
                  .timeout(const Duration(seconds: 20));
            }
          }
        }
        return response;
      } catch (e) {
        debugPrint('Error _authorizedGet($path) attempt ${attempt + 1}: $e');
        if (attempt == 1) rethrow;
      }
    }
    return null;
  }

  /// Cancel user's own booking
  static Future<Map<String, dynamic>> cancelMyBooking(int bookingId) async {
    return _authorizedPost('/bookings/$bookingId/cancel');
  }

  /// Cancel user's own pending visit
  static Future<Map<String, dynamic>> cancelMyVisit(int visitId) async {
    return _authorizedPost('/visits/$visitId/cancel');
  }

  static Future<Map<String, dynamic>> _authorizedPost(String path) async {
    try {
      var token = await SessionService.getAccessToken();
      final headers = Map<String, String>.from(_headers);
      if (token != null && token.isNotEmpty) {
        headers['Authorization'] = 'Bearer $token';
      }

      var response = await http
          .post(Uri.parse('$baseUrl$path'), headers: headers)
          .timeout(const Duration(seconds: 10));

      if (response.statusCode == 401) {
        final refreshed = await refreshAuthToken();
        if (refreshed['success'] == true) {
          token = await SessionService.getAccessToken();
          if (token != null && token.isNotEmpty) {
            headers['Authorization'] = 'Bearer $token';
            response = await http
                .post(Uri.parse('$baseUrl$path'), headers: headers)
                .timeout(const Duration(seconds: 10));
          }
        }
      }

      final body = jsonDecode(response.body) as Map<String, dynamic>;
      if (response.statusCode >= 200 && response.statusCode < 300) {
        return body;
      }
      return {
        'status': 'error',
        'message': body['message'] ?? 'Permintaan gagal (HTTP ${response.statusCode})',
      };
    } catch (e) {
      return {'status': 'error', 'message': 'Gagal terhubung ke server: $e'};
    }
  }

  /// Fetch user's own booking list from backend with status info
  static Future<Map<String, dynamic>> fetchMyBookings() async {
    try {
      final response = await _authorizedGet('/bookings/my');
      if (response != null && response.statusCode == 200) {
        final body = jsonDecode(response.body);
        final List data = body['data'] ?? [];
        final bookings = data
            .whereType<Map<String, dynamic>>()
            .map((item) => BookingModel.fromJson(item))
            .toList();
        return {'success': true, 'data': bookings};
      }
      return {
        'success': false,
        'message': 'Gagal memuat riwayat booking (HTTP ${response?.statusCode ?? '-'})',
      };
    } catch (e) {
      debugPrint('Error fetchMyBookings: $e');
      return {'success': false, 'message': 'Gagal terhubung ke server: $e'};
    }
  }

  /// Fetch user's own booking list from backend
  static Future<List<BookingModel>> getMyBookings() async {
    final res = await fetchMyBookings();
    if (res['success'] == true && res['data'] is List<BookingModel>) {
      return res['data'] as List<BookingModel>;
    }
    return [];
  }

  /// Fetch user's inbox notifications & unread count
  static Future<Map<String, dynamic>> getNotifications() async {
    try {
      final response = await _authorizedGet('/notifications');
      if (response != null && response.statusCode == 200) {
        final body = jsonDecode(response.body);
        final List raw = body['data'] ?? [];
        final items = raw
            .whereType<Map<String, dynamic>>()
            .map((item) => NotificationModel.fromJson(item))
            .toList();
        final unreadCount = body['unread_count'] is int
            ? body['unread_count'] as int
            : items.where((e) => !e.isRead).length;
        return {'items': items, 'unread_count': unreadCount};
      }
    } catch (e) {
      debugPrint('Error getNotifications: $e');
    }
    return {'items': <NotificationModel>[], 'unread_count': 0};
  }

  static Future<bool> markNotificationRead(int id) async {
    try {
      final token = await SessionService.getAccessToken();
      final headers = Map<String, String>.from(_headers);
      if (token != null && token.isNotEmpty) {
        headers['Authorization'] = 'Bearer $token';
      }
      final response = await http
          .post(Uri.parse('$baseUrl/notifications/$id/read'), headers: headers)
          .timeout(const Duration(seconds: 6));
      return response.statusCode == 200;
    } catch (e) {
      debugPrint('Error markNotificationRead: $e');
      return false;
    }
  }

  static Future<bool> markAllNotificationsRead() async {
    try {
      final token = await SessionService.getAccessToken();
      final headers = Map<String, String>.from(_headers);
      if (token != null && token.isNotEmpty) {
        headers['Authorization'] = 'Bearer $token';
      }
      final response = await http
          .post(Uri.parse('$baseUrl/notifications/read-all'), headers: headers)
          .timeout(const Duration(seconds: 6));
      return response.statusCode == 200;
    } catch (e) {
      debugPrint('Error markAllNotificationsRead: $e');
      return false;
    }
  }

  /// Submit book loan booking
  static Future<Map<String, dynamic>> submitBooking(Map<String, dynamic> data) async {
    try {
      final token = await SessionService.getAccessToken();
      final headers = Map<String, String>.from(_headers);
      if (token != null && token.isNotEmpty) {
        headers['Authorization'] = 'Bearer $token';
      }

      final response = await http.post(
        Uri.parse('$baseUrl/bookings'),
        headers: headers,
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

  /// Fetch user's own visit reservation history from backend
  static Future<List<VisitModel>> getMyVisits() async {
    try {
      final response = await _authorizedGet('/visits/my');
      if (response != null && response.statusCode == 200) {
        final body = jsonDecode(response.body);
        final List data = body['data'] ?? [];
        return data
            .whereType<Map<String, dynamic>>()
            .map((item) => VisitModel.fromJson(item))
            .toList();
      }
    } catch (e) {
      debugPrint('Error getMyVisits: $e');
    }
    return [];
  }

  /// Submit visit schedule (supports optional multipart visit_letter file)
  static Future<Map<String, dynamic>> submitVisit(
    Map<String, dynamic> data, {
    Uint8List? letterBytes,
    String? letterFilename,
  }) async {
    try {
      final token = await SessionService.getAccessToken();

      http.Response response;
      if (letterBytes != null && letterFilename != null && letterFilename.isNotEmpty) {
        final request = http.MultipartRequest('POST', Uri.parse('$baseUrl/visits'));
        if (token != null && token.isNotEmpty) {
          request.headers['Authorization'] = 'Bearer $token';
        }
        request.headers['Accept'] = 'application/json';
        data.forEach((key, value) {
          if (value != null) {
            request.fields[key] = value.toString();
          }
        });
        request.files.add(
          http.MultipartFile.fromBytes(
            'visit_letter',
            letterBytes,
            filename: letterFilename,
          ),
        );
        final streamed = await request.send().timeout(const Duration(seconds: 20));
        response = await http.Response.fromStream(streamed);
      } else {
        final headers = Map<String, String>.from(_headers);
        if (token != null && token.isNotEmpty) {
          headers['Authorization'] = 'Bearer $token';
        }
        response = await http.post(
          Uri.parse('$baseUrl/visits'),
          headers: headers,
          body: jsonEncode(data),
        ).timeout(const Duration(seconds: 10));
      }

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

  /// Submit Feedback Saran Saja (tanpa rating emote)
  static Future<Map<String, dynamic>> submitFeedback(String saran, {String? name, String? type}) async {
    return submitRating(0, name: name, type: type, saran: saran);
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
}
