import 'package:flutter/material.dart';
import '../models/visitor_model.dart';
import '../services/api_service.dart';
import '../services/session_service.dart';
import '../theme/app_theme.dart';
import '../widgets/responsive_layout.dart';
import 'auth_screen.dart';

class SurveyRatingScreen extends StatefulWidget {
  final VoidCallback? onResetSession;

  const SurveyRatingScreen({super.key, this.onResetSession});

  @override
  State<SurveyRatingScreen> createState() => _SurveyRatingScreenState();
}

class _SurveyRatingScreenState extends State<SurveyRatingScreen> {
  int _selectedEmojiScore = 5;
  VisitorModel? _visitor;
  final _saranCtrl = TextEditingController();
  bool _isSubmitting = false;

  final Map<int, Map<String, dynamic>> _emojiMap = {
    1: {
      'emoji': '😡',
      'label': 'Sangat Buruk',
      'color': const Color(0xFFEF4444),
      'bg': const Color(0xFFFEF2F2),
    },
    2: {
      'emoji': '😟',
      'label': 'Buruk',
      'color': const Color(0xFFF97316),
      'bg': const Color(0xFFFFF7ED),
    },
    3: {
      'emoji': '😐',
      'label': 'Cukup',
      'color': const Color(0xFFF59E0B),
      'bg': const Color(0xFFFEFCE8),
    },
    4: {
      'emoji': '🙂',
      'label': 'Baik',
      'color': const Color(0xFF10B981),
      'bg': const Color(0xFFECFDF5),
    },
    5: {
      'emoji': '😍',
      'label': 'Sangat Baik',
      'color': const Color(0xFF059669),
      'bg': const Color(0xFFD1FAE5),
    },
  };

  @override
  void initState() {
    super.initState();
    _loadSession();
  }

  Future<void> _loadSession() async {
    final v = await SessionService.getVisitorSession();
    if (mounted) {
      setState(() {
        _visitor = v;
      });
    }
  }

  @override
  void dispose() {
    _saranCtrl.dispose();
    super.dispose();
  }

  Future<void> _directLogout() async {
    if (_isSubmitting) return;
    setState(() => _isSubmitting = true);
    await ApiService.logoutUser();
    if (!mounted) return;
    setState(() => _isSubmitting = false);
    Navigator.of(context).pushAndRemoveUntil(
      MaterialPageRoute(builder: (_) => const AuthScreen()),
      (route) => false,
    );
  }

  Future<void> _submitEmojiRating() async {
    setState(() => _isSubmitting = true);

    final saranText = _saranCtrl.text.trim();
    final res = await ApiService.submitRating(
      _selectedEmojiScore,
      name: _visitor?.name ?? 'Pengunjung',
      type: _visitor?.type ?? 'Umum',
      saran: saranText.isNotEmpty ? saranText : null,
    );

    // Kirim rating lalu logout penuh (hapus sesi & revoke refresh token)
    await ApiService.logoutUser();

    setState(() => _isSubmitting = false);

    if (mounted) {
      showDialog(
        context: context,
        barrierDismissible: false,
        builder: (ctx) => PopScope(
          canPop: false,
          child: AlertDialog(
          shape: RoundedRectangleBorder(borderRadius: BorderRadius.circular(20)),
          title: Row(
            children: [
              Container(
                width: 36,
                height: 36,
                decoration: BoxDecoration(
                  color: const Color(0xFFECFDF5),
                  borderRadius: BorderRadius.circular(10),
                ),
                child: const Icon(Icons.check_circle, color: Color(0xFF10B981), size: 22),
              ),
              const SizedBox(width: 10),
              const Text('Terima Kasih!', style: TextStyle(fontWeight: FontWeight.bold, fontSize: 16)),
            ],
          ),
          content: Column(
            mainAxisSize: MainAxisSize.min,
            children: [
              Text(
                _emojiMap[_selectedEmojiScore]!['emoji']!,
                style: const TextStyle(fontSize: 54),
              ),
              const SizedBox(height: 10),
              Text(
                _emojiMap[_selectedEmojiScore]!['label']!,
                style: TextStyle(
                  fontSize: 14,
                  fontWeight: FontWeight.bold,
                  color: _emojiMap[_selectedEmojiScore]!['color']!,
                ),
              ),
              const SizedBox(height: 12),
              Text(
                res['message'] ?? 'Penilaian dan saran Anda berhasil dikirim. Terima kasih atas kunjungan Anda!',
                textAlign: TextAlign.center,
                style: const TextStyle(fontSize: 12.5, color: Color(0xFF4B5563), height: 1.4),
              ),
            ],
          ),
          actions: [
            SizedBox(
              width: double.infinity,
              child: ElevatedButton(
                onPressed: () {
                  Navigator.pop(ctx);
                  Navigator.of(context).pushAndRemoveUntil(
                    MaterialPageRoute(builder: (_) => const AuthScreen()),
                    (route) => false,
                  );
                },
                style: ElevatedButton.styleFrom(
                  backgroundColor: AppTheme.dark,
                  foregroundColor: Colors.white,
                  shape: RoundedRectangleBorder(borderRadius: BorderRadius.circular(10)),
                  padding: const EdgeInsets.symmetric(vertical: 12),
                ),
                child: const Text('Selesai & Keluar', style: TextStyle(fontWeight: FontWeight.bold, fontSize: 13)),
              ),
            ),
          ],
        ),
        ),
      );
    }
  }

  @override
  Widget build(BuildContext context) {
    final isMobile = ResponsiveBreakpoints.isMobile(context);

    return Scaffold(
      backgroundColor: AppTheme.bodyStart,
      appBar: AppBar(
        title: const Text('Beri Rating & Penilaian'),
      ),
      body: SingleChildScrollView(
        child: Column(
          children: [
            // Top Nav Back Button
            ResponsiveContainer(
              padding: const EdgeInsets.only(top: 16, left: 16, right: 16),
              child: Align(
                alignment: Alignment.centerLeft,
                child: TextButton.icon(
                  onPressed: () => Navigator.pop(context),
                  icon: const Icon(Icons.arrow_back, size: 16, color: Color(0xFF6B7280)),
                  label: const Text('Kembali ke Beranda', style: TextStyle(color: Color(0xFF6B7280), fontSize: 13, fontWeight: FontWeight.bold)),
                  style: TextButton.styleFrom(
                    backgroundColor: Colors.white,
                    padding: const EdgeInsets.symmetric(horizontal: 14, vertical: 8),
                    shape: RoundedRectangleBorder(borderRadius: BorderRadius.circular(10), side: const BorderSide(color: Color(0xFFE5E7EB))),
                  ),
                ),
              ),
            ),

            // 2-Column Responsive Layout
            TwoColumnResponsiveLayout(
              infoWidget: _buildInfoCard(),
              formWidget: _buildRatingForm(isMobile),
            ),
          ],
        ),
      ),
    );
  }

  Widget _buildInfoCard() {
    return Container(
      padding: const EdgeInsets.all(22),
      decoration: BoxDecoration(
        color: const Color(0xFFFEF2F2),
        borderRadius: BorderRadius.circular(20),
        border: Border.all(color: const Color(0xFFFECACA)),
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Container(
            width: 44,
            height: 44,
            decoration: BoxDecoration(
              color: Colors.red.shade100,
              borderRadius: BorderRadius.circular(12),
            ),
            child: const Icon(Icons.star, color: AppTheme.maroon, size: 24),
          ),
          const SizedBox(height: 14),
          const Text(
            'Penilaian Kepuasan Layanan LION',
            style: TextStyle(color: AppTheme.maroon, fontSize: 16, fontWeight: FontWeight.bold),
          ),
          const SizedBox(height: 10),
          const Text(
            'Penilaian ini diberikan kepada pengunjung dan pengguna layanan tautan online LION (Library On haNd) BPK Perwakilan Provinsi Lampung.\n\n'
            'Masukan dan saran Anda sangat berharga bagi kami guna terus mengembangkan dan meningkatkan mutu pelayanan perpustakaan BPK kedepannya.\n\n'
            'Atas perhatian dan partisipasi Bpk/Ibu, kami mengucapkan terima kasih.',
            style: TextStyle(color: Color(0xFF4B5563), fontSize: 12, height: 1.5),
          ),
          if (_visitor != null) ...[
            const SizedBox(height: 16),
            Container(
              padding: const EdgeInsets.symmetric(horizontal: 12, vertical: 8),
              decoration: BoxDecoration(
                color: Colors.white,
                borderRadius: BorderRadius.circular(12),
                border: Border.all(color: const Color(0xFFFCA5A5)),
              ),
              child: Row(
                children: [
                  const Icon(Icons.person, size: 16, color: AppTheme.redBrand),
                  const SizedBox(width: 8),
                  Expanded(
                    child: Text(
                      '${_visitor!.name} (${_visitor!.type})',
                      style: const TextStyle(fontSize: 11.5, fontWeight: FontWeight.bold, color: AppTheme.dark),
                      overflow: TextOverflow.ellipsis,
                    ),
                  ),
                ],
              ),
            ),
          ],
        ],
      ),
    );
  }

  Widget _buildRatingForm(bool isMobile) {
    return Container(
      padding: EdgeInsets.all(isMobile ? 18 : 28),
      decoration: BoxDecoration(
        color: Colors.white,
        borderRadius: BorderRadius.circular(24),
        border: Border.all(color: const Color(0xFFE5E7EB)),
        boxShadow: const [
          BoxShadow(color: Colors.black12, blurRadius: 10, offset: Offset(0, 4)),
        ],
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          // Header
          Row(
            children: [
              Container(
                width: 40,
                height: 40,
                decoration: BoxDecoration(
                  color: const Color(0xFFFEF2F2),
                  borderRadius: BorderRadius.circular(10),
                ),
                child: const Icon(Icons.sentiment_satisfied_alt, color: AppTheme.redBrand, size: 22),
              ),
              const SizedBox(width: 12),
              const Expanded(
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Text(
                      'Beri Rating Kunjungan Anda',
                      style: TextStyle(fontSize: 16, fontWeight: FontWeight.bold, color: AppTheme.dark),
                    ),
                    Text(
                      'Pilih salah satu emoji penilaian di bawah ini:',
                      style: TextStyle(fontSize: 11.5, color: Color(0xFF6B7280)),
                    ),
                  ],
                ),
              ),
            ],
          ),
          const SizedBox(height: 20),

          // 5 Emoji Rating Grid / Row
          Wrap(
            alignment: WrapAlignment.center,
            spacing: isMobile ? 8 : 12,
            runSpacing: 10,
            children: _emojiMap.entries.map((e) {
              final score = e.key;
              final data = e.value;
              final isSelected = _selectedEmojiScore == score;
              final Color activeColor = data['color'] as Color;
              final Color activeBg = data['bg'] as Color;

              return InkWell(
                onTap: () => setState(() => _selectedEmojiScore = score),
                borderRadius: BorderRadius.circular(16),
                child: AnimatedContainer(
                  duration: const Duration(milliseconds: 200),
                  width: isMobile ? 56 : 74,
                  padding: const EdgeInsets.symmetric(vertical: 10, horizontal: 4),
                  decoration: BoxDecoration(
                    color: isSelected ? activeBg : const Color(0xFFF9FAFB),
                    borderRadius: BorderRadius.circular(16),
                    border: Border.all(
                      color: isSelected ? activeColor : const Color(0xFFE5E7EB),
                      width: isSelected ? 2 : 1,
                    ),
                    boxShadow: isSelected
                        ? [BoxShadow(color: activeColor.withValues(alpha: 0.25), blurRadius: 8, offset: const Offset(0, 3))]
                        : [],
                  ),
                  child: Column(
                    children: [
                      Text(
                        data['emoji'] as String,
                        style: TextStyle(fontSize: isMobile ? 28 : 34),
                      ),
                      const SizedBox(height: 4),
                      Text(
                        data['label'] as String,
                        style: TextStyle(
                          fontSize: isMobile ? 9 : 10,
                          fontWeight: isSelected ? FontWeight.bold : FontWeight.normal,
                          color: isSelected ? activeColor : const Color(0xFF4B5563),
                        ),
                        textAlign: TextAlign.center,
                      ),
                    ],
                  ),
                ),
              );
            }).toList(),
          ),
          const SizedBox(height: 22),

          // Input Saran (Opsional)
          Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              const Row(
                children: [
                  Icon(Icons.comment_outlined, size: 14, color: AppTheme.redBrand),
                  SizedBox(width: 6),
                  Text(
                    'Saran (Opsional)',
                    style: TextStyle(
                      fontSize: 12.5,
                      fontWeight: FontWeight.bold,
                      color: Color(0xFF374151),
                    ),
                  ),
                ],
              ),
              const SizedBox(height: 6),
              TextField(
                controller: _saranCtrl,
                maxLines: 4,
                style: const TextStyle(fontSize: 13, color: AppTheme.dark),
                decoration: InputDecoration(
                  hintText: 'Tulis kritik, saran, atau masukan untuk pengembangan layanan perpustakaan BPK (opsional)...',
                  hintStyle: const TextStyle(fontSize: 11.5, color: Color(0xFF9CA3AF)),
                  filled: true,
                  fillColor: const Color(0xFFF9FAFB),
                  contentPadding: const EdgeInsets.all(12),
                  border: OutlineInputBorder(
                    borderRadius: BorderRadius.circular(12),
                    borderSide: const BorderSide(color: Color(0xFFE5E7EB)),
                  ),
                  enabledBorder: OutlineInputBorder(
                    borderRadius: BorderRadius.circular(12),
                    borderSide: const BorderSide(color: Color(0xFFE5E7EB)),
                  ),
                  focusedBorder: OutlineInputBorder(
                    borderRadius: BorderRadius.circular(12),
                    borderSide: const BorderSide(color: AppTheme.redBrand, width: 1.5),
                  ),
                ),
              ),
            ],
          ),
          const SizedBox(height: 20),

          // Submit Rating Button
          SizedBox(
            height: 46,
            child: ElevatedButton.icon(
              onPressed: _isSubmitting ? null : _submitEmojiRating,
              icon: _isSubmitting
                  ? const SizedBox(width: 16, height: 16, child: CircularProgressIndicator(color: Colors.white, strokeWidth: 2))
                  : const Icon(Icons.send, color: Colors.white, size: 16),
              label: Text(
                _isSubmitting ? 'MENGIRIM PENILAIAN...' : 'KIRIM PENILAIAN & SELESAI',
                style: const TextStyle(fontSize: 12.5, fontWeight: FontWeight.bold, letterSpacing: 0.3),
              ),
              style: ElevatedButton.styleFrom(
                backgroundColor: AppTheme.redBrand,
                foregroundColor: Colors.white,
                shape: RoundedRectangleBorder(borderRadius: BorderRadius.circular(12)),
                elevation: 1,
              ),
            ),
          ),
          const SizedBox(height: 10),
          SizedBox(
            height: 44,
            child: OutlinedButton.icon(
              onPressed: _isSubmitting ? null : _directLogout,
              icon: const Icon(Icons.logout_rounded, size: 17, color: AppTheme.onSurfaceVariant),
              label: const Text(
                'Langsung Keluar',
                style: TextStyle(fontSize: 13, fontWeight: FontWeight.w700, color: AppTheme.onSurface),
              ),
              style: OutlinedButton.styleFrom(
                backgroundColor: AppTheme.surfaceLow,
                side: const BorderSide(color: AppTheme.surfaceContainer),
                shape: RoundedRectangleBorder(borderRadius: BorderRadius.circular(12)),
              ),
            ),
          ),
        ],
      ),
    );
  }
}
