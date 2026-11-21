import 'package:flutter/material.dart';
import 'package:google_fonts/google_fonts.dart';

class AppTheme {
  // Exact BPK Theme Colors from cms/resources/css/app.css
  static const Color gold = Color(0xFFBFA15F);             // --color-gold #bfa15f
  static const Color goldLight = Color(0x1FBFA15F);        // --color-gold-light rgba(191,161,95,0.12)
  static const Color goldHover = Color(0xFFF7F5E6);        // --color-gold-hover #f7f5e6
  static const Color orangeBorder = Color(0xFFE39342);     // --color-orange #e39342
  static const Color dark = Color(0xFF1A1A1A);             // --color-dark #1a1a1a
  static const Color darkSoft = Color(0xFF2D2D2D);         // --color-dark-soft #2d2d2d
  static const Color maroon = Color(0xFF800000);           // --color-maroon #800000 / #8B0000
  static const Color bodyStart = Color(0xFFFDFCF7);        // --color-body-start #fdfcf7
  static const Color bodyEnd = Color(0xFFF5F6F8);          // --color-body-end #f5f6f8
  static const Color redBrand = Color(0xFFDC2626);         // Red logo / alert
  static const Color successGreen = Color(0xFF10B981);     // Green success

  static ThemeData get lightTheme {
    return ThemeData(
      useMaterial3: true,
      colorScheme: ColorScheme.fromSeed(
        seedColor: gold,
        primary: dark,
        secondary: gold,
        tertiary: maroon,
        surface: Colors.white,
      ),
      scaffoldBackgroundColor: bodyStart,
      textTheme: GoogleFonts.interTextTheme().copyWith(
        displayLarge: GoogleFonts.inter(
          fontSize: 28,
          fontWeight: FontWeight.bold,
          color: dark,
        ),
        titleLarge: GoogleFonts.inter(
          fontSize: 20,
          fontWeight: FontWeight.bold,
          color: dark,
        ),
        titleMedium: GoogleFonts.inter(
          fontSize: 16,
          fontWeight: FontWeight.w600,
          color: dark,
        ),
        bodyLarge: GoogleFonts.inter(
          fontSize: 14,
          color: dark,
        ),
        bodyMedium: GoogleFonts.inter(
          fontSize: 13,
          color: Color(0xFF4B5563),
        ),
      ),
      appBarTheme: AppBarTheme(
        backgroundColor: Colors.white,
        foregroundColor: dark,
        elevation: 1,
        centerTitle: false,
        titleTextStyle: GoogleFonts.inter(
          fontSize: 16,
          fontWeight: FontWeight.bold,
          color: dark,
        ),
      ),
      cardTheme: CardThemeData(
        color: Colors.white,
        elevation: 2,
        shadowColor: Colors.black.withValues(alpha: 0.06),
        shape: RoundedRectangleBorder(
          borderRadius: BorderRadius.circular(16),
          side: const BorderSide(color: Color(0xFFE5E7EB)),
        ),
      ),
      inputDecorationTheme: InputDecorationTheme(
        filled: true,
        fillColor: Colors.white,
        contentPadding: const EdgeInsets.symmetric(horizontal: 16, vertical: 12),
        border: OutlineInputBorder(
          borderRadius: BorderRadius.circular(12),
          borderSide: const BorderSide(color: Color(0xFFD1D5DB)),
        ),
        enabledBorder: OutlineInputBorder(
          borderRadius: BorderRadius.circular(12),
          borderSide: const BorderSide(color: Color(0xFFD1D5DB)),
        ),
        focusedBorder: OutlineInputBorder(
          borderRadius: BorderRadius.circular(12),
          borderSide: const BorderSide(color: gold, width: 2),
        ),
        labelStyle: const TextStyle(color: Color(0xFF374151), fontWeight: FontWeight.w600),
        hintStyle: const TextStyle(color: Color(0xFF9CA3AF)),
      ),
      elevatedButtonTheme: ElevatedButtonThemeData(
        style: ElevatedButton.styleFrom(
          backgroundColor: dark,
          foregroundColor: Colors.white,
          elevation: 2,
          padding: const EdgeInsets.symmetric(horizontal: 20, vertical: 14),
          shape: RoundedRectangleBorder(
            borderRadius: BorderRadius.circular(12),
          ),
          textStyle: GoogleFonts.inter(
            fontSize: 14,
            fontWeight: FontWeight.bold,
          ),
        ),
      ),
    );
  }

  // Exact BPK Banner Gradient: Maroon to Dark to Gold
  static const LinearGradient bpkBannerGradient = LinearGradient(
    colors: [Color(0xFF1A1A1A), Color(0xFF800000), Color(0xFFBFA15F)],
    begin: Alignment.centerLeft,
    end: Alignment.centerRight,
  );

  static const LinearGradient maroonGradient = LinearGradient(
    colors: [Color(0xFF7F1D1D), Color(0xFF800000), Color(0xFFBFA15F)],
    begin: Alignment.topLeft,
    end: Alignment.bottomRight,
  );
}
