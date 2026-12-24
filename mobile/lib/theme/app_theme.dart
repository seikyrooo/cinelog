import 'package:flutter/material.dart';
import 'package:google_fonts/google_fonts.dart';

// Same values as the web app's CSS variables (app/assets/css/main.css).
class AppColors {
  static const Color bgPrimary = Color(0xFF0E1015);
  static const Color bgSurface = Color(0xFF191D24);
  static const Color bgCard = Color(0xFF14171D);
  static const Color bgElevated = Color(0xFF20252D);
  static const Color bgGlass = Color(0xF20E1015);

  static const Color accent = Color(0xFFF0A93B);
  static const Color accentHover = Color(0xFFF7BD5E);
  static const Color accentInk = Color(0xFF1A1306);
  static const Color accentSubtle = Color(0x1FF0A93B);
  static const Color accentBorder = Color(0x73F0A93B);

  static const Color starGold = accent;
  static const Color starGoldSubtle = accentSubtle;

  static const Color successGreen = Color(0xFF7FBF8E);
  static const Color successGreenSubtle = Color(0x247FBF8E);

  static const Color infoBlue = Color(0xFF8FB3D9);
  static const Color infoBlueSubtle = Color(0x248FB3D9);

  static const Color danger = Color(0xFFE8835A);
  static const Color dangerSubtle = Color(0x1FE8835A);

  static const Color textPrimary = Color(0xFFF4EFE6);
  static const Color textSecondary = Color(0xFFAAA59B);
  static const Color textMuted = Color(0xFF78746C);

  static const Color borderSubtle = Color(0x14F4EFE6);
  static const Color borderLight = Color(0x29F4EFE6);
}

// Headings use Bricolage Grotesque, body text Plus Jakarta Sans, as on the web.
TextStyle headingFont({Color? color, double? fontSize, FontWeight? fontWeight, double? letterSpacing, double? height}) {
  return GoogleFonts.bricolageGrotesque(
    color: color,
    fontSize: fontSize,
    fontWeight: fontWeight,
    letterSpacing: letterSpacing,
    height: height,
  );
}

class AppTheme {
  static ThemeData get darkTheme {
    return ThemeData(
      useMaterial3: true,
      brightness: Brightness.dark,
      scaffoldBackgroundColor: AppColors.bgPrimary,
      primaryColor: AppColors.accent,
      colorScheme: const ColorScheme.dark(
        primary: AppColors.accent,
        secondary: AppColors.accent,
        surface: AppColors.bgSurface,
        surfaceContainerHighest: AppColors.bgCard,
        error: AppColors.danger,
        onPrimary: AppColors.accentInk,
        onSecondary: AppColors.accentInk,
        onSurface: AppColors.textPrimary,
      ),
      appBarTheme: AppBarTheme(
        backgroundColor: AppColors.bgPrimary,
        elevation: 0,
        scrolledUnderElevation: 0,
        centerTitle: false,
        titleTextStyle: headingFont(
          color: AppColors.textPrimary,
          fontSize: 22,
          fontWeight: FontWeight.w700,
          letterSpacing: -0.4,
        ),
        iconTheme: const IconThemeData(color: AppColors.textPrimary),
      ),
      textTheme: GoogleFonts.plusJakartaSansTextTheme(
        ThemeData.dark().textTheme,
      ).apply(
        bodyColor: AppColors.textPrimary,
        displayColor: AppColors.textPrimary,
      ),
      cardTheme: CardThemeData(
        color: AppColors.bgCard,
        elevation: 0,
        shape: RoundedRectangleBorder(
          borderRadius: BorderRadius.circular(12),
          side: const BorderSide(color: AppColors.borderSubtle, width: 1),
        ),
      ),
      inputDecorationTheme: InputDecorationTheme(
        filled: true,
        fillColor: AppColors.bgSurface,
        hintStyle: const TextStyle(color: AppColors.textMuted, fontSize: 13),
        labelStyle: const TextStyle(color: AppColors.textSecondary, fontSize: 13),
        contentPadding: const EdgeInsets.symmetric(horizontal: 16, vertical: 14),
        border: OutlineInputBorder(
          borderRadius: BorderRadius.circular(10),
          borderSide: const BorderSide(color: AppColors.borderSubtle),
        ),
        enabledBorder: OutlineInputBorder(
          borderRadius: BorderRadius.circular(10),
          borderSide: const BorderSide(color: AppColors.borderSubtle),
        ),
        focusedBorder: OutlineInputBorder(
          borderRadius: BorderRadius.circular(10),
          borderSide: const BorderSide(color: AppColors.accent, width: 1.5),
        ),
        errorBorder: OutlineInputBorder(
          borderRadius: BorderRadius.circular(10),
          borderSide: const BorderSide(color: AppColors.danger),
        ),
      ),
      elevatedButtonTheme: ElevatedButtonThemeData(
        style: ElevatedButton.styleFrom(
          backgroundColor: AppColors.accent,
          foregroundColor: AppColors.accentInk,
          elevation: 0,
          shape: RoundedRectangleBorder(borderRadius: BorderRadius.circular(8)),
          textStyle: GoogleFonts.plusJakartaSans(
            fontWeight: FontWeight.w700,
            fontSize: 14,
          ),
          padding: const EdgeInsets.symmetric(horizontal: 18, vertical: 12),
        ),
      ),
      progressIndicatorTheme: const ProgressIndicatorThemeData(color: AppColors.accent),
      snackBarTheme: SnackBarThemeData(
        backgroundColor: AppColors.bgElevated,
        contentTextStyle: GoogleFonts.plusJakartaSans(
          color: AppColors.textPrimary,
          fontWeight: FontWeight.w600,
          fontSize: 13,
        ),
        shape: RoundedRectangleBorder(
          borderRadius: BorderRadius.circular(8),
          side: const BorderSide(color: AppColors.borderLight),
        ),
        behavior: SnackBarBehavior.floating,
      ),
    );
  }
}
