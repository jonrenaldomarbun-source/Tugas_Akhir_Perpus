import 'package:flutter/material.dart';
import 'package:google_fonts/google_fonts.dart';

class AppTheme {
  // Exact CMS Material 3 Palette (cms/web/static/js/core/tailwind.config.js)
  static const Color primary = Color(0xFF570000); // --primary: #570000
  static const Color primaryContainer = Color(0xFF800000); // --primary-container: #800000
  static const Color primaryFixed = Color(0xFFFFDAD4); // --primary-fixed: #ffdad4
  static const Color secondary = Color(0xFFB6190E); // --secondary: #b6190e
  static const Color secondaryContainer = Color(0xFFDA3525); // --secondary-container: #da3525
  static const Color tertiary = Color(0xFF735C00); // --tertiary: #735c00
  static const Color tertiaryContainer = Color(0xFFCBA72F); // --tertiary-container: #cba72f
  static const Color tertiaryFixed = Color(0xFFFFE088); // --tertiary-fixed: #ffe088
  static const Color tertiaryFixedDim = Color(0xFFE9C349); // --tertiary-fixed-dim: #e9c349

  static const Color surface = Color(0xFFFCF9F8); // --surface / --background: #fcf9f8
  static const Color surfaceLowest = Color(0xFFFFFFFF); // --surface-container-lowest: #ffffff
  static const Color surfaceLow = Color(0xFFF6F3F2); // --surface-container-low: #f6f3f2
  static const Color surfaceContainer = Color(0xFFF0EDED); // --surface-container: #f0eded
  static const Color surfaceHigh = Color(0xFFEAE7E7); // --surface-container-high: #eae7e7
  static const Color surfaceHighest = Color(0xFFE5E2E1); // --surface-container-highest: #e5e2e1

  static const Color onSurface = Color(0xFF1C1B1B); // --on-surface: #1c1b1b
  static const Color onSurfaceVariant = Color(0xFF5A413D); // --on-surface-variant: #5a413d
  static const Color outline = Color(0xFF8E706C); // --outline: #8e706c
  static const Color outlineVariant = Color(0xFFE2BFB9); // --outline-variant: #e2bfb9
  static const Color error = Color(0xFFBA1A1A); // --error: #ba1a1a
  static const Color errorContainer = Color(0xFFFFDAD6); // --error-container: #ffdad6

  // Backward-compatible semantic aliases mapped to CMS tokens
  static const Color gold = tertiaryContainer; // #cba72f
  static const Color goldLight = Color(0x1FCBA72F);
  static const Color goldHover = Color(0xFFFDF8E7);
  static const Color orangeBorder = tertiaryContainer;
  static const Color dark = onSurface; // #1c1b1b
  static const Color darkSoft = Color(0xFF313030); // --inverse-surface: #313030
  static const Color maroon = primaryContainer; // #800000
  static const Color bodyStart = surface; // #fcf9f8
  static const Color bodyEnd = surfaceLow; // #f6f3f2
  static const Color redBrand = secondary; // #b6190e
  static const Color successGreen = Color(0xFF059669);

  static TextStyle headlineSerif({
    double fontSize = 22,
    FontWeight fontWeight = FontWeight.bold,
    Color color = onSurface,
  }) {
    return GoogleFonts.sourceSerif4(
      fontSize: fontSize,
      fontWeight: fontWeight,
      color: color,
    );
  }

  static ThemeData get lightTheme {
    final baseTextTheme = GoogleFonts.plusJakartaSansTextTheme();

    return ThemeData(
      useMaterial3: true,
      colorScheme: const ColorScheme(
        brightness: Brightness.light,
        primary: primary,
        onPrimary: Colors.white,
        primaryContainer: primaryContainer,
        onPrimaryContainer: Colors.white,
        secondary: secondary,
        onSecondary: Colors.white,
        secondaryContainer: secondaryContainer,
        onSecondaryContainer: Colors.white,
        tertiary: tertiary,
        onTertiary: Colors.white,
        tertiaryContainer: tertiaryContainer,
        onTertiaryContainer: Color(0xFF4E3D00),
        error: error,
        onError: Colors.white,
        errorContainer: errorContainer,
        onErrorContainer: Color(0xFF93000A),
        surface: surface,
        onSurface: onSurface,
        onSurfaceVariant: onSurfaceVariant,
        outline: outline,
        outlineVariant: outlineVariant,
        surfaceContainerLowest: surfaceLowest,
        surfaceContainerLow: surfaceLow,
        surfaceContainer: surfaceContainer,
        surfaceContainerHigh: surfaceHigh,
        surfaceContainerHighest: surfaceHighest,
      ),
      scaffoldBackgroundColor: surface,
      textTheme: baseTextTheme.copyWith(
        displayLarge: GoogleFonts.sourceSerif4(
          fontSize: 28,
          fontWeight: FontWeight.bold,
          color: onSurface,
        ),
        titleLarge: GoogleFonts.plusJakartaSans(
          fontSize: 20,
          fontWeight: FontWeight.bold,
          color: onSurface,
        ),
        titleMedium: GoogleFonts.plusJakartaSans(
          fontSize: 16,
          fontWeight: FontWeight.w700,
          color: onSurface,
        ),
        bodyLarge: GoogleFonts.plusJakartaSans(
          fontSize: 14,
          color: onSurface,
        ),
        bodyMedium: GoogleFonts.plusJakartaSans(
          fontSize: 13,
          color: onSurfaceVariant,
        ),
      ),
      appBarTheme: AppBarTheme(
        backgroundColor: surfaceLowest,
        foregroundColor: onSurface,
        surfaceTintColor: Colors.transparent,
        elevation: 0,
        scrolledUnderElevation: 1,
        centerTitle: false,
        titleTextStyle: GoogleFonts.plusJakartaSans(
          fontSize: 16,
          fontWeight: FontWeight.bold,
          color: onSurface,
        ),
        iconTheme: const IconThemeData(color: primary),
      ),
      cardTheme: CardThemeData(
        color: surfaceLowest,
        elevation: 0,
        shadowColor: Colors.black.withValues(alpha: 0.04),
        shape: RoundedRectangleBorder(
          borderRadius: BorderRadius.circular(18),
          side: const BorderSide(color: surfaceHigh),
        ),
      ),
      inputDecorationTheme: InputDecorationTheme(
        filled: true,
        fillColor: surfaceLowest,
        contentPadding: const EdgeInsets.symmetric(horizontal: 16, vertical: 13),
        border: OutlineInputBorder(
          borderRadius: BorderRadius.circular(14),
          borderSide: const BorderSide(color: outlineVariant),
        ),
        enabledBorder: OutlineInputBorder(
          borderRadius: BorderRadius.circular(14),
          borderSide: const BorderSide(color: surfaceHighest),
        ),
        focusedBorder: OutlineInputBorder(
          borderRadius: BorderRadius.circular(14),
          borderSide: const BorderSide(color: primary, width: 1.8),
        ),
        labelStyle: const TextStyle(color: onSurfaceVariant, fontWeight: FontWeight.w600),
        hintStyle: TextStyle(color: outline.withValues(alpha: 0.75)),
      ),
      elevatedButtonTheme: ElevatedButtonThemeData(
        style: ElevatedButton.styleFrom(
          backgroundColor: primary,
          foregroundColor: Colors.white,
          elevation: 0,
          padding: const EdgeInsets.symmetric(horizontal: 20, vertical: 14),
          shape: RoundedRectangleBorder(
            borderRadius: BorderRadius.circular(14),
          ),
          textStyle: GoogleFonts.plusJakartaSans(
            fontSize: 14,
            fontWeight: FontWeight.bold,
          ),
        ),
      ),
      outlinedButtonTheme: OutlinedButtonThemeData(
        style: OutlinedButton.styleFrom(
          foregroundColor: primary,
          side: const BorderSide(color: outlineVariant),
          padding: const EdgeInsets.symmetric(horizontal: 18, vertical: 13),
          shape: RoundedRectangleBorder(
            borderRadius: BorderRadius.circular(14),
          ),
          textStyle: GoogleFonts.plusJakartaSans(
            fontSize: 14,
            fontWeight: FontWeight.w600,
          ),
        ),
      ),
      chipTheme: ChipThemeData(
        backgroundColor: surfaceLow,
        selectedColor: primary,
        labelStyle: GoogleFonts.plusJakartaSans(fontSize: 12, fontWeight: FontWeight.w600),
        shape: RoundedRectangleBorder(borderRadius: BorderRadius.circular(20)),
      ),
    );
  }

  // Exact CMS Institutional Gradient: Deep Maroon (#570000) -> Maroon (#800000)
  static const LinearGradient bpkBannerGradient = LinearGradient(
    colors: [Color(0xFF570000), Color(0xFF800000)],
    begin: Alignment.topLeft,
    end: Alignment.bottomRight,
  );

  static const LinearGradient maroonGradient = LinearGradient(
    colors: [Color(0xFF570000), Color(0xFF800000), Color(0xFFB6190E)],
    begin: Alignment.topLeft,
    end: Alignment.bottomRight,
  );

  static const LinearGradient goldAccentGradient = LinearGradient(
    colors: [Color(0xFF735C00), Color(0xFFCBA72F)],
    begin: Alignment.topLeft,
    end: Alignment.bottomRight,
  );
}
