import 'package:flutter/material.dart';
import 'package:url_launcher/url_launcher.dart';
import '../models/auth_user_model.dart';
import '../models/visitor_model.dart';
import '../services/api_service.dart';
import '../services/session_service.dart';
import '../theme/app_theme.dart';
import '../widgets/responsive_layout.dart';
import '../widgets/video_player_dialog.dart';

import 'auth_screen.dart';
import 'booking_buku_screen.dart';
import 'booking_saya_screen.dart';
import 'face_security_screen.dart';
import 'jadwal_kunjungan_screen.dart';
import 'katalog_koleksi_screen.dart';
import 'kunjungan_saya_screen.dart';
import 'survey_rating_screen.dart';

class HomeScreen extends StatefulWidget {
  const HomeScreen({super.key});

  @override
  State<HomeScreen> createState() => _HomeScreenState();
}

class _HomeScreenState extends State<HomeScreen> {
  VisitorModel? _visitor;
  AuthUserModel? _authUser;
  int _currentTab = 0;

  String get _displayName {
    if (_visitor != null && _visitor!.name.trim().isNotEmpty) return _visitor!.name;
    if (_authUser != null && _authUser!.name.trim().isNotEmpty) return _authUser!.name;
    return 'Pengunjung';
  }

  String get _displayType {
    if (_visitor != null && _visitor!.type.trim().isNotEmpty) return _visitor!.type;
    if (_authUser != null) return _authUser!.isInternal ? 'Internal' : 'Eksternal';
    return 'Eksternal';
  }

  String get _displayEmail {
    if (_visitor != null && _visitor!.email.trim().isNotEmpty) return _visitor!.email;
    if (_authUser != null && _authUser!.email.trim().isNotEmpty) return _authUser!.email;
    return '';
  }

  String get _initials {
    final parts = _displayName.trim().split(RegExp(r'\s+'));
    if (parts.isEmpty || parts.first.isEmpty) return 'P';
    if (parts.length == 1) return parts.first[0].toUpperCase();
    return '${parts.first[0]}${parts.last[0]}'.toUpperCase();
  }

  @override
  void initState() {
    super.initState();
    _loadVisitorSession();
  }

  Future<void> _loadVisitorSession() async {
    final v = await SessionService.getVisitorSession();
    final u = await SessionService.getAuthUser();
    if (!mounted) return;
    if (u == null) {
      Navigator.of(context).pushAndRemoveUntil(
        MaterialPageRoute(builder: (_) => const AuthScreen()),
        (route) => false,
      );
      return;
    }
    setState(() {
      _visitor = v;
      _authUser = u;
    });
  }

  @override
  Widget build(BuildContext context) {
    final isInternal = _displayType == 'Internal';

    return Scaffold(
      backgroundColor: AppTheme.surface,
      body: IndexedStack(
        index: _currentTab,
        children: [
          _buildHomeTab(isInternal),
          _buildActivityTab(isInternal),
          _buildAccountTab(isInternal),
        ],
      ),
      bottomNavigationBar: Container(
        decoration: const BoxDecoration(
          color: AppTheme.surfaceLowest,
          border: Border(top: BorderSide(color: AppTheme.surfaceHigh, width: 1)),
          boxShadow: [
            BoxShadow(
              color: Color(0x0D000000),
              blurRadius: 12,
              offset: Offset(0, -3),
            ),
          ],
        ),
        child: NavigationBar(
          height: 68,
          backgroundColor: AppTheme.surfaceLowest,
          surfaceTintColor: Colors.transparent,
          indicatorColor: AppTheme.primary.withValues(alpha: 0.12),
          selectedIndex: _currentTab,
          onDestinationSelected: (idx) => setState(() => _currentTab = idx),
          labelBehavior: NavigationDestinationLabelBehavior.alwaysShow,
          destinations: const [
            NavigationDestination(
              icon: Icon(Icons.home_outlined, color: AppTheme.onSurfaceVariant),
              selectedIcon: Icon(Icons.home_rounded, color: AppTheme.primary),
              label: 'Beranda',
            ),
            NavigationDestination(
              icon: Icon(Icons.receipt_long_outlined, color: AppTheme.onSurfaceVariant),
              selectedIcon: Icon(Icons.receipt_long_rounded, color: AppTheme.primary),
              label: 'Aktivitas',
            ),
            NavigationDestination(
              icon: Icon(Icons.person_outline_rounded, color: AppTheme.onSurfaceVariant),
              selectedIcon: Icon(Icons.person_rounded, color: AppTheme.primary),
              label: 'Akun',
            ),
          ],
        ),
      ),
    );
  }

  // ===========================================================================
  // TAB 0: BERANDA (GOJEK-STYLE MODERN SUPER APP LAYOUT)
  // ===========================================================================
  Widget _buildHomeTab(bool isInternal) {
    final isMobile = ResponsiveBreakpoints.isMobile(context);

    return CustomScrollView(
      slivers: [
        // Top Maroon Header + Floating Search Bar
        SliverToBoxAdapter(
          child: _buildGojekHeader(isMobile),
        ),

        // Main Content Body
        SliverToBoxAdapter(
          child: ResponsiveContainer(
            maxWidth: 1040,
            padding: EdgeInsets.symmetric(
              horizontal: isMobile ? 16 : 24,
              vertical: 16,
            ),
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                // 1. User Status / Membership Card (GoPay-style compact card)
                _buildUserStatusCard(isInternal, isMobile),
                const SizedBox(height: 22),

                // 2. Section Title: Layanan Perpustakaan
                Row(
                  mainAxisAlignment: MainAxisAlignment.spaceBetween,
                  children: [
                    Text(
                      'Layanan Perpustakaan',
                      style: TextStyle(
                        fontSize: isMobile ? 16 : 18,
                        fontWeight: FontWeight.w800,
                        color: AppTheme.onSurface,
                      ),
                    ),
                    Container(
                      padding: const EdgeInsets.symmetric(horizontal: 10, vertical: 4),
                      decoration: BoxDecoration(
                        color: AppTheme.tertiaryContainer.withValues(alpha: 0.16),
                        borderRadius: BorderRadius.circular(20),
                      ),
                      child: Text(
                        isInternal ? 'Akses Penuh Internal' : 'Akses Pengunjung',
                        style: const TextStyle(
                          fontSize: 11,
                          fontWeight: FontWeight.w700,
                          color: AppTheme.tertiary,
                        ),
                      ),
                    ),
                  ],
                ),
                const SizedBox(height: 14),

                // 3. Gojek-style Quick Action Icon Grid (4 columns on mobile)
                _buildQuickActionGrid(isInternal),
                const SizedBox(height: 26),

                // 4. Info & Highlight Carousel / Cards
                Text(
                  'Jelajahi & Informasi',
                  style: TextStyle(
                    fontSize: isMobile ? 16 : 18,
                    fontWeight: FontWeight.w800,
                    color: AppTheme.onSurface,
                  ),
                ),
                const SizedBox(height: 12),
                _buildHighlightSection(isMobile),
                const SizedBox(height: 24),

                // 5. Compact BPK Lampung Info Card
                _buildCompactLocationCard(),
                const SizedBox(height: 12),
              ],
            ),
          ),
        ),
      ],
    );
  }

  Widget _buildGojekHeader(bool isMobile) {
    return Stack(
      clipBehavior: Clip.none,
      children: [
        // Maroon Curved Top Background
        Container(
          width: double.infinity,
          padding: EdgeInsets.only(
            bottom: 36,
            top: MediaQuery.paddingOf(context).top + 12,
          ),
          decoration: const BoxDecoration(
            gradient: AppTheme.bpkBannerGradient,
            borderRadius: BorderRadius.vertical(bottom: Radius.circular(26)),
          ),
          child: ResponsiveContainer(
            maxWidth: 1040,
            padding: EdgeInsets.symmetric(horizontal: isMobile ? 16 : 24, vertical: 4),
            child: Row(
              children: [
                // BPK Logo inside clean white badge
                Container(
                  width: 40,
                  height: 40,
                  padding: const EdgeInsets.all(5),
                  decoration: BoxDecoration(
                    color: Colors.white,
                    borderRadius: BorderRadius.circular(12),
                    boxShadow: const [
                      BoxShadow(color: Colors.black26, blurRadius: 6, offset: Offset(0, 2)),
                    ],
                  ),
                  child: Image.asset(
                    'assets/images/bpk.png',
                    fit: BoxFit.contain,
                    errorBuilder: (context, error, stackTrace) =>
                        const Icon(Icons.account_balance, color: AppTheme.primary, size: 22),
                  ),
                ),
                const SizedBox(width: 12),
                Expanded(
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      Row(
                        children: [
                          Text(
                            'LION',
                            style: AppTheme.headlineSerif(
                              fontSize: isMobile ? 18 : 20,
                              fontWeight: FontWeight.bold,
                              color: AppTheme.tertiaryFixed,
                            ),
                          ),
                          const SizedBox(width: 6),
                          Text(
                            'Perpustakaan',
                            style: TextStyle(
                              color: Colors.white,
                              fontSize: isMobile ? 15 : 17,
                              fontWeight: FontWeight.w700,
                            ),
                          ),
                        ],
                      ),
                      const Text(
                        'BPK RI Perwakilan Provinsi Lampung',
                        style: TextStyle(
                          color: Colors.white70,
                          fontSize: 11,
                          fontWeight: FontWeight.w500,
                        ),
                        overflow: TextOverflow.ellipsis,
                      ),
                    ],
                  ),
                ),
                // Quick Exit / Rating Pill
                InkWell(
                  onTap: _openSurveyRating,
                  borderRadius: BorderRadius.circular(20),
                  child: Container(
                    padding: const EdgeInsets.symmetric(horizontal: 12, vertical: 7),
                    decoration: BoxDecoration(
                      color: Colors.white.withValues(alpha: 0.14),
                      borderRadius: BorderRadius.circular(20),
                      border: Border.all(color: Colors.white24),
                    ),
                    child: const Row(
                      mainAxisSize: MainAxisSize.min,
                      children: [
                        Icon(Icons.star_rounded, color: AppTheme.tertiaryFixed, size: 16),
                        SizedBox(width: 4),
                        Text(
                          'Rating',
                          style: TextStyle(
                            color: Colors.white,
                            fontSize: 11.5,
                            fontWeight: FontWeight.w700,
                          ),
                        ),
                      ],
                    ),
                  ),
                ),
              ],
            ),
          ),
        ),

        // Floating Gojek-style Search Bar overlapping bottom of header
        Positioned(
          left: 0,
          right: 0,
          bottom: -22,
          child: ResponsiveContainer(
            maxWidth: 1040,
            padding: EdgeInsets.symmetric(horizontal: isMobile ? 16 : 24),
            child: Material(
              color: AppTheme.surfaceLowest,
              elevation: 4,
              shadowColor: Colors.black.withValues(alpha: 0.08),
              borderRadius: BorderRadius.circular(16),
              child: InkWell(
                onTap: () {
                  Navigator.push(
                    context,
                    MaterialPageRoute(builder: (_) => const KatalogKoleksiScreen()),
                  );
                },
                borderRadius: BorderRadius.circular(16),
                child: Container(
                  height: 48,
                  padding: const EdgeInsets.symmetric(horizontal: 14),
                  decoration: BoxDecoration(
                    borderRadius: BorderRadius.circular(16),
                    border: Border.all(color: AppTheme.surfaceHigh),
                  ),
                  child: Row(
                    children: [
                      const Icon(Icons.search_rounded, color: AppTheme.primary, size: 22),
                      const SizedBox(width: 10),
                      const Expanded(
                        child: Text(
                          'Cari koleksi buku fisik atau dokumen PDF...',
                          style: TextStyle(
                            color: AppTheme.onSurfaceVariant,
                            fontSize: 13,
                            fontWeight: FontWeight.w500,
                          ),
                          overflow: TextOverflow.ellipsis,
                        ),
                      ),
                      Container(
                        padding: const EdgeInsets.symmetric(horizontal: 8, vertical: 4),
                        decoration: BoxDecoration(
                          color: AppTheme.surfaceLow,
                          borderRadius: BorderRadius.circular(8),
                        ),
                        child: const Text(
                          'Katalog',
                          style: TextStyle(
                            color: AppTheme.primary,
                            fontSize: 11,
                            fontWeight: FontWeight.w700,
                          ),
                        ),
                      ),
                    ],
                  ),
                ),
              ),
            ),
          ),
        ),
      ],
    );
  }

  Widget _buildUserStatusCard(bool isInternal, bool isMobile) {
    return Container(
      margin: const EdgeInsets.only(top: 18),
      padding: EdgeInsets.all(isMobile ? 14 : 18),
      decoration: BoxDecoration(
        color: AppTheme.surfaceLowest,
        borderRadius: BorderRadius.circular(18),
        border: Border.all(color: AppTheme.surfaceHigh),
        boxShadow: const [
          BoxShadow(
            color: Color(0x0A000000),
            blurRadius: 10,
            offset: Offset(0, 3),
          ),
        ],
      ),
      child: Row(
        children: [
          // Avatar
          Container(
            width: 44,
            height: 44,
            decoration: BoxDecoration(
              gradient: AppTheme.bpkBannerGradient,
              borderRadius: BorderRadius.circular(14),
            ),
            child: Center(
              child: Text(
                _initials,
                style: const TextStyle(
                  color: Colors.white,
                  fontWeight: FontWeight.w800,
                  fontSize: 16,
                ),
              ),
            ),
          ),
          const SizedBox(width: 12),
          // Name & Status
          Expanded(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Text(
                  'Halo, $_displayName',
                  style: const TextStyle(
                    fontSize: 14.5,
                    fontWeight: FontWeight.w800,
                    color: AppTheme.onSurface,
                  ),
                  maxLines: 1,
                  overflow: TextOverflow.ellipsis,
                ),
                const SizedBox(height: 3),
                Row(
                  children: [
                    Container(
                      width: 7,
                      height: 7,
                      decoration: const BoxDecoration(
                        color: AppTheme.successGreen,
                        shape: BoxShape.circle,
                      ),
                    ),
                    const SizedBox(width: 6),
                    Flexible(
                      child: Text(
                        '$_displayType • Kehadiran Aktif',
                        style: const TextStyle(
                          fontSize: 11.5,
                          color: AppTheme.onSurfaceVariant,
                          fontWeight: FontWeight.w600,
                        ),
                        overflow: TextOverflow.ellipsis,
                      ),
                    ),
                  ],
                ),
              ],
            ),
          ),
          const SizedBox(width: 8),
          // Quick Checkout / Rating pill
          ElevatedButton.icon(
            onPressed: _openSurveyRating,
            icon: const Icon(Icons.logout_rounded, size: 15),
            label: const Text('Selesai'),
            style: ElevatedButton.styleFrom(
              backgroundColor: AppTheme.primary,
              foregroundColor: Colors.white,
              padding: const EdgeInsets.symmetric(horizontal: 12, vertical: 9),
              minimumSize: Size.zero,
              tapTargetSize: MaterialTapTargetSize.shrinkWrap,
              shape: RoundedRectangleBorder(borderRadius: BorderRadius.circular(12)),
              textStyle: const TextStyle(fontSize: 12, fontWeight: FontWeight.w700),
            ),
          ),
        ],
      ),
    );
  }

  Widget _buildQuickActionGrid(bool isInternal) {
    final items = <_QuickMenuAction>[
      _QuickMenuAction(
        label: 'Daftar\nKoleksi',
        icon: Icons.auto_stories_rounded,
        iconColor: AppTheme.primary,
        bgColor: const Color(0xFFFFECEA),
        onTap: () => Navigator.push(
          context,
          MaterialPageRoute(builder: (_) => const KatalogKoleksiScreen()),
        ),
      ),
      if (isInternal)
        _QuickMenuAction(
          label: 'Booking\nBuku',
          icon: Icons.menu_book_rounded,
          iconColor: const Color(0xFF735C00),
          bgColor: const Color(0xFFFFF4D6),
          onTap: () => Navigator.push(
            context,
            MaterialPageRoute(builder: (_) => const BookingBukuScreen()),
          ),
        ),
      if (isInternal)
        _QuickMenuAction(
          label: 'Booking\nSaya',
          icon: Icons.bookmarks_rounded,
          iconColor: AppTheme.secondary,
          bgColor: const Color(0xFFFDE8E6),
          onTap: () => Navigator.push(
            context,
            MaterialPageRoute(builder: (_) => const BookingSayaScreen()),
          ),
        ),
      _QuickMenuAction(
        label: 'Jadwal\nKunjungan',
        icon: Icons.event_available_rounded,
        iconColor: const Color(0xFF047857),
        bgColor: const Color(0xFFD1FAE5),
        onTap: () => Navigator.push(
          context,
          MaterialPageRoute(builder: (_) => const JadwalKunjunganScreen()),
        ),
      ),
      _QuickMenuAction(
        label: 'Kunjungan\nSaya',
        icon: Icons.fact_check_rounded,
        iconColor: const Color(0xFF0369A1),
        bgColor: const Color(0xFFE0F2FE),
        onTap: () => Navigator.push(
          context,
          MaterialPageRoute(builder: (_) => const KunjunganSayaScreen()),
        ),
      ),
      _QuickMenuAction(
        label: 'Perpus\nPusat',
        icon: Icons.account_balance_rounded,
        iconColor: AppTheme.primaryContainer,
        bgColor: const Color(0xFFFCE7E7),
        onTap: () {
          ApiService.trackCardClick('perpus_pusat');
          _launchExternalUrl('https://perpustakaan.bpk.go.id/index.php?menu=dl&action=taxonomy&node=353');
        },
      ),
      _QuickMenuAction(
        label: 'E-Klipping\nBerita',
        icon: Icons.newspaper_rounded,
        iconColor: const Color(0xFFB45309),
        bgColor: const Color(0xFFFEF3C7),
        onTap: () {
          ApiService.trackCardClick('eklipping');
          _launchExternalUrl('https://perpustakaan.bpk.go.id/taxonomy/353');
        },
      ),
      _QuickMenuAction(
        label: 'Video\nProfil',
        icon: Icons.ondemand_video_rounded,
        iconColor: AppTheme.secondary,
        bgColor: const Color(0xFFFFE4E6),
        onTap: () {
          ApiService.trackCardClick('video_profil');
          VideoPlayerDialog.show(context);
        },
      ),
    ];

    return Container(
      padding: const EdgeInsets.symmetric(horizontal: 10, vertical: 16),
      decoration: BoxDecoration(
        color: AppTheme.surfaceLowest,
        borderRadius: BorderRadius.circular(20),
        border: Border.all(color: AppTheme.surfaceHigh),
      ),
      child: LayoutBuilder(
        builder: (context, constraints) {
          final width = constraints.maxWidth;
          final cols = width < 600
              ? 4
              : width < 900
                  ? 5
                  : 6;

          return GridView.builder(
            shrinkWrap: true,
            physics: const NeverScrollableScrollPhysics(),
            gridDelegate: SliverGridDelegateWithFixedCrossAxisCount(
              crossAxisCount: cols,
              mainAxisSpacing: 14,
              crossAxisSpacing: 8,
              childAspectRatio: 0.85,
            ),
            itemCount: items.length,
            itemBuilder: (ctx, idx) => _buildGojekIconTile(items[idx]),
          );
        },
      ),
    );
  }

  Widget _buildGojekIconTile(_QuickMenuAction item) {
    return InkWell(
      onTap: item.onTap,
      borderRadius: BorderRadius.circular(16),
      child: Column(
        mainAxisAlignment: MainAxisAlignment.center,
        children: [
          Container(
            width: 52,
            height: 52,
            decoration: BoxDecoration(
              color: item.bgColor,
              borderRadius: BorderRadius.circular(16),
              border: Border.all(
                color: item.iconColor.withValues(alpha: 0.14),
                width: 1,
              ),
            ),
            child: Icon(item.icon, color: item.iconColor, size: 26),
          ),
          const SizedBox(height: 7),
          Text(
            item.label,
            textAlign: TextAlign.center,
            maxLines: 2,
            overflow: TextOverflow.ellipsis,
            style: const TextStyle(
              fontSize: 11.5,
              fontWeight: FontWeight.w600,
              color: AppTheme.onSurface,
              height: 1.2,
            ),
          ),
        ],
      ),
    );
  }

  Widget _buildHighlightSection(bool isMobile) {
    final cards = [
      _HighlightBanner(
        title: 'Katalog Buku & PDF Digital',
        subtitle: 'Telusuri koleksi buku fisik & dokumen digital resmi BPK RI.',
        badge: 'KOLEKSI',
        gradient: AppTheme.bpkBannerGradient,
        textColor: Colors.white,
        badgeColor: AppTheme.tertiaryFixed,
        badgeTextColor: AppTheme.onSurface,
        icon: Icons.menu_book_rounded,
        onTap: () => Navigator.push(
          context,
          MaterialPageRoute(builder: (_) => const KatalogKoleksiScreen()),
        ),
      ),
      _HighlightBanner(
        title: 'Video Profil Perpustakaan',
        subtitle: 'Kenali fasilitas & layanan Ruang Baca BPK Perwakilan Lampung.',
        badge: 'VIDEO',
        gradient: AppTheme.goldAccentGradient,
        textColor: Colors.white,
        badgeColor: Colors.white,
        badgeTextColor: AppTheme.tertiary,
        icon: Icons.play_circle_fill_rounded,
        onTap: () {
          ApiService.trackCardClick('video_profil');
          VideoPlayerDialog.show(context);
        },
      ),
      _HighlightBanner(
        title: 'Reservasi Ruang Baca',
        subtitle: 'Ajukan jadwal kunjungan fisik agar lebih nyaman & teratur.',
        badge: 'KUNJUNGAN',
        gradient: const LinearGradient(
          colors: [Color(0xFF313030), Color(0xFF5A413D)],
          begin: Alignment.topLeft,
          end: Alignment.bottomRight,
        ),
        textColor: Colors.white,
        badgeColor: AppTheme.tertiaryFixed,
        badgeTextColor: AppTheme.onSurface,
        icon: Icons.calendar_month_rounded,
        onTap: () => Navigator.push(
          context,
          MaterialPageRoute(builder: (_) => const JadwalKunjunganScreen()),
        ),
      ),
    ];

    if (isMobile) {
      return SizedBox(
        height: 146,
        child: ListView.separated(
          scrollDirection: Axis.horizontal,
          itemCount: cards.length,
          separatorBuilder: (_, __) => const SizedBox(width: 12),
          itemBuilder: (ctx, idx) => SizedBox(
            width: 276,
            child: _buildHighlightCard(cards[idx]),
          ),
        ),
      );
    }

    return Row(
      children: [
        for (int i = 0; i < cards.length; i++) ...[
          Expanded(child: SizedBox(height: 150, child: _buildHighlightCard(cards[i]))),
          if (i < cards.length - 1) const SizedBox(width: 14),
        ],
      ],
    );
  }

  Widget _buildHighlightCard(_HighlightBanner banner) {
    return Material(
      color: Colors.transparent,
      borderRadius: BorderRadius.circular(20),
      child: InkWell(
        onTap: banner.onTap,
        borderRadius: BorderRadius.circular(20),
        child: Container(
          padding: const EdgeInsets.all(16),
          decoration: BoxDecoration(
            gradient: banner.gradient,
            borderRadius: BorderRadius.circular(20),
            boxShadow: const [
              BoxShadow(color: Color(0x14000000), blurRadius: 8, offset: Offset(0, 3)),
            ],
          ),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            mainAxisAlignment: MainAxisAlignment.spaceBetween,
            children: [
              Row(
                mainAxisAlignment: MainAxisAlignment.spaceBetween,
                children: [
                  Container(
                    padding: const EdgeInsets.symmetric(horizontal: 8, vertical: 3),
                    decoration: BoxDecoration(
                      color: banner.badgeColor,
                      borderRadius: BorderRadius.circular(8),
                    ),
                    child: Text(
                      banner.badge,
                      style: TextStyle(
                        fontSize: 10,
                        fontWeight: FontWeight.w800,
                        color: banner.badgeTextColor,
                        letterSpacing: 0.6,
                      ),
                    ),
                  ),
                  Icon(banner.icon, color: Colors.white.withValues(alpha: 0.85), size: 22),
                ],
              ),
              Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Text(
                    banner.title,
                    style: TextStyle(
                      color: banner.textColor,
                      fontSize: 14.5,
                      fontWeight: FontWeight.w800,
                    ),
                    maxLines: 1,
                    overflow: TextOverflow.ellipsis,
                  ),
                  const SizedBox(height: 3),
                  Text(
                    banner.subtitle,
                    style: TextStyle(
                      color: banner.textColor.withValues(alpha: 0.85),
                      fontSize: 11.5,
                      height: 1.3,
                    ),
                    maxLines: 2,
                    overflow: TextOverflow.ellipsis,
                  ),
                ],
              ),
            ],
          ),
        ),
      ),
    );
  }

  Widget _buildCompactLocationCard() {
    return Container(
      padding: const EdgeInsets.all(16),
      decoration: BoxDecoration(
        color: AppTheme.surfaceLow,
        borderRadius: BorderRadius.circular(18),
        border: Border.all(color: AppTheme.surfaceHigh),
      ),
      child: Row(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Container(
            width: 40,
            height: 40,
            decoration: BoxDecoration(
              color: AppTheme.primary.withValues(alpha: 0.1),
              borderRadius: BorderRadius.circular(12),
            ),
            child: const Icon(Icons.location_on_rounded, color: AppTheme.primary, size: 20),
          ),
          const SizedBox(width: 12),
          Expanded(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                const Text(
                  'BPK RI Perwakilan Provinsi Lampung',
                  style: TextStyle(
                    fontSize: 13,
                    fontWeight: FontWeight.w800,
                    color: AppTheme.onSurface,
                  ),
                ),
                const SizedBox(height: 3),
                const Text(
                  'Jl. Pangeran Emir M. Noor No. 11 B, Sumur Putri, Teluk Betung Utara, Bandar Lampung',
                  style: TextStyle(fontSize: 11.5, color: AppTheme.onSurfaceVariant, height: 1.35),
                ),
                const SizedBox(height: 8),
                Wrap(
                  spacing: 8,
                  runSpacing: 6,
                  children: [
                    _buildMiniContactChip(
                      icon: Icons.chat_rounded,
                      label: 'Hotline WA',
                      onTap: () => _launchExternalUrl('https://wa.me/6281369694488'),
                    ),
                    _buildMiniContactChip(
                      icon: Icons.language_rounded,
                      label: 'lampung.bpk.go.id',
                      onTap: () => _launchExternalUrl('https://lampung.bpk.go.id'),
                    ),
                  ],
                ),
              ],
            ),
          ),
        ],
      ),
    );
  }

  Widget _buildMiniContactChip({
    required IconData icon,
    required String label,
    required VoidCallback onTap,
  }) {
    return InkWell(
      onTap: onTap,
      borderRadius: BorderRadius.circular(20),
      child: Container(
        padding: const EdgeInsets.symmetric(horizontal: 10, vertical: 5),
        decoration: BoxDecoration(
          color: AppTheme.surfaceLowest,
          borderRadius: BorderRadius.circular(20),
          border: Border.all(color: AppTheme.outlineVariant),
        ),
        child: Row(
          mainAxisSize: MainAxisSize.min,
          children: [
            Icon(icon, size: 13, color: AppTheme.primary),
            const SizedBox(width: 5),
            Text(
              label,
              style: const TextStyle(
                fontSize: 11,
                fontWeight: FontWeight.w700,
                color: AppTheme.primary,
              ),
            ),
          ],
        ),
      ),
    );
  }

  // ===========================================================================
  // TAB 1: AKTIVITAS (BOOKING SAYA & KUNJUNGAN SAYA)
  // ===========================================================================
  Widget _buildActivityTab(bool isInternal) {
    return SafeArea(
      child: ResponsiveContainer(
        maxWidth: 800,
        padding: const EdgeInsets.all(18),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Text(
              'Aktivitas Saya',
              style: AppTheme.headlineSerif(fontSize: 24, color: AppTheme.primary),
            ),
            const SizedBox(height: 4),
            const Text(
              'Pantau status peminjaman buku dan reservasi jadwal kunjungan ruang baca.',
              style: TextStyle(fontSize: 13, color: AppTheme.onSurfaceVariant),
            ),
            const SizedBox(height: 20),
            if (isInternal) ...[
              _buildActivityActionCard(
                title: 'Booking Saya',
                subtitle: 'Lihat status pengajuan, catatan pustakawan, dan batas pengembalian buku.',
                icon: Icons.bookmarks_rounded,
                accentColor: AppTheme.primary,
                onTap: () => Navigator.push(
                  context,
                  MaterialPageRoute(builder: (_) => const BookingSayaScreen()),
                ),
              ),
              const SizedBox(height: 12),
              _buildActivityActionCard(
                title: 'Ajukan Booking Buku Baru',
                subtitle: 'Pesan buku fisik secara mandiri (maksimal 3 buku, 21 hari).',
                icon: Icons.menu_book_rounded,
                accentColor: AppTheme.tertiary,
                onTap: () => Navigator.push(
                  context,
                  MaterialPageRoute(builder: (_) => const BookingBukuScreen()),
                ),
              ),
              const SizedBox(height: 12),
            ],
            _buildActivityActionCard(
              title: 'Kunjungan Saya',
              subtitle: 'Cek riwayat pengajuan kunjungan & status persetujuan admin.',
              icon: Icons.fact_check_rounded,
              accentColor: const Color(0xFF0369A1),
              onTap: () => Navigator.push(
                context,
                MaterialPageRoute(builder: (_) => const KunjunganSayaScreen()),
              ),
            ),
            const SizedBox(height: 12),
            _buildActivityActionCard(
              title: 'Buat Jadwal Kunjungan',
              subtitle: 'Reservasi slot waktu kunjungan ruang baca Perpustakaan BPK Lampung.',
              icon: Icons.event_available_rounded,
              accentColor: AppTheme.successGreen,
              onTap: () => Navigator.push(
                context,
                MaterialPageRoute(builder: (_) => const JadwalKunjunganScreen()),
              ),
            ),
          ],
        ),
      ),
    );
  }

  Widget _buildActivityActionCard({
    required String title,
    required String subtitle,
    required IconData icon,
    required Color accentColor,
    required VoidCallback onTap,
  }) {
    return Material(
      color: AppTheme.surfaceLowest,
      borderRadius: BorderRadius.circular(18),
      child: InkWell(
        onTap: onTap,
        borderRadius: BorderRadius.circular(18),
        child: Container(
          padding: const EdgeInsets.all(16),
          decoration: BoxDecoration(
            borderRadius: BorderRadius.circular(18),
            border: Border.all(color: AppTheme.surfaceHigh),
          ),
          child: Row(
            children: [
              Container(
                width: 48,
                height: 48,
                decoration: BoxDecoration(
                  color: accentColor.withValues(alpha: 0.12),
                  borderRadius: BorderRadius.circular(14),
                ),
                child: Icon(icon, color: accentColor, size: 24),
              ),
              const SizedBox(width: 14),
              Expanded(
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Text(
                      title,
                      style: const TextStyle(
                        fontSize: 15,
                        fontWeight: FontWeight.w800,
                        color: AppTheme.onSurface,
                      ),
                    ),
                    const SizedBox(height: 3),
                    Text(
                      subtitle,
                      style: const TextStyle(
                        fontSize: 12,
                        color: AppTheme.onSurfaceVariant,
                        height: 1.35,
                      ),
                    ),
                  ],
                ),
              ),
              const SizedBox(width: 8),
              const Icon(Icons.chevron_right_rounded, color: AppTheme.outline),
            ],
          ),
        ),
      ),
    );
  }

  // ===========================================================================
  // TAB 2: AKUN & PENGATURAN
  // ===========================================================================
  Widget _buildAccountTab(bool isInternal) {
    return SafeArea(
      child: SingleChildScrollView(
        child: ResponsiveContainer(
          maxWidth: 800,
          padding: const EdgeInsets.all(18),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Text(
                'Akun & Layanan',
                style: AppTheme.headlineSerif(fontSize: 24, color: AppTheme.primary),
              ),
              const SizedBox(height: 16),

              // Profile Card
              Container(
                padding: const EdgeInsets.all(18),
                decoration: BoxDecoration(
                  gradient: AppTheme.bpkBannerGradient,
                  borderRadius: BorderRadius.circular(20),
                ),
                child: Row(
                  children: [
                    Container(
                      width: 54,
                      height: 54,
                      decoration: BoxDecoration(
                        color: Colors.white.withValues(alpha: 0.18),
                        borderRadius: BorderRadius.circular(16),
                      ),
                      child: Center(
                        child: Text(
                          _initials,
                          style: const TextStyle(
                            color: Colors.white,
                            fontSize: 20,
                            fontWeight: FontWeight.w800,
                          ),
                        ),
                      ),
                    ),
                    const SizedBox(width: 14),
                    Expanded(
                      child: Column(
                        crossAxisAlignment: CrossAxisAlignment.start,
                        children: [
                          Text(
                            _displayName,
                            style: const TextStyle(
                              color: Colors.white,
                              fontSize: 16,
                              fontWeight: FontWeight.w800,
                            ),
                            maxLines: 1,
                            overflow: TextOverflow.ellipsis,
                          ),
                          if (_displayEmail.isNotEmpty) ...[
                            const SizedBox(height: 2),
                            Text(
                              _displayEmail,
                              style: const TextStyle(color: Colors.white70, fontSize: 12),
                              maxLines: 1,
                              overflow: TextOverflow.ellipsis,
                            ),
                          ],
                          const SizedBox(height: 6),
                          Container(
                            padding: const EdgeInsets.symmetric(horizontal: 10, vertical: 3),
                            decoration: BoxDecoration(
                              color: AppTheme.tertiaryFixed,
                              borderRadius: BorderRadius.circular(20),
                            ),
                            child: Text(
                              'Pengguna $_displayType',
                              style: const TextStyle(
                                color: AppTheme.onSurface,
                                fontSize: 11,
                                fontWeight: FontWeight.w800,
                              ),
                            ),
                          ),
                        ],
                      ),
                    ),
                  ],
                ),
              ),
              const SizedBox(height: 20),

              // Menu List
              Container(
                decoration: BoxDecoration(
                  color: AppTheme.surfaceLowest,
                  borderRadius: BorderRadius.circular(18),
                  border: Border.all(color: AppTheme.surfaceHigh),
                ),
                child: Column(
                  children: [
                    if (isInternal) ...[
                      _buildAccountTile(
                        icon: Icons.face_retouching_natural_rounded,
                        title: 'Keamanan Wajah',
                        subtitle: 'Atur login pengenalan wajah internal BPK',
                        onTap: () => Navigator.push(
                          context,
                          MaterialPageRoute(builder: (_) => const FaceSecurityScreen()),
                        ),
                      ),
                      const Divider(height: 1, color: AppTheme.surfaceHigh),
                    ],
                    _buildAccountTile(
                      icon: Icons.ondemand_video_rounded,
                      title: 'Video Profil Perpustakaan',
                      subtitle: 'Tonton video resmi Perpustakaan BPK Lampung',
                      onTap: () {
                        ApiService.trackCardClick('video_profil');
                        VideoPlayerDialog.show(context);
                      },
                    ),
                    const Divider(height: 1, color: AppTheme.surfaceHigh),
                    _buildAccountTile(
                      icon: Icons.phone_in_talk_rounded,
                      title: 'Hotline WhatsApp',
                      subtitle: '0813-6969-4488 (Layanan Informasi)',
                      onTap: () => _launchExternalUrl('https://wa.me/6281369694488'),
                    ),
                    const Divider(height: 1, color: AppTheme.surfaceHigh),
                    _buildAccountTile(
                      icon: Icons.email_outlined,
                      title: 'Email Resmi',
                      subtitle: 'humastu.lampung@bpk.go.id',
                      onTap: () => _launchExternalUrl('mailto:humastu.lampung@bpk.go.id'),
                    ),
                  ],
                ),
              ),
              const SizedBox(height: 18),

              // Logout / Rating CTA
              SizedBox(
                width: double.infinity,
                child: ElevatedButton.icon(
                  onPressed: _openSurveyRating,
                  icon: const Icon(Icons.star_rounded, color: AppTheme.tertiaryFixed),
                  label: const Text('Selesai, Beri Rating & Keluar'),
                  style: ElevatedButton.styleFrom(
                    backgroundColor: AppTheme.primary,
                    foregroundColor: Colors.white,
                    padding: const EdgeInsets.symmetric(vertical: 15),
                    shape: RoundedRectangleBorder(borderRadius: BorderRadius.circular(14)),
                  ),
                ),
              ),
              const SizedBox(height: 20),
              const Center(
                child: Text(
                  '© 2026 BPK Perwakilan Provinsi Lampung • LION Portal',
                  textAlign: TextAlign.center,
                  style: TextStyle(fontSize: 11, color: AppTheme.outline),
                ),
              ),
            ],
          ),
        ),
      ),
    );
  }

  Widget _buildAccountTile({
    required IconData icon,
    required String title,
    required String subtitle,
    required VoidCallback onTap,
  }) {
    return ListTile(
      onTap: onTap,
      contentPadding: const EdgeInsets.symmetric(horizontal: 16, vertical: 4),
      leading: Container(
        width: 40,
        height: 40,
        decoration: BoxDecoration(
          color: AppTheme.surfaceLow,
          borderRadius: BorderRadius.circular(12),
        ),
        child: Icon(icon, color: AppTheme.primary, size: 20),
      ),
      title: Text(
        title,
        style: const TextStyle(fontSize: 14, fontWeight: FontWeight.w700, color: AppTheme.onSurface),
      ),
      subtitle: Text(
        subtitle,
        style: const TextStyle(fontSize: 11.5, color: AppTheme.onSurfaceVariant),
      ),
      trailing: const Icon(Icons.chevron_right_rounded, color: AppTheme.outline),
    );
  }

  void _openSurveyRating() {
    Navigator.push(
      context,
      MaterialPageRoute(
        builder: (_) => SurveyRatingScreen(onResetSession: _loadVisitorSession),
      ),
    );
  }

  Future<void> _launchExternalUrl(String url) async {
    final uri = Uri.parse(url);
    try {
      final launched = await launchUrl(
        uri,
        mode: LaunchMode.externalApplication,
      );
      if (!launched) {
        await launchUrl(uri, mode: LaunchMode.platformDefault);
      }
    } catch (e) {
      debugPrint('Error launching URL: $e');
      if (mounted) {
        ScaffoldMessenger.of(context).showSnackBar(
          SnackBar(
            content: Text('Tidak dapat membuka tautan: $url'),
            backgroundColor: AppTheme.error,
          ),
        );
      }
    }
  }
}

class _QuickMenuAction {
  final String label;
  final IconData icon;
  final Color iconColor;
  final Color bgColor;
  final VoidCallback onTap;

  const _QuickMenuAction({
    required this.label,
    required this.icon,
    required this.iconColor,
    required this.bgColor,
    required this.onTap,
  });
}

class _HighlightBanner {
  final String title;
  final String subtitle;
  final String badge;
  final LinearGradient gradient;
  final Color textColor;
  final Color badgeColor;
  final Color badgeTextColor;
  final IconData icon;
  final VoidCallback onTap;

  const _HighlightBanner({
    required this.title,
    required this.subtitle,
    required this.badge,
    required this.gradient,
    required this.textColor,
    required this.badgeColor,
    required this.badgeTextColor,
    required this.icon,
    required this.onTap,
  });
}
