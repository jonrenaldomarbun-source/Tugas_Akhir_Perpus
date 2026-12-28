import 'dart:convert';
import 'package:shared_preferences/shared_preferences.dart';
import '../models/auth_user_model.dart';
import '../models/booking_model.dart';
import '../models/visitor_model.dart';

class SessionService {
  static const String _keyVisitor = 'lion_visitor_session';
  static const String _keyAccessToken = 'lion_access_token';
  static const String _keyRefreshToken = 'lion_refresh_token';
  static const String _keyAuthUser = 'lion_auth_user';

  static Future<void> saveVisitorSession(VisitorModel visitor) async {
    final prefs = await SharedPreferences.getInstance();
    final jsonString = jsonEncode(visitor.toJson());
    await prefs.setString(_keyVisitor, jsonString);
  }

  static Future<VisitorModel?> getVisitorSession() async {
    final prefs = await SharedPreferences.getInstance();
    final jsonString = prefs.getString(_keyVisitor);
    if (jsonString != null && jsonString.isNotEmpty) {
      try {
        final Map<String, dynamic> jsonMap = jsonDecode(jsonString);
        final v = VisitorModel.fromJson(jsonMap);
        if (v.name.isNotEmpty) return v;
      } catch (_) {}
    }
    // Fallback dari sesi akun terautentikasi agar nama pengunjung tidak pernah null
    final authUser = await getAuthUser();
    if (authUser != null) {
      return _visitorFromAuthUser(authUser);
    }
    return null;
  }

  static VisitorModel _visitorFromAuthUser(AuthUserModel user) {
    return VisitorModel(
      hasCheckedIn: true,
      type: user.isInternal ? 'Internal' : 'Eksternal',
      name: user.name,
      email: user.email,
      nip: user.isInternal && user.nipKtp.isNotEmpty ? user.nipKtp : null,
      unitKerja: user.unitKerja.isNotEmpty ? user.unitKerja : null,
      instansi: user.institution.isNotEmpty ? user.institution : null,
      telepon: user.whatsapp.isNotEmpty ? user.whatsapp : null,
    );
  }

  static Future<void> clearVisitorSession() async {
    final prefs = await SharedPreferences.getInstance();
    await prefs.remove(_keyVisitor);
  }

  // =============================================
  // Sesi Autentikasi JWT (Internal & Eksternal)
  // =============================================

  static Future<void> saveAuthSession({
    required String accessToken,
    required String refreshToken,
    required AuthUserModel user,
  }) async {
    final prefs = await SharedPreferences.getInstance();
    await prefs.setString(_keyAccessToken, accessToken);
    await prefs.setString(_keyRefreshToken, refreshToken);
    await prefs.setString(_keyAuthUser, jsonEncode(user.toJson()));
    await prefs.setString(_keyVisitor, jsonEncode(_visitorFromAuthUser(user).toJson()));
  }

  static Future<String?> getAccessToken() async {
    final prefs = await SharedPreferences.getInstance();
    return prefs.getString(_keyAccessToken);
  }

  static Future<String?> getRefreshToken() async {
    final prefs = await SharedPreferences.getInstance();
    return prefs.getString(_keyRefreshToken);
  }

  static Future<AuthUserModel?> getAuthUser() async {
    final prefs = await SharedPreferences.getInstance();
    final raw = prefs.getString(_keyAuthUser);
    if (raw == null || raw.isEmpty) return null;
    try {
      return AuthUserModel.fromJson(jsonDecode(raw) as Map<String, dynamic>);
    } catch (_) {
      return null;
    }
  }

  static Future<void> clearAuthSession() async {
    final prefs = await SharedPreferences.getInstance();
    await prefs.remove(_keyAccessToken);
    await prefs.remove(_keyRefreshToken);
    await prefs.remove(_keyAuthUser);
    await prefs.remove(_keyVisitor);
  }

  // =============================================
  // Cache Lokal Riwayat Booking per Pengguna
  // =============================================

  static String _bookingCacheKey(String userKey) {
    final normalized = userKey.trim().toLowerCase();
    return 'lion_cached_bookings_${normalized.isEmpty ? 'default' : normalized}';
  }

  static Future<void> saveCachedBookings(
    String userKey,
    List<BookingModel> bookings,
  ) async {
    final prefs = await SharedPreferences.getInstance();
    final encoded = jsonEncode(bookings.map((b) => b.toJson()).toList());
    await prefs.setString(_bookingCacheKey(userKey), encoded);
  }

  static Future<List<BookingModel>> getCachedBookings(String userKey) async {
    final prefs = await SharedPreferences.getInstance();
    final raw = prefs.getString(_bookingCacheKey(userKey));
    if (raw == null || raw.isEmpty) return [];
    try {
      final decoded = jsonDecode(raw);
      if (decoded is List) {
        return decoded
            .whereType<Map<String, dynamic>>()
            .map((item) => BookingModel.fromJson(item))
            .toList();
      }
    } catch (_) {}
    return [];
  }
}
