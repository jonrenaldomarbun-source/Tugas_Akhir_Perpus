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
import 'daftar_hadir_screen.dart';
import 'booking_buku_screen.dart';
import 'jadwal_kunjungan_screen.dart';
import 'katalog_koleksi_screen.dart';
import 'survey_rating_screen.dart';

class HomeScreen extends StatefulWidget {
  const HomeScreen({super.key});

  @override
  State<HomeScreen> createState() => _HomeScreenState();
}

class _HomeScreenState extends State<HomeScreen> {
  VisitorModel? _visitor;
  AuthUserModel? _authUser;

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
      Navigator.of(context).pushReplacement(
        MaterialPageRoute(builder: (_) => const AuthScreen()),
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
    final isDesktop = ResponsiveBreakpoints.isDesktop(context);
    final isMobile = ResponsiveBreakpoints.isMobile(context);

    return Scaffold(
      backgroundColor: AppTheme.bodyStart,
      appBar: PreferredSize(
        preferredSize: const Size.fromHeight(74),
        child: Container(
          decoration: const BoxDecoration(
            color: Colors.white,
            border: Border(
              bottom: BorderSide(color: AppTheme.orangeBorder, width: 3),
            ),
            boxShadow: [
              BoxShadow(
                color: Colors.black12,
                blurRadius: 4,
                offset: Offset(0, 2),
              ),
            ],
          ),
          child: SafeArea(
            child: ResponsiveContainer(
              padding: const EdgeInsets.symmetric(horizontal: 14, vertical: 8),
              child: Row(
                children: [
                  // BPK Official Emblem/Logo
                  Container(
                    width: isMobile ? 38 : 44,
                    height: isMobile ? 38 : 44,
                    decoration: BoxDecoration(
                      color: Colors.white,
                      borderRadius: BorderRadius.circular(10),
                      border: Border.all(color: AppTheme.gold.withValues(alpha: 0.5), width: 1.5),
                      boxShadow: const [
                        BoxShadow(color: Colors.black12, blurRadius: 4, offset: Offset(0, 1)),
                      ],
                    ),
                    padding: const EdgeInsets.all(3.5),
                    child: Image.asset(
                      'assets/images/bpk.png',
                      fit: BoxFit.contain,
                      errorBuilder: (context, error, stackTrace) =>
                          Icon(Icons.account_balance, color: AppTheme.gold, size: isMobile ? 22 : 26),
                    ),
                  ),
                  const SizedBox(width: 10),
                  Expanded(
                    child: Column(
                      crossAxisAlignment: CrossAxisAlignment.start,
                      mainAxisAlignment: MainAxisAlignment.center,
                      children: [
                        FittedBox(
                          fit: BoxFit.scaleDown,
                          alignment: Alignment.centerLeft,
                          child: Text(
                            'BADAN PEMERIKSA KEUANGAN',
                            style: TextStyle(
                              color: AppTheme.dark,
                              fontSize: isMobile ? 12 : 14,
                              fontWeight: FontWeight.w900,
                              letterSpacing: 0.5,
                            ),
                          ),
                        ),
                        FittedBox(
                          fit: BoxFit.scaleDown,
                          alignment: Alignment.centerLeft,
                          child: Text(
                            'PERWAKILAN PROVINSI LAMPUNG',
                            style: TextStyle(
                              color: const Color(0xFF6B7280),
                              fontSize: isMobile ? 9 : 11,
                              fontWeight: FontWeight.w600,
                              letterSpacing: 0.5,
                            ),
                          ),
                        ),
                      ],
                    ),
                  ),
                  if (isDesktop)
                    Container(
                      padding: const EdgeInsets.symmetric(horizontal: 14, vertical: 6),
                      decoration: BoxDecoration(
                        color: const Color(0xFFECFDF5),
                        border: Border.all(color: const Color(0xFFA7F3D0)),
                        borderRadius: BorderRadius.circular(20),
                      ),
                      child: Row(
                        children: [
                          const Icon(Icons.check_circle, color: Color(0xFF059669), size: 16),
                          const SizedBox(width: 6),
                          Text(
                            '$_displayName ($_displayType)',
                            style: const TextStyle(
                              color: Color(0xFF065F46),
                              fontSize: 12,
                              fontWeight: FontWeight.bold,
                            ),
                          ),
                        ],
                      ),
                    ),
                ],
              ),
            ),
          ),
        ),
      ),
      body: SingleChildScrollView(
        child: Column(
          children: [
            // Gold Sub-Header Ribbon
            Container(
              width: double.infinity,
              padding: const EdgeInsets.symmetric(vertical: 6),
              color: AppTheme.gold,
              child: const FittedBox(
                fit: BoxFit.scaleDown,
                child: Padding(
                  padding: EdgeInsets.symmetric(horizontal: 8),
                  child: Text(
                    'PERWAKILAN PROVINSI LAMPUNG',
                    textAlign: TextAlign.center,
                    style: TextStyle(
                      color: Colors.white,
                      fontSize: 11,
                      fontWeight: FontWeight.bold,
                      letterSpacing: 2.0,
                    ),
                  ),
                ),
              ),
            ),

            // Hero Branding Section
            Padding(
              padding: EdgeInsets.only(
                top: isMobile ? 20 : 32,
                bottom: isMobile ? 14 : 20,
                left: 16,
                right: 16,
              ),
              child: Column(
                children: [
                  FittedBox(
                    fit: BoxFit.scaleDown,
                    child: RichText(
                      textAlign: TextAlign.center,
                      text: TextSpan(
                        style: TextStyle(
                          fontSize: isMobile ? 32 : 46,
                          fontWeight: FontWeight.bold,
                          fontFamily: 'Inter',
                        ),
                        children: const [
                          TextSpan(text: 'LI', style: TextStyle(color: AppTheme.redBrand, fontWeight: FontWeight.w900)),
                          TextSpan(text: 'brary ', style: TextStyle(color: AppTheme.dark)),
                          TextSpan(text: 'O', style: TextStyle(color: AppTheme.redBrand, fontWeight: FontWeight.w900)),
                          TextSpan(text: 'n ', style: TextStyle(color: AppTheme.dark)),
                          TextSpan(text: 'ha', style: TextStyle(color: AppTheme.dark)),
                          TextSpan(text: 'N', style: TextStyle(color: AppTheme.redBrand, fontWeight: FontWeight.w900)),
                          TextSpan(text: 'd', style: TextStyle(color: AppTheme.dark)),
                        ],
                      ),
                    ),
                  ),
                  const SizedBox(height: 6),
                  Text(
                    'Perpustakaan Semakin Dekat Dalam Genggaman.',
                    textAlign: TextAlign.center,
                    style: TextStyle(
                      color: const Color(0xFF6B7280),
                      fontSize: isMobile ? 13 : 17,
                      fontWeight: FontWeight.w500,
                    ),
                  ),
                ],
              ),
            ),

            // Main Body Content (Langsung tampilkan dashboard layanan setelah login)
            ResponsiveContainer(
              maxWidth: 1200,
              padding: EdgeInsets.symmetric(
                horizontal: isMobile ? 12 : 24,
                vertical: 8,
              ),
              child: _buildCheckedInView(),
            ),

            // Footer
            _buildFooter(),
          ],
        ),
      ),
    );
  }

  /// Condition 1: Belum Check-In (Harap Isi Daftar Hadir)
  Widget _buildCheckInRequiredView() {
    final isMobile = ResponsiveBreakpoints.isMobile(context);

    return Container(
      margin: const EdgeInsets.only(bottom: 24),
      padding: EdgeInsets.all(isMobile ? 18 : 32),
      decoration: BoxDecoration(
        gradient: AppTheme.maroonGradient,
        borderRadius: BorderRadius.circular(24),
        border: Border.all(color: AppTheme.gold.withValues(alpha: 0.3), width: 1.5),
        boxShadow: [
          BoxShadow(
            color: AppTheme.maroon.withValues(alpha: 0.35),
            blurRadius: 20,
            offset: const Offset(0, 8),
          ),
        ],
      ),
      child: Column(
        children: [
          // Step 1 Badge
          Container(
            padding: const EdgeInsets.symmetric(horizontal: 14, vertical: 5),
            decoration: BoxDecoration(
              color: Colors.white.withValues(alpha: 0.2),
              borderRadius: BorderRadius.circular(20),
            ),
            child: const FittedBox(
              fit: BoxFit.scaleDown,
              child: Row(
                mainAxisSize: MainAxisSize.min,
                children: [
                  Icon(Icons.lock, color: Color(0xFFFDE68A), size: 14),
                  SizedBox(width: 6),
                  Text(
                    'LANGKAH PERTAMA KUNJUNGAN',
                    style: TextStyle(
                      color: Color(0xFFFDE68A),
                      fontSize: 11,
                      fontWeight: FontWeight.w900,
                      letterSpacing: 1.0,
                    ),
                  ),
                ],
              ),
            ),
          ),
          const SizedBox(height: 14),
          Text(
            'Silakan Isi Daftar Hadir Pengunjung',
            textAlign: TextAlign.center,
            style: TextStyle(
              color: Colors.white,
              fontSize: isMobile ? 20 : 28,
              fontWeight: FontWeight.bold,
              letterSpacing: 0.5,
            ),
          ),
          const SizedBox(height: 10),
          ConstrainedBox(
            constraints: const BoxConstraints(maxWidth: 680),
            child: const Text(
              'Sesuai petunjuk pelayanan Perpustakaan BPK Perwakilan Provinsi Lampung, harap isi daftar hadir di bawah ini untuk membuka akses ke seluruh layanan perpustakaan.',
              textAlign: TextAlign.center,
              style: TextStyle(
                color: Color(0xFFF3F4F6),
                fontSize: 12,
                height: 1.4,
              ),
            ),
          ),
          const SizedBox(height: 24),

          // Two Choice Cards: Internal ONLY vs Eksternal ONLY
          ConstrainedBox(
            constraints: const BoxConstraints(maxWidth: 680),
            child: isMobile
                ? Column(
                    children: [
                      _buildCheckInChoiceCard(
                        type: 'Internal',
                        icon: Icons.business,
                        iconBg: AppTheme.dark,
                        iconColor: AppTheme.gold,
                        title: 'Internal BPK',
                        subtitle: 'Pegawai BPK Perwakilan Provinsi Lampung.',
                        btnText: 'Isi Hadir Internal',
                        btnColor: AppTheme.dark,
                        onTap: () => _openDaftarHadirModal('Internal'),
                      ),
                      const SizedBox(height: 14),
                      _buildCheckInChoiceCard(
                        type: 'Eksternal',
                        icon: Icons.groups,
                        iconBg: AppTheme.maroon,
                        iconColor: Colors.white,
                        title: 'Eksternal / Tamu',
                        subtitle: 'Pengunjung dari luar instansi BPK.',
                        btnText: 'Isi Hadir Eksternal',
                        btnColor: AppTheme.maroon,
                        onTap: () => _openDaftarHadirModal('Eksternal'),
                      ),
                    ],
                  )
                : Row(
                    children: [
                      Expanded(
                        child: _buildCheckInChoiceCard(
                          type: 'Internal',
                          icon: Icons.business,
                          iconBg: AppTheme.dark,
                          iconColor: AppTheme.gold,
                          title: 'Internal BPK',
                          subtitle: 'Pegawai BPK Perwakilan Provinsi Lampung.',
                          btnText: 'Isi Hadir Internal',
                          btnColor: AppTheme.dark,
                          onTap: () => _openDaftarHadirModal('Internal'),
                        ),
                      ),
                      const SizedBox(width: 20),
                      Expanded(
                        child: _buildCheckInChoiceCard(
                          type: 'Eksternal',
                          icon: Icons.groups,
                          iconBg: AppTheme.maroon,
                          iconColor: Colors.white,
                          title: 'Eksternal / Tamu',
                          subtitle: 'Pengunjung dari luar instansi BPK.',
                          btnText: 'Isi Hadir Eksternal',
                          btnColor: AppTheme.maroon,
                          onTap: () => _openDaftarHadirModal('Eksternal'),
                        ),
                      ),
                    ],
                  ),
          ),
        ],
      ),
    );
  }

  Widget _buildCheckInChoiceCard({
    required String type,
    required IconData icon,
    required Color iconBg,
    required Color iconColor,
    required String title,
    required String subtitle,
    required String btnText,
    required Color btnColor,
    required VoidCallback onTap,
  }) {
    return HoverInteractiveCard(
      onTap: onTap,
      padding: const EdgeInsets.all(16),
      borderRadius: BorderRadius.circular(20),
      child: Column(
        children: [
          Container(
            width: 50,
            height: 50,
            decoration: BoxDecoration(
              color: iconBg,
              shape: BoxShape.circle,
              boxShadow: const [BoxShadow(color: Colors.black12, blurRadius: 6, offset: Offset(0, 3))],
            ),
            child: Icon(icon, color: iconColor, size: 24),
          ),
          const SizedBox(height: 12),
          Text(
            title,
            style: const TextStyle(fontWeight: FontWeight.w900, fontSize: 15, color: AppTheme.dark),
          ),
          const SizedBox(height: 4),
          Text(
            subtitle,
            textAlign: TextAlign.center,
            style: const TextStyle(fontSize: 11, color: Color(0xFF6B7280)),
          ),
          const SizedBox(height: 14),
          Container(
            width: double.infinity,
            padding: const EdgeInsets.symmetric(vertical: 9, horizontal: 8),
            decoration: BoxDecoration(
              color: btnColor,
              borderRadius: BorderRadius.circular(12),
            ),
            child: FittedBox(
              fit: BoxFit.scaleDown,
              child: Row(
                mainAxisAlignment: MainAxisAlignment.center,
                children: [
                  const Icon(Icons.edit_note, color: Colors.white, size: 16),
                  const SizedBox(width: 6),
                  Text(
                    btnText,
                    style: const TextStyle(color: Colors.white, fontSize: 12, fontWeight: FontWeight.bold),
                  ),
                ],
              ),
            ),
          ),
        ],
      ),
    );
  }

  /// Condition 2: Sudah Check-In (Akses Menu Terbuka)
  Widget _buildCheckedInView() {
    final isInternal = _displayType == 'Internal';
    final isMobile = ResponsiveBreakpoints.isMobile(context);
    final columns = ResponsiveBreakpoints.gridColumns(context, mobile: 2, tablet: 3, desktop: 4);

    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        // Welcome Banner matching CMS
        Container(
          padding: EdgeInsets.all(isMobile ? 16 : 24),
          decoration: BoxDecoration(
            gradient: AppTheme.bpkBannerGradient,
            borderRadius: BorderRadius.circular(22),
            border: Border.all(color: AppTheme.gold.withValues(alpha: 0.3), width: 1.5),
            boxShadow: const [
              BoxShadow(color: Colors.black12, blurRadius: 10, offset: Offset(0, 4)),
            ],
          ),
          child: isMobile
              ? Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Row(
                      children: [
                        Container(
                          width: 44,
                          height: 44,
                          decoration: BoxDecoration(
                            color: Colors.white.withValues(alpha: 0.15),
                            borderRadius: BorderRadius.circular(12),
                            border: Border.all(color: Colors.white24),
                          ),
                          child: const Icon(Icons.how_to_reg, color: Color(0xFFFDE68A), size: 24),
                        ),
                        const SizedBox(width: 10),
                        Expanded(
                          child: Column(
                            crossAxisAlignment: CrossAxisAlignment.start,
                            children: [
                              const Text(
                                'DAFTAR HADIR TERVERIFIKASI',
                                style: TextStyle(
                                  color: Color(0xFFFDE68A),
                                  fontSize: 10,
                                  fontWeight: FontWeight.w900,
                                  letterSpacing: 1.0,
                                ),
                              ),
                              Text(
                                'Selamat Datang, $_displayName!',
                                style: const TextStyle(color: Colors.white, fontSize: 15, fontWeight: FontWeight.bold),
                                overflow: TextOverflow.ellipsis,
                              ),
                              Text(
                                'Kategori: $_displayType • Akses aktif',
                                style: const TextStyle(color: Colors.white70, fontSize: 11),
                              ),
                            ],
                          ),
                        ),
                      ],
                    ),
                    const SizedBox(height: 14),
                    SizedBox(
                      width: double.infinity,
                      child: ElevatedButton.icon(
                        onPressed: () {
                          Navigator.push(
                            context,
                            MaterialPageRoute(
                              builder: (_) => SurveyRatingScreen(onResetSession: _loadVisitorSession),
                            ),
                          );
                        },
                        icon: const Icon(Icons.star, color: Color(0xFFFDE68A), size: 16),
                        label: const FittedBox(
                          fit: BoxFit.scaleDown,
                          child: Text('Selesai & Keluar (Rating)', style: TextStyle(fontSize: 12, fontWeight: FontWeight.bold)),
                        ),
                        style: ElevatedButton.styleFrom(
                          backgroundColor: AppTheme.redBrand,
                          foregroundColor: Colors.white,
                          padding: const EdgeInsets.symmetric(vertical: 10),
                        ),
                      ),
                    ),
                  ],
                )
              : Row(
                  children: [
                    Container(
                      width: 54,
                      height: 54,
                      decoration: BoxDecoration(
                        color: Colors.white.withValues(alpha: 0.15),
                        borderRadius: BorderRadius.circular(16),
                        border: Border.all(color: Colors.white24),
                      ),
                      child: const Icon(Icons.how_to_reg, color: Color(0xFFFDE68A), size: 30),
                    ),
                    const SizedBox(width: 16),
                    Expanded(
                      child: Column(
                        crossAxisAlignment: CrossAxisAlignment.start,
                        children: [
                          const Text(
                            'DAFTAR HADIR TERVERIFIKASI',
                            style: TextStyle(
                              color: Color(0xFFFDE68A),
                              fontSize: 11,
                              fontWeight: FontWeight.w900,
                              letterSpacing: 1.2,
                            ),
                          ),
                          const SizedBox(height: 2),
                          Text(
                            'Selamat Datang, $_displayName!',
                            style: const TextStyle(color: Colors.white, fontSize: 20, fontWeight: FontWeight.bold),
                          ),
                          const SizedBox(height: 2),
                          Text(
                            'Kategori: $_displayType • Anda sekarang dapat mengakses seluruh menu layanan di bawah ini.',
                            style: const TextStyle(color: Colors.white70, fontSize: 13),
                          ),
                        ],
                      ),
                    ),
                    const SizedBox(width: 16),
                    ElevatedButton.icon(
                      onPressed: () {
                        Navigator.push(
                          context,
                          MaterialPageRoute(
                            builder: (_) => SurveyRatingScreen(onResetSession: _loadVisitorSession),
                          ),
                        );
                      },
                      icon: const Icon(Icons.star, color: Color(0xFFFDE68A), size: 18),
                      label: const Text('Selesai & Keluar (Rating)', style: TextStyle(fontSize: 13, fontWeight: FontWeight.bold)),
                      style: ElevatedButton.styleFrom(
                        backgroundColor: AppTheme.redBrand,
                        foregroundColor: Colors.white,
                        padding: const EdgeInsets.symmetric(horizontal: 20, vertical: 14),
                      ),
                    ),
                  ],
                ),
        ),
        const SizedBox(height: 24),

        // Section Title
        Row(
          children: [
            Container(
              width: 4,
              height: 18,
              decoration: BoxDecoration(
                color: AppTheme.gold,
                borderRadius: BorderRadius.circular(2),
              ),
            ),
            const SizedBox(width: 8),
            const Icon(Icons.grid_view, color: AppTheme.gold, size: 20),
            const SizedBox(width: 8),
            const Expanded(
              child: Text(
                'Layanan & Informasi Utama',
                style: TextStyle(fontSize: 17, fontWeight: FontWeight.bold, color: AppTheme.dark),
                overflow: TextOverflow.ellipsis,
              ),
            ),
          ],
        ),
        const SizedBox(height: 14),

        // Service Grid with dynamic columns (Mobile: 2, Tablet: 3, Desktop: 4)
        LayoutBuilder(
          builder: (context, constraints) {
            final cards = [
              // Card 1: Daftar Koleksi PDF
              _buildResponsiveServiceCard(
                title: 'Daftar Koleksi',
                desc: 'Akses katalog buku fisik dan dokumen PDF digital BPK.',
                icon: Icons.format_list_numbered,
                btnText: 'Lihat Koleksi PDF',
                onTap: () {
                  Navigator.push(context, MaterialPageRoute(builder: (_) => const KatalogKoleksiScreen()));
                },
              ),

              // Card 2: Booking Buku (Internal BPK Only)
              if (isInternal)
                _buildResponsiveServiceCard(
                  title: 'Booking Buku',
                  desc: 'Pesan buku fisik mandiri. Maksimal 3 buku & batas 21 hari.',
                  icon: Icons.menu_book,
                  btnText: 'Buka Form Booking',
                  onTap: () {
                    Navigator.push(context, MaterialPageRoute(builder: (_) => const BookingBukuScreen()));
                  },
                ),

              // Card 3: Jadwal Kunjungan
              _buildResponsiveServiceCard(
                title: 'Jadwal Kunjungan',
                desc: 'Pelaporan & booking kunjungan fisik ruang baca guna efisiensi.',
                icon: Icons.event_available,
                btnText: 'Booking Slot',
                onTap: () {
                  Navigator.push(context, MaterialPageRoute(builder: (_) => const JadwalKunjunganScreen()));
                },
              ),

              // Card 5: Perpustakaan Pusat
              _buildResponsiveServiceCard(
                title: 'Perpustakaan Pusat',
                desc: 'Gerbang Literasi dan Pengetahuan BPK RI Pusat.',
                icon: Icons.account_balance,
                btnText: 'Kunjungi Web',
                onTap: () {
                  ApiService.trackCardClick('perpus_pusat');
                  _launchExternalUrl('https://perpustakaan.bpk.go.id/index.php?menu=dl&action=taxonomy&node=353');
                },
              ),

              // Card 6: E-Klipping
              _buildResponsiveServiceCard(
                title: 'E-Klipping',
                desc: 'Kliping berita digital wilayah Lampung & isu nasional terkini.',
                icon: Icons.newspaper,
                btnText: 'Akses E-Klipping',
                onTap: () {
                  ApiService.trackCardClick('eklipping');
                  _launchExternalUrl('https://perpustakaan.bpk.go.id/taxonomy/353');
                },
              ),

              // Card 7: Video Profil
              _buildResponsiveServiceCard(
                title: 'Video Profil',
                desc: 'Tonton video profil resmi & fasilitas Perpustakaan BPK Lampung.',
                icon: Icons.ondemand_video,
                btnText: 'Tonton Video',
                onTap: () {
                  ApiService.trackCardClick('video_profil');
                  _showVideoDialog();
                },
              ),
            ];

            return GridView.builder(
              shrinkWrap: true,
              physics: const NeverScrollableScrollPhysics(),
              gridDelegate: SliverGridDelegateWithFixedCrossAxisCount(
                crossAxisCount: columns,
                mainAxisSpacing: 14,
                crossAxisSpacing: 14,
                childAspectRatio: columns == 1
                    ? 1.9
                    : columns == 2
                        ? 0.74
                        : columns == 3
                            ? 0.88
                            : 0.98,
              ),
              itemCount: cards.length,
              itemBuilder: (ctx, idx) => cards[idx],
            );
          },
        ),
      ],
    );
  }

  Widget _buildResponsiveServiceCard({
    required String title,
    required String desc,
    required IconData icon,
    required String btnText,
    required VoidCallback onTap,
    bool isRatingCard = false,
  }) {
    final isMobile = ResponsiveBreakpoints.isMobile(context);

    return HoverInteractiveCard(
      onTap: onTap,
      backgroundColor: isRatingCard ? const Color(0xFFFEF2F2) : Colors.white,
      border: Border.all(
        color: isRatingCard ? const Color(0xFFFCA5A5) : const Color(0xFFE5E7EB),
        width: 1.2,
      ),
      padding: EdgeInsets.all(isMobile ? 12 : 16),
      borderRadius: BorderRadius.circular(18),
      child: Column(
        mainAxisAlignment: MainAxisAlignment.spaceBetween,
        children: [
          Column(
            children: [
              Container(
                width: isMobile ? 44 : 52,
                height: isMobile ? 44 : 52,
                decoration: BoxDecoration(
                  color: isRatingCard
                      ? AppTheme.redBrand
                      : AppTheme.gold.withValues(alpha: 0.12),
                  borderRadius: BorderRadius.circular(14),
                  border: isRatingCard
                      ? null
                      : Border.all(color: AppTheme.gold.withValues(alpha: 0.3)),
                ),
                child: Icon(
                  icon,
                  color: isRatingCard ? Colors.white : AppTheme.gold,
                  size: isMobile ? 22 : 24,
                ),
              ),
              const SizedBox(height: 10),
              Text(
                title,
                textAlign: TextAlign.center,
                style: const TextStyle(fontWeight: FontWeight.bold, fontSize: 13, color: AppTheme.dark),
                maxLines: 1,
                overflow: TextOverflow.ellipsis,
              ),
              const SizedBox(height: 4),
              Text(
                desc,
                textAlign: TextAlign.center,
                maxLines: 2,
                overflow: TextOverflow.ellipsis,
                style: const TextStyle(fontSize: 10.5, color: Color(0xFF6B7280), height: 1.3),
              ),
            ],
          ),
          SizedBox(
            width: double.infinity,
            height: 34,
            child: ElevatedButton(
              onPressed: onTap,
              style: ElevatedButton.styleFrom(
                backgroundColor: isRatingCard ? AppTheme.redBrand : AppTheme.dark,
                foregroundColor: Colors.white,
                padding: const EdgeInsets.symmetric(horizontal: 6),
                shape: RoundedRectangleBorder(borderRadius: BorderRadius.circular(20)),
              ),
              child: FittedBox(
                fit: BoxFit.scaleDown,
                child: Row(
                  mainAxisAlignment: MainAxisAlignment.center,
                  children: [
                    Text(btnText, style: const TextStyle(fontSize: 11, fontWeight: FontWeight.bold)),
                    const SizedBox(width: 4),
                    const Icon(Icons.arrow_forward, size: 12),
                  ],
                ),
              ),
            ),
          ),
        ],
      ),
    );
  }

  Widget _buildFooter() {
    final isDesktop = ResponsiveBreakpoints.isDesktop(context);

    return Container(
      width: double.infinity,
      color: AppTheme.dark,
      margin: const EdgeInsets.only(top: 36),
      child: ResponsiveContainer(
        maxWidth: 1200,
        padding: const EdgeInsets.symmetric(horizontal: 20, vertical: 28),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            isDesktop
                ? Row(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      // Kolom Kiri: Alamat
                      const Expanded(
                        flex: 3,
                        child: Column(
                          crossAxisAlignment: CrossAxisAlignment.start,
                          children: [
                            Text(
                              'BPK PERWAKILAN PROVINSI LAMPUNG',
                              style: TextStyle(color: Colors.white, fontSize: 15, fontWeight: FontWeight.w900, letterSpacing: 0.5),
                            ),
                            SizedBox(height: 10),
                            Text('Jl. Pangeran Emir M. Noor Nomor 11 B, Sumur Putri,', style: TextStyle(color: Colors.white70, fontSize: 12)),
                            Text('Teluk Betung Utara, Bandar Lampung, Provinsi Lampung 35215', style: TextStyle(color: Colors.white70, fontSize: 12)),
                          ],
                        ),
                      ),
                      const SizedBox(width: 32),
                      // Kolom Kanan: Kontak & Hotline
                      Expanded(
                        flex: 2,
                        child: Column(
                          crossAxisAlignment: CrossAxisAlignment.start,
                          children: [
                            const Text(
                              'KONTAK & LAYANAN',
                              style: TextStyle(color: AppTheme.gold, fontSize: 13, fontWeight: FontWeight.bold, letterSpacing: 0.5),
                            ),
                            const SizedBox(height: 8),
                            InkWell(
                              onTap: () => _launchExternalUrl('tel:0721474828'),
                              child: const Text('Telp: (0721) 474828', style: TextStyle(color: Colors.white70, fontSize: 12)),
                            ),
                            const SizedBox(height: 3),
                            InkWell(
                              onTap: () => _launchExternalUrl('mailto:humastu.lampung@bpk.go.id'),
                              child: const Text('Email: humastu.lampung@bpk.go.id', style: TextStyle(color: Colors.white70, fontSize: 12)),
                            ),
                            const SizedBox(height: 3),
                            InkWell(
                              onTap: () => _launchExternalUrl('https://lampung.bpk.go.id'),
                              child: const Text('Website: lampung.bpk.go.id', style: TextStyle(color: Colors.white70, fontSize: 12)),
                            ),
                            const SizedBox(height: 5),
                            InkWell(
                              onTap: () => _launchExternalUrl('https://wa.me/6281369694488'),
                              child: const Text('Hotline: 081369694488', style: TextStyle(color: Color(0xFF22D3EE), fontSize: 12, fontWeight: FontWeight.bold)),
                            ),
                          ],
                        ),
                      ),
                    ],
                  )
                : Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      const Text(
                        'BPK PERWAKILAN PROVINSI LAMPUNG',
                        style: TextStyle(color: Colors.white, fontSize: 14, fontWeight: FontWeight.bold, letterSpacing: 0.5),
                      ),
                      const SizedBox(height: 8),
                      const Text('Jl. Pangeran Emir M. Noor Nomor 11 B, Sumur Putri,', style: TextStyle(color: Colors.white70, fontSize: 11)),
                      const Text('Teluk Betung Utara, Bandar Lampung, Provinsi Lampung 35215', style: TextStyle(color: Colors.white70, fontSize: 11)),
                      const SizedBox(height: 8),
                      InkWell(
                        onTap: () => _launchExternalUrl('tel:0721474828'),
                        child: const Text('Telp. (0721) 474828', style: TextStyle(color: Colors.white70, fontSize: 11)),
                      ),
                      const SizedBox(height: 3),
                      InkWell(
                        onTap: () => _launchExternalUrl('mailto:humastu.lampung@bpk.go.id'),
                        child: const Text('Email: humastu.lampung@bpk.go.id', style: TextStyle(color: Colors.white70, fontSize: 11)),
                      ),
                      const SizedBox(height: 3),
                      InkWell(
                        onTap: () => _launchExternalUrl('https://lampung.bpk.go.id'),
                        child: const Text('Website: lampung.bpk.go.id', style: TextStyle(color: Colors.white70, fontSize: 11)),
                      ),
                      const SizedBox(height: 4),
                      InkWell(
                        onTap: () => _launchExternalUrl('https://wa.me/6281369694488'),
                        child: const Text('Hotline: 081369694488', style: TextStyle(color: Color(0xFF22D3EE), fontSize: 11, fontWeight: FontWeight.bold)),
                      ),
                    ],
                  ),
            const Divider(color: Colors.white24, height: 28),
            const Text(
              '© 2026 Badan Pemeriksa Keuangan Perwakilan Provinsi Lampung | Nazmi Mustafa . 23312213',
              style: TextStyle(color: Colors.white38, fontSize: 11),
            ),
          ],
        ),
      ),
    );
  }

  void _openDaftarHadirModal(String type) async {
    await Navigator.push(
      context,
      MaterialPageRoute(
        builder: (_) => DaftarHadirScreen(
          type: type,
          onCheckInSuccess: _loadVisitorSession,
        ),
      ),
    );
    await _loadVisitorSession();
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
            backgroundColor: AppTheme.redBrand,
          ),
        );
      }
    }
  }

  void _showVideoDialog() {
    VideoPlayerDialog.show(context);
  }
}
