import 'package:flutter/material.dart';

/// Helper breakpoints class for responsive design
class ResponsiveBreakpoints {
  static const double mobileMax = 650;
  static const double tabletMax = 1024;

  static bool isMobile(BuildContext context) =>
      MediaQuery.sizeOf(context).width < mobileMax;

  static bool isTablet(BuildContext context) {
    final w = MediaQuery.sizeOf(context).width;
    return w >= mobileMax && w < tabletMax;
  }

  static bool isDesktop(BuildContext context) =>
      MediaQuery.sizeOf(context).width >= tabletMax;

  static T value<T>(
    BuildContext context, {
    required T mobile,
    T? tablet,
    required T desktop,
  }) {
    if (isDesktop(context)) return desktop;
    if (isTablet(context)) return tablet ?? desktop;
    return mobile;
  }

  static int gridColumns(BuildContext context, {int mobile = 2, int tablet = 3, int desktop = 4}) {
    final w = MediaQuery.sizeOf(context).width;
    if (w < 480) return 1;
    if (w < mobileMax) return mobile;
    if (w < tabletMax) return tablet;
    return desktop;
  }
}

/// A centered max-width container with responsive horizontal padding
class ResponsiveContainer extends StatelessWidget {
  final Widget child;
  final double maxWidth;
  final EdgeInsetsGeometry? padding;

  const ResponsiveContainer({
    super.key,
    required this.child,
    this.maxWidth = 1200,
    this.padding,
  });

  @override
  Widget build(BuildContext context) {
    final isMobile = ResponsiveBreakpoints.isMobile(context);
    final defaultPadding = EdgeInsets.symmetric(
      horizontal: isMobile ? 16 : 24,
      vertical: isMobile ? 16 : 24,
    );

    return Center(
      child: ConstrainedBox(
        constraints: BoxConstraints(maxWidth: maxWidth),
        child: Padding(
          padding: padding ?? defaultPadding,
          child: child,
        ),
      ),
    );
  }
}

/// Reusable 2-Column Responsive Layout (Info card on left, Form card on right on desktop)
class TwoColumnResponsiveLayout extends StatelessWidget {
  final Widget infoWidget;
  final Widget formWidget;
  final double maxWidth;

  const TwoColumnResponsiveLayout({
    super.key,
    required this.infoWidget,
    required this.formWidget,
    this.maxWidth = 1200,
  });

  @override
  Widget build(BuildContext context) {
    final isDesktop = ResponsiveBreakpoints.isDesktop(context);

    return ResponsiveContainer(
      maxWidth: maxWidth,
      child: isDesktop
          ? Row(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                // Kolom Kiri: Info / Syarat (1/3)
                Expanded(
                  flex: 1,
                  child: infoWidget,
                ),
                const SizedBox(width: 24),
                // Kolom Kanan: Form (2/3)
                Expanded(
                  flex: 2,
                  child: formWidget,
                ),
              ],
            )
          : Column(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [
                infoWidget,
                const SizedBox(height: 20),
                formWidget,
              ],
            ),
    );
  }
}

/// Modern interactive card with web hover lift and pointer cursor
class HoverInteractiveCard extends StatefulWidget {
  final Widget child;
  final VoidCallback? onTap;
  final Color? backgroundColor;
  final Border? border;
  final BorderRadius? borderRadius;
  final EdgeInsetsGeometry? padding;

  const HoverInteractiveCard({
    super.key,
    required this.child,
    this.onTap,
    this.backgroundColor,
    this.border,
    this.borderRadius,
    this.padding,
  });

  @override
  State<HoverInteractiveCard> createState() => _HoverInteractiveCardState();
}

class _HoverInteractiveCardState extends State<HoverInteractiveCard> {
  bool _isHovered = false;

  @override
  Widget build(BuildContext context) {
    final radius = widget.borderRadius ?? BorderRadius.circular(16);

    return MouseRegion(
      cursor: widget.onTap != null ? SystemMouseCursors.click : SystemMouseCursors.basic,
      onEnter: (_) => setState(() => _isHovered = true),
      onExit: (_) => setState(() => _isHovered = false),
      child: GestureDetector(
        onTap: widget.onTap,
        child: AnimatedContainer(
          duration: const Duration(milliseconds: 200),
          curve: Curves.easeInOut,
          transform: Matrix4.translationValues(0, _isHovered ? -4 : 0, 0),
          padding: widget.padding ?? const EdgeInsets.all(16),
          decoration: BoxDecoration(
            color: widget.backgroundColor ?? Colors.white,
            borderRadius: radius,
            border: widget.border ?? Border.all(color: _isHovered ? const Color(0xFFBFA15F) : const Color(0xFFE5E7EB), width: _isHovered ? 1.5 : 1.0),
            boxShadow: [
              BoxShadow(
                color: _isHovered ? Colors.black.withValues(alpha: 0.12) : Colors.black.withValues(alpha: 0.04),
                blurRadius: _isHovered ? 16 : 6,
                offset: Offset(0, _isHovered ? 8 : 2),
              ),
            ],
          ),
          child: widget.child,
        ),
      ),
    );
  }
}
