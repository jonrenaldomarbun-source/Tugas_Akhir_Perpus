import 'package:flutter/material.dart';
import 'package:intl/intl.dart';
import '../models/visit_model.dart';
import '../services/api_service.dart';
import '../services/session_service.dart';
import '../theme/app_theme.dart';
import '../widgets/responsive_layout.dart';
import 'jadwal_kunjungan_screen.dart';

class KunjunganSayaScreen extends StatefulWidget {
  const KunjunganSayaScreen({super.key});

  @override
  State<KunjunganSayaScreen> createState() => _KunjunganSayaScreenState();
}

class _KunjunganSayaScreenState extends State<KunjunganSayaScreen> {
  List<VisitModel> _visits = [];
  bool _isLoading = true;
  VisitStatus? _selectedFilter;
  String _userName = 'Pengunjung';
  String _userEmail = '';

  @override
  void initState() {
    super.initState();
    _loadVisits();
  }

  Future<void> _loadVisits() async {
    setState(() => _isLoading = true);

    final visitor = await SessionService.getVisitorSession();
    final authUser = await SessionService.getAuthUser();
    if (visitor != null && visitor.name.isNotEmpty) {
      _userName = visitor.name;
      if (visitor.email.isNotEmpty) _userEmail = visitor.email;
    } else if (authUser != null && authUser.name.isNotEmpty) {
      _userName = authUser.name;
      if (authUser.email.isNotEmpty) _userEmail = authUser.email;
    }

    final serverVisits = await ApiService.getMyVisits();
    if (!mounted) return;

    setState(() {
      _visits = serverVisits;
      _isLoading = false;
    });
  }

  List<VisitModel> get _filteredVisits {
    if (_selectedFilter == null) return _visits;
    return _visits.where((v) => v.status == _selectedFilter).toList();
  }

  @override
  Widget build(BuildContext context) {
    final isMobile = ResponsiveBreakpoints.isMobile(context);

    return Scaffold(
      backgroundColor: AppTheme.bodyStart,
      appBar: AppBar(
        title: const Text('Kunjungan Saya'),
        actions: [
          Padding(
            padding: const EdgeInsets.only(right: 12),
            child: TextButton.icon(
              onPressed: () {
                Navigator.push(
                  context,
                  MaterialPageRoute(builder: (_) => const JadwalKunjunganScreen()),
                ).then((_) => _loadVisits());
              },
              style: TextButton.styleFrom(
                backgroundColor: AppTheme.primary.withValues(alpha: 0.08),
                foregroundColor: AppTheme.primary,
                shape: RoundedRectangleBorder(borderRadius: BorderRadius.circular(12)),
                padding: const EdgeInsets.symmetric(horizontal: 12, vertical: 6),
              ),
              icon: const Icon(Icons.add_circle_outline, size: 17, color: AppTheme.primary),
              label: Text(
                isMobile ? 'Ajukan' : 'Ajukan Kunjungan',
                style: const TextStyle(color: AppTheme.primary, fontWeight: FontWeight.bold, fontSize: 12),
              ),
            ),
          ),
        ],
      ),
      body: RefreshIndicator(
        onRefresh: _loadVisits,
        child: SingleChildScrollView(
          physics: const AlwaysScrollableScrollPhysics(),
          child: ResponsiveContainer(
            padding: const EdgeInsets.all(16),
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [

                // Header Summary Card
                _buildSummaryHeader(isMobile),
                const SizedBox(height: 16),

                // Status Filter Chips
                _buildFilterChips(),
                const SizedBox(height: 16),

                // Visit List
                if (_isLoading)
                  const Padding(
                    padding: EdgeInsets.symmetric(vertical: 48),
                    child: Center(child: CircularProgressIndicator()),
                  )
                else if (_filteredVisits.isEmpty)
                  _buildEmptyState()
                else
                  ListView.separated(
                    shrinkWrap: true,
                    physics: const NeverScrollableScrollPhysics(),
                    itemCount: _filteredVisits.length,
                    separatorBuilder: (_, __) => const SizedBox(height: 12),
                    itemBuilder: (context, index) => _buildVisitCard(_filteredVisits[index], isMobile),
                  ),
                const SizedBox(height: 32),
              ],
            ),
          ),
        ),
      ),
    );
  }

  Widget _buildSummaryHeader(bool isMobile) {
    return Container(
      width: double.infinity,
      padding: EdgeInsets.all(isMobile ? 16 : 20),
      decoration: BoxDecoration(
        gradient: AppTheme.bpkBannerGradient,
        borderRadius: BorderRadius.circular(18),
        border: Border.all(color: AppTheme.gold.withValues(alpha: 0.35), width: 1.5),
        boxShadow: const [
          BoxShadow(color: Colors.black12, blurRadius: 8, offset: Offset(0, 3)),
        ],
      ),
      child: Row(
        children: [
          Container(
            padding: const EdgeInsets.all(10),
            decoration: BoxDecoration(
              color: Colors.white.withValues(alpha: 0.15),
              borderRadius: BorderRadius.circular(12),
            ),
            child: const Icon(Icons.fact_check_rounded, color: Color(0xFFFDE68A), size: 24),
          ),
          const SizedBox(width: 12),
          Expanded(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                const Text(
                  'RIWAYAT KUNJUNGAN SAYA',
                  style: TextStyle(
                    color: Color(0xFFFDE68A),
                    fontSize: 11,
                    fontWeight: FontWeight.w900,
                    letterSpacing: 1.1,
                  ),
                ),
                const SizedBox(height: 2),
                Text(
                  _userName,
                  style: const TextStyle(color: Colors.white, fontSize: 16, fontWeight: FontWeight.bold),
                  overflow: TextOverflow.ellipsis,
                ),
                if (_userEmail.isNotEmpty)
                  Text(
                    _userEmail,
                    style: const TextStyle(color: Colors.white70, fontSize: 12),
                    overflow: TextOverflow.ellipsis,
                  ),
              ],
            ),
          ),
        ],
      ),
    );
  }

  Widget _buildFilterChips() {
    final filters = <Map<String, dynamic>>[
      {'label': 'Semua', 'status': null},
      {'label': 'Menunggu', 'status': VisitStatus.pending},
      {'label': 'Diterima', 'status': VisitStatus.confirmed},
      {'label': 'Ditolak', 'status': VisitStatus.rejected},
    ];

    return SingleChildScrollView(
      scrollDirection: Axis.horizontal,
      child: Row(
        children: filters.map((item) {
          final status = item['status'] as VisitStatus?;
          final isSelected = _selectedFilter == status;
          return Padding(
            padding: const EdgeInsets.only(right: 8),
            child: ChoiceChip(
              label: Text(item['label'] as String),
              selected: isSelected,
              onSelected: (_) => setState(() => _selectedFilter = status),
              selectedColor: AppTheme.redBrand,
              backgroundColor: Colors.white,
              labelStyle: TextStyle(
                color: isSelected ? Colors.white : AppTheme.dark,
                fontSize: 12,
                fontWeight: FontWeight.bold,
              ),
              side: BorderSide(
                color: isSelected ? AppTheme.redBrand : const Color(0xFFE5E7EB),
              ),
            ),
          );
        }).toList(),
      ),
    );
  }

  Widget _buildEmptyState() {
    return Container(
      width: double.infinity,
      padding: const EdgeInsets.symmetric(vertical: 40, horizontal: 20),
      decoration: BoxDecoration(
        color: Colors.white,
        borderRadius: BorderRadius.circular(18),
        border: Border.all(color: const Color(0xFFE5E7EB)),
      ),
      child: Column(
        children: [
          Icon(Icons.event_busy_rounded, size: 48, color: Colors.grey.shade400),
          const SizedBox(height: 12),
          const Text(
            'Belum ada riwayat pengajuan kunjungan',
            style: TextStyle(fontSize: 15, fontWeight: FontWeight.bold, color: AppTheme.dark),
            textAlign: TextAlign.center,
          ),
          const SizedBox(height: 6),
          Text(
            'Ajukan jadwal kunjungan terlebih dahulu untuk memantau status persetujuan admin.',
            style: TextStyle(fontSize: 12, color: Colors.grey.shade600),
            textAlign: TextAlign.center,
          ),
          const SizedBox(height: 16),
          ElevatedButton.icon(
            onPressed: () {
              Navigator.push(
                context,
                MaterialPageRoute(builder: (_) => const JadwalKunjunganScreen()),
              ).then((_) => _loadVisits());
            },
            icon: const Icon(Icons.event_available, size: 18),
            label: const Text('Ajukan Jadwal Kunjungan'),
          ),
        ],
      ),
    );
  }

  Widget _buildVisitCard(VisitModel visit, bool isMobile) {
    final dateFmt = DateFormat('dd MMM yyyy');
    final visitDateStr = visit.visitDate != null ? dateFmt.format(visit.visitDate!) : '-';
    final createdStr = visit.createdAt != null ? dateFmt.format(visit.createdAt!) : '-';

    return Container(
      padding: EdgeInsets.all(isMobile ? 14 : 18),
      decoration: BoxDecoration(
        color: Colors.white,
        borderRadius: BorderRadius.circular(16),
        border: Border.all(color: const Color(0xFFE5E7EB)),
        boxShadow: const [
          BoxShadow(color: Color(0x0A000000), blurRadius: 6, offset: Offset(0, 2)),
        ],
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          // Top row: ID & Status Badge
          Row(
            mainAxisAlignment: MainAxisAlignment.spaceBetween,
            children: [
              Text(
                'Kunjungan #${visit.id} • Diajukan $createdStr',
                style: TextStyle(fontSize: 11, color: Colors.grey.shade600, fontWeight: FontWeight.w600),
              ),
              Container(
                padding: const EdgeInsets.symmetric(horizontal: 10, vertical: 4),
                decoration: BoxDecoration(
                  color: visit.statusBgColor,
                  borderRadius: BorderRadius.circular(20),
                  border: Border.all(color: visit.statusBorderColor),
                ),
                child: Row(
                  mainAxisSize: MainAxisSize.min,
                  children: [
                    Icon(visit.statusIcon, size: 14, color: visit.statusColor),
                    const SizedBox(width: 5),
                    Text(
                      visit.statusLabel,
                      style: TextStyle(
                        color: visit.statusColor,
                        fontSize: 11,
                        fontWeight: FontWeight.bold,
                      ),
                    ),
                  ],
                ),
              ),
            ],
          ),
          const Divider(height: 20),

          // Institution & PIC
          Text(
            visit.institutionName,
            style: const TextStyle(fontSize: 15, fontWeight: FontWeight.bold, color: AppTheme.dark),
          ),
          const SizedBox(height: 4),
          Text(
            'Penanggung Jawab: ${visit.personInCharge}',
            style: TextStyle(fontSize: 12, color: Colors.grey.shade700),
          ),
          const SizedBox(height: 10),

          // Schedule & Location details
          Wrap(
            spacing: 14,
            runSpacing: 6,
            children: [
              _buildInfoChip(Icons.calendar_today_rounded, '$visitDateStr (${visit.timeSlot})'),
              _buildInfoChip(Icons.meeting_room_rounded, visit.roomLocation),
              _buildInfoChip(Icons.group_rounded, '${visit.totalVisitor} orang'),
            ],
          ),
          const SizedBox(height: 10),

          // Purpose
          Container(
            width: double.infinity,
            padding: const EdgeInsets.all(10),
            decoration: BoxDecoration(
              color: const Color(0xFFF9FAFB),
              borderRadius: BorderRadius.circular(10),
              border: Border.all(color: const Color(0xFFE5E7EB)),
            ),
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Text(
                  'Keperluan Kunjungan:',
                  style: TextStyle(fontSize: 11, fontWeight: FontWeight.bold, color: Colors.grey.shade700),
                ),
                const SizedBox(height: 2),
                Text(
                  visit.purpose,
                  style: const TextStyle(fontSize: 12, color: AppTheme.dark),
                ),
              ],
            ),
          ),

          // Admin decision note
          if (visit.status == VisitStatus.confirmed) ...[
            const SizedBox(height: 10),
            Container(
              width: double.infinity,
              padding: const EdgeInsets.all(10),
              decoration: BoxDecoration(
                color: const Color(0xFFECFDF5),
                borderRadius: BorderRadius.circular(10),
                border: Border.all(color: const Color(0xFFA7F3D0)),
              ),
              child: const Row(
                children: [
                  Icon(Icons.verified_rounded, size: 16, color: Color(0xFF059669)),
                  SizedBox(width: 8),
                  Expanded(
                    child: Text(
                      'Pengajuan kunjungan Anda telah diterima oleh Admin. Silakan hadir sesuai jadwal yang tertera.',
                      style: TextStyle(fontSize: 11.5, color: Color(0xFF065F46), fontWeight: FontWeight.w600),
                    ),
                  ),
                ],
              ),
            ),
          ] else if (visit.status == VisitStatus.rejected) ...[
            const SizedBox(height: 10),
            Container(
              width: double.infinity,
              padding: const EdgeInsets.all(10),
              decoration: BoxDecoration(
                color: const Color(0xFFFEF2F2),
                borderRadius: BorderRadius.circular(10),
                border: Border.all(color: const Color(0xFFFECACA)),
              ),
              child: Row(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  const Icon(Icons.info_outline_rounded, size: 16, color: Color(0xFFDC2626)),
                  const SizedBox(width: 8),
                  Expanded(
                    child: Text(
                      visit.notes.isNotEmpty
                          ? visit.notes
                          : 'Pengajuan kunjungan Anda ditolak oleh Admin.',
                      style: const TextStyle(fontSize: 11.5, color: Color(0xFF991B1B), fontWeight: FontWeight.w600),
                    ),
                  ),
                ],
              ),
            ),
          ] else ...[
            const SizedBox(height: 10),
            Container(
              width: double.infinity,
              padding: const EdgeInsets.all(10),
              decoration: BoxDecoration(
                color: const Color(0xFFFFFBEB),
                borderRadius: BorderRadius.circular(10),
                border: Border.all(color: const Color(0xFFFDE68A)),
              ),
              child: const Row(
                children: [
                  Icon(Icons.schedule_rounded, size: 16, color: Color(0xFFD97706)),
                  SizedBox(width: 8),
                  Expanded(
                    child: Text(
                      'Menunggu verifikasi dan persetujuan dari Pustakawan Admin.',
                      style: TextStyle(fontSize: 11.5, color: Color(0xFF92400E), fontWeight: FontWeight.w600),
                    ),
                  ),
                ],
              ),
            ),
            const SizedBox(height: 8),
            Align(
              alignment: Alignment.centerRight,
              child: TextButton.icon(
                onPressed: () => _confirmCancelVisit(visit),
                icon: const Icon(Icons.cancel_outlined, size: 15, color: Colors.red),
                label: const Text(
                  'Batalkan Pengajuan',
                  style: TextStyle(fontSize: 11.5, fontWeight: FontWeight.w700, color: Colors.red),
                ),
                style: TextButton.styleFrom(
                  padding: const EdgeInsets.symmetric(horizontal: 10, vertical: 4),
                  minimumSize: Size.zero,
                  tapTargetSize: MaterialTapTargetSize.shrinkWrap,
                ),
              ),
            ),
          ],
        ],
      ),
    );
  }

  Future<void> _confirmCancelVisit(VisitModel visit) async {
    final confirmed = await showDialog<bool>(
      context: context,
      builder: (ctx) => AlertDialog(
        title: const Text('Batalkan Kunjungan?'),
        content: Text('Yakin ingin membatalkan pengajuan kunjungan untuk "${visit.institutionName}"?'),
        actions: [
          TextButton(
            onPressed: () => Navigator.pop(ctx, false),
            child: const Text('Tidak'),
          ),
          ElevatedButton(
            onPressed: () => Navigator.pop(ctx, true),
            style: ElevatedButton.styleFrom(backgroundColor: Colors.red, foregroundColor: Colors.white),
            child: const Text('Ya, Batalkan'),
          ),
        ],
      ),
    );
    if (confirmed != true) return;

    final res = await ApiService.cancelMyVisit(visit.id);
    if (!mounted) return;
    final ok = res['status'] == 'success';
    ScaffoldMessenger.of(context).showSnackBar(
      SnackBar(
        content: Text(res['message'] ?? (ok ? 'Pengajuan kunjungan dibatalkan' : 'Gagal membatalkan kunjungan')),
        backgroundColor: ok ? AppTheme.successGreen : AppTheme.error,
      ),
    );
    if (ok) {
      await _loadVisits();
    }
  }

  Widget _buildInfoChip(IconData icon, String text) {
    return Row(
      mainAxisSize: MainAxisSize.min,
      children: [
        Icon(icon, size: 14, color: AppTheme.gold),
        const SizedBox(width: 5),
        Text(
          text,
          style: const TextStyle(fontSize: 12, color: AppTheme.dark, fontWeight: FontWeight.w500),
        ),
      ],
    );
  }
}

