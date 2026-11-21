import 'dart:convert';
import 'package:shared_preferences/shared_preferences.dart';
import '../models/visitor_model.dart';

class SessionService {
  static const String _keyVisitor = 'lion_visitor_session';

  static Future<void> saveVisitorSession(VisitorModel visitor) async {
    final prefs = await SharedPreferences.getInstance();
    final jsonString = jsonEncode(visitor.toJson());
    await prefs.setString(_keyVisitor, jsonString);
  }

  static Future<VisitorModel?> getVisitorSession() async {
    final prefs = await SharedPreferences.getInstance();
    final jsonString = prefs.getString(_keyVisitor);
    if (jsonString == null || jsonString.isEmpty) {
      return null;
    }
    try {
      final Map<String, dynamic> jsonMap = jsonDecode(jsonString);
      return VisitorModel.fromJson(jsonMap);
    } catch (_) {
      return null;
    }
  }

  static Future<void> clearVisitorSession() async {
    final prefs = await SharedPreferences.getInstance();
    await prefs.remove(_keyVisitor);
  }
}
