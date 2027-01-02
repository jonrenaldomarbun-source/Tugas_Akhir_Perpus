import 'package:flutter/material.dart';
import 'package:intl/intl.dart';
import '../models/booking_model.dart';
import '../services/api_service.dart';
import '../services/session_service.dart';
import '../theme/app_theme.dart';
import '../widgets/responsive_layout.dart';
import 'booking_buku_screen.dart';

class BookingSayaScreen extends StatefulWidget {
  const BookingSayaScreen({super.key});

  @override
  State<BookingSayaScreen> createState() => _BookingSayaScreenState();
}

class _BookingSayaScreenState extends State<BookingSayaScreen> {
  List<BookingModel> _bookings = [];
  bool _isLoading = true;
  BookingStatus? _selectedFilter;
  String _userName = 'Pegawai Demo BPK';

  @override
  void initState() {
    super.initState();
    _loadBookings();
  }

  Future<void> _loadBookings() async {
    if (_bookings.isEmpty) {
      setState(() => _isLoading = true);
    }

    final visitor = await SessionService.getVisitorSession();
    final authUser = await SessionService.getAuthUser();
    if (visitor != null && visitor.name.isNotEmpty) {
      _userName = visitor.name;
    } else if (authUser != null && authUser.name.isNotEmpty) {
      _userName = authUser.name;
    }

    final userKey = (authUser?.email.isNotEmpty == true
            ? authUser!.email
            : visitor?.email ?? '')
        .trim()
        .toLowerCase();

    final cachedBookings = await SessionService.getCachedBookings(userKey);
    if (!mounted) return;
    if (_bookings.isEmpty && cachedBookings.isNotEmpty) {
      setState(() {
        _bookings = cachedBookings;
        _isLoading = false;
      });
    }

    final result = await ApiService.fetchMyBookings();
    if (!mounted) return;

    if (result['success'] == true && result['data'] is List<BookingModel>) {
      final serverBookings = result['data'] as List<BookingModel>;
      await SessionService.saveCachedBookings(userKey, serverBookings);
      if (!mounted) return;
      setState(() {
        _bookings = serverBookings;
        _isLoading = false;
      });
    } else {
      setState(() => _isLoading = false);
      ScaffoldMessenger.of(context).showSnackBar(
        SnackBar(
          content: Text(
            _bookings.isNotEmpty
                ? 'Gagal menyegarkan data dari server. Menampilkan riwayat tersimpan.'
                : 'Gagal memuat riwayat booking dari server. Tarik ke bawah untuk coba lagi.',
          ),
          duration: const Duration(seconds: 3),
        ),
      );
    }
  }

  List<BookingModel> get _filteredBookings {
    if (_selectedFilter == null) return _bookings;
    return _bookings.where((b) => b.status == _selectedFilter).toList();
  }

  @override
  Widget build(BuildContext context) {
    final isMobile = ResponsiveBreakpoints.isMobile(context);

    return Scaffold(
      backgroundColor: AppTheme.bodyStart,
      appBar: AppBar(
        title: const Text('Booking Saya'),
        actions: [
          Padding(
            padding: const EdgeInsets.only(right: 12),
            child: TextButton.icon(
              onPressed: () {
                Navigator.push(
                  context,
                  MaterialPageRoute(builder: (_) => const BookingBukuScreen()),
                ).then((_) => _loadBookings());
              },
              style: TextButton.styleFrom(
                backgroundColor: AppTheme.primary.withValues(alpha: 0.08),
                foregroundColor: AppTheme.primary,
                shape: RoundedRectangleBorder(borderRadius: BorderRadius.circular(12)),
                padding: const EdgeInsets.symmetric(horizontal: 12, vertical: 6),
              ),
              icon: const Icon(Icons.add_circle_outline, size: 17, color: AppTheme.primary),
              label: Text(
                isMobile ? 'Booking' : 'Ajukan Booking',
                style: const TextStyle(color: AppTheme.primary, fontWeight: FontWeight.bold, fontSize: 12),
              ),
            ),
          ),
        ],
      ),
      body: RefreshIndicator(
        onRefresh: _loadBookings,
        child: SingleChildScrollView(
          physics: const AlwaysScrollableScrollPhysics(),
          child: ResponsiveContainer(
            padding: const EdgeInsets.all(16),
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [

                // Header Card
                Container(
                  width: double.infinity,
                  padding: const EdgeInsets.all(18),
                  decoration: BoxDecoration(
                    color: Colors.white,
                    borderRadius: BorderRadius.circular(18),
                    border: Border.all(color: Colors.grey.shade200),
                    boxShadow: const [BoxShadow(color: Colors.black12, blurRadius: 8, offset: Offset(0, 3))],
                  ),
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      Row(
                        children: [
                          Container(
                            padding: const EdgeInsets.all(10),
                            decoration: BoxDecoration(
                              color: AppTheme.gold.withValues(alpha: 0.14),
                              borderRadius: BorderRadius.circular(12),
                            ),
                            child: const Icon(Icons.bookmarks_rounded, color: AppTheme.dark, size: 24),
                          ),
                          const SizedBox(width: 12),
                          Expanded(
                            child: Column(
                              crossAxisAlignment: CrossAxisAlignment.start,
                              children: [
                                const Text(
                                  'Daftar & Status Booking Buku',
                                  style: TextStyle(fontSize: 17, fontWeight: FontWeight.w900, color: AppTheme.dark),
                                ),
                                const SizedBox(height: 2),
                                Text(
                                  'Pemustaka: $_userName • Ketuk item untuk rincian & catatan pustakawan.',
                                  style: TextStyle(fontSize: 12, color: Colors.grey.shade600),
                                ),
                              ],
                            ),
                          ),
                        ],
                      ),
                      const SizedBox(height: 14),
                      // Tips Banner sesuai Manual Book 1.5.3
                      Container(
                        padding: const EdgeInsets.all(12),
                        decoration: BoxDecoration(
                          color: const Color(0xFFCCFBF1).withValues(alpha: 0.6),
                          borderRadius: BorderRadius.circular(12),
                          border: Border.all(color: const Color(0xFF14B8A6).withValues(alpha: 0.45)),
                        ),
                        child: const Row(
                          crossAxisAlignment: CrossAxisAlignment.start,
                          children: [
                            Icon(Icons.tips_and_updates_rounded, color: Color(0xFF0F766E), size: 18),
                            SizedBox(width: 8),
                            Expanded(
                              child: Text(
                                'Info: Peminjaman buku diproses langsung berdasarkan ketersediaan stok (batas maksimal 21 hari kalender).',
                                style: TextStyle(
                                  fontSize: 12,
                                  fontWeight: FontWeight.w600,
                                  color: Color(0xFF115E59),
                                  height: 1.35,
                                ),
                              ),
                            ),
                          ],
                        ),
                      ),
                    ],
                  ),
                ),

                const SizedBox(height: 14),

                // Filter Status Chips
                SingleChildScrollView(
                  scrollDirection: Axis.horizontal,
                  child: Row(
                    children: [
                      _buildFilterChip(label: 'Semua (${_bookings.length})', status: null),
                      const SizedBox(width: 8),
                      _buildFilterChip(
                        label: 'Sedang Dipinjam',
                        status: BookingStatus.sedangDipinjam,
                      ),
                      const SizedBox(width: 8),
                      _buildFilterChip(
                        label: 'Selesai',
                        status: BookingStatus.selesai,
                      ),
                      const SizedBox(width: 8),
                      _buildFilterChip(
                        label: 'Dibatalkan',
                        status: BookingStatus.dibatalkan,
                      ),
                    ],
                  ),
                ),

                const SizedBox(height: 14),

                // Booking List
                if (_isLoading)
                  const Padding(
                    padding: EdgeInsets.symmetric(vertical: 48),
                    child: Center(child: CircularProgressIndicator()),
                  )
                else if (_filteredBookings.isEmpty)
                  _buildEmptyState()
                else
                  ListView.separated(
                    shrinkWrap: true,
                    physics: const NeverScrollableScrollPhysics(),
                    itemCount: _filteredBookings.length,
                    separatorBuilder: (_, __) => const SizedBox(height: 12),
                    itemBuilder: (context, index) => _buildBookingCard(_filteredBookings[index]),
                  ),

                const SizedBox(height: 28),
              ],
            ),
          ),
        ),
      ),
    );
  }

  Widget _buildFilterChip({required String label, required BookingStatus? status}) {
    final isSelected = _selectedFilter == status;
    return ChoiceChip(
      label: Text(
        label,
        style: TextStyle(
          fontSize: 12,
          fontWeight: FontWeight.bold,
          color: isSelected ? Colors.white : AppTheme.dark,
        ),
      ),
      selected: isSelected,
      selectedColor: AppTheme.dark,
      backgroundColor: Colors.white,
      shape: RoundedRectangleBorder(
        borderRadius: BorderRadius.circular(20),
        side: BorderSide(color: isSelected ? AppTheme.dark : Colors.grey.shade300),
      ),
      onSelected: (_) => setState(() => _selectedFilter = status),
    );
  }

  Widget _buildBookingCard(BookingModel item) {
    final dateFmt = DateFormat('dd MMM yyyy');

    return InkWell(
      onTap: () => _showBookingDetailModal(item),
      borderRadius: BorderRadius.circular(16),
      child: Container(
        padding: const EdgeInsets.all(16),
        decoration: BoxDecoration(
          color: Colors.white,
          borderRadius: BorderRadius.circular(16),
          border: Border.all(
            color: item.status == BookingStatus.siapDiambil
                ? const Color(0xFF14B8A6).withValues(alpha: 0.6)
                : Colors.grey.shade200,
            width: item.status == BookingStatus.siapDiambil ? 1.5 : 1,
          ),
          boxShadow: const [
            BoxShadow(color: Colors.black12, blurRadius: 6, offset: Offset(0, 2)),
          ],
        ),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            // Top Row: Booking Code & Status Badge
            Row(
              children: [
                Container(
                  padding: const EdgeInsets.symmetric(horizontal: 8, vertical: 4),
                  decoration: BoxDecoration(
                    color: Colors.grey.shade100,
                    borderRadius: BorderRadius.circular(6),
                  ),
                  child: Text(
                    item.bookingCode,
                    style: const TextStyle(
                      fontSize: 11,
                      fontWeight: FontWeight.w800,
                      color: AppTheme.dark,
                      letterSpacing: 0.3,
                    ),
                  ),
                ),
                const Spacer(),
                Container(
                  padding: const EdgeInsets.symmetric(horizontal: 10, vertical: 5),
                  decoration: BoxDecoration(
                    color: item.statusBgColor,
                    borderRadius: BorderRadius.circular(20),
                    border: Border.all(color: item.statusColor.withValues(alpha: 0.35)),
                  ),
                  child: Row(
                    mainAxisSize: MainAxisSize.min,
                    children: [
                      Icon(item.statusIcon, size: 14, color: item.statusColor),
                      const SizedBox(width: 5),
                      Text(
                        item.statusLabel,
                        style: TextStyle(
                          fontSize: 11,
                          fontWeight: FontWeight.w800,
                          color: item.statusColor,
                        ),
                      ),
                    ],
                  ),
                ),
              ],
            ),

            const SizedBox(height: 12),

            // Book Title & Author
            Text(
              item.bookTitle,
              style: const TextStyle(
                fontSize: 15,
                fontWeight: FontWeight.w800,
                color: AppTheme.dark,
                height: 1.25,
              ),
            ),
            const SizedBox(height: 4),
            Text(
              '${item.bookAuthor} • Kode: ${item.bookCode}',
              style: TextStyle(fontSize: 12, color: Colors.grey.shade600),
            ),

            const SizedBox(height: 12),
            Divider(height: 1, color: Colors.grey.shade200),
            const SizedBox(height: 10),

            // Dates Row
            Wrap(
              spacing: 16,
              runSpacing: 6,
              children: [
                _buildDateBadge(
                  icon: Icons.calendar_today_outlined,
                  label: 'Tgl Booking',
                  value: dateFmt.format(item.borrowDate),
                ),
                _buildDateBadge(
                  icon: Icons.event_available_outlined,
                  label: item.returnDate != null ? 'Dikembalikan' : 'Jatuh Tempo',
                  value: dateFmt.format(item.returnDate ?? item.dueDate),
                  highlight: item.isOverdue,
                ),
              ],
            ),

            if (item.notes.isNotEmpty) ...[
              const SizedBox(height: 10),
              Container(
                width: double.infinity,
                padding: const EdgeInsets.symmetric(horizontal: 10, vertical: 8),
                decoration: BoxDecoration(
                  color: const Color(0xFFF9FAFB),
                  borderRadius: BorderRadius.circular(8),
                  border: Border.all(color: Colors.grey.shade200),
                ),
                child: Row(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Icon(Icons.notes_rounded, size: 15, color: Colors.grey.shade600),
                    const SizedBox(width: 6),
                    Expanded(
                      child: Text(
                        item.notes,
                        maxLines: 2,
                        overflow: TextOverflow.ellipsis,
                        style: TextStyle(fontSize: 11.5, color: Colors.grey.shade700, height: 1.3),
                      ),
                    ),
                  ],
                ),
              ),
            ],

            const SizedBox(height: 8),
            Row(
              mainAxisAlignment: MainAxisAlignment.spaceBetween,
              children: [
                if (item.status == BookingStatus.menungguPersetujuan ||
                    item.status == BookingStatus.siapDiambil ||
                    (item.status == BookingStatus.sedangDipinjam && !item.isOverdue))
                  TextButton.icon(
                    onPressed: () => _confirmCancelBooking(item),
                    icon: const Icon(Icons.cancel_outlined, size: 15, color: Colors.red),
                    label: const Text(
                      'Batalkan',
                      style: TextStyle(fontSize: 11.5, fontWeight: FontWeight.w700, color: Colors.red),
                    ),
                    style: TextButton.styleFrom(
                      padding: const EdgeInsets.symmetric(horizontal: 8, vertical: 4),
                      minimumSize: Size.zero,
                      tapTargetSize: MaterialTapTargetSize.shrinkWrap,
                    ),
                  )
                else
                  const SizedBox.shrink(),
                Text(
                  'Ketuk untuk rincian →',
                  style: TextStyle(
                    fontSize: 11,
                    fontWeight: FontWeight.bold,
                    color: Colors.grey.shade600,
                  ),
                ),
              ],
            ),
          ],
        ),
      ),
    );
  }

  Future<void> _confirmCancelBooking(BookingModel item) async {
    final confirmed = await showDialog<bool>(
      context: context,
      builder: (ctx) => AlertDialog(
        title: const Text('Batalkan Booking?'),
        content: Text('Yakin ingin membatalkan booking "${item.bookTitle}" (${item.bookingCode})?'),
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

    final res = await ApiService.cancelMyBooking(item.id);
    if (!mounted) return;
    final ok = res['status'] == 'success';
    ScaffoldMessenger.of(context).showSnackBar(
      SnackBar(
        content: Text(res['message'] ?? (ok ? 'Booking dibatalkan' : 'Gagal membatalkan booking')),
        backgroundColor: ok ? AppTheme.successGreen : AppTheme.error,
      ),
    );
    if (ok) {
      await _loadBookings();
    }
  }

  Widget _buildDateBadge({
    required IconData icon,
    required String label,
    required String value,
    bool highlight = false,
  }) {
    return Row(
      mainAxisSize: MainAxisSize.min,
      children: [
        Icon(icon, size: 14, color: highlight ? AppTheme.redBrand : Colors.grey.shade600),
        const SizedBox(width: 5),
        Text(
          '$label: ',
          style: TextStyle(fontSize: 11.5, color: Colors.grey.shade600),
        ),
        Text(
          value,
          style: TextStyle(
            fontSize: 11.5,
            fontWeight: FontWeight.bold,
            color: highlight ? AppTheme.redBrand : AppTheme.dark,
          ),
        ),
      ],
    );
  }

  Widget _buildEmptyState() {
    return Container(
      width: double.infinity,
      padding: const EdgeInsets.symmetric(vertical: 40, horizontal: 20),
      decoration: BoxDecoration(
        color: Colors.white,
        borderRadius: BorderRadius.circular(18),
        border: Border.all(color: Colors.grey.shade200),
      ),
      child: Column(
        children: [
          Icon(Icons.inbox_outlined, size: 48, color: Colors.grey.shade400),
          const SizedBox(height: 12),
          const Text(
            'Tidak ada data booking pada status ini',
            style: TextStyle(fontWeight: FontWeight.bold, fontSize: 14, color: AppTheme.dark),
          ),
          const SizedBox(height: 4),
          Text(
            'Pilih filter "Semua" atau ajukan booking buku baru dari katalog.',
            textAlign: TextAlign.center,
            style: TextStyle(fontSize: 12, color: Colors.grey.shade600),
          ),
        ],
      ),
    );
  }

  void _showBookingDetailModal(BookingModel item) {
    final dateFmt = DateFormat('dd MMMM yyyy');

    showModalBottomSheet(
      context: context,
      isScrollControlled: true,
      backgroundColor: Colors.white,
      shape: const RoundedRectangleBorder(
        borderRadius: BorderRadius.vertical(top: Radius.circular(22)),
      ),
      builder: (ctx) {
        return SafeArea(
          child: Padding(
            padding: const EdgeInsets.fromLTRB(20, 14, 20, 24),
            child: SingleChildScrollView(
              child: Column(
                mainAxisSize: MainAxisSize.min,
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Center(
                    child: Container(
                      width: 42,
                      height: 4,
                      decoration: BoxDecoration(
                        color: Colors.grey.shade300,
                        borderRadius: BorderRadius.circular(2),
                      ),
                    ),
                  ),
                  const SizedBox(height: 16),

                  // Status Banner
                  Container(
                    width: double.infinity,
                    padding: const EdgeInsets.all(14),
                    decoration: BoxDecoration(
                      color: item.statusBgColor,
                      borderRadius: BorderRadius.circular(14),
                      border: Border.all(color: item.statusColor.withValues(alpha: 0.4)),
                    ),
                    child: Row(
                      children: [
                        Icon(item.statusIcon, color: item.statusColor, size: 26),
                        const SizedBox(width: 12),
                        Expanded(
                          child: Column(
                            crossAxisAlignment: CrossAxisAlignment.start,
                            children: [
                              Text(
                                item.statusLabel,
                                style: TextStyle(
                                  fontSize: 14,
                                  fontWeight: FontWeight.w900,
                                  color: item.statusColor,
                                ),
                              ),
                              const SizedBox(height: 2),
                              Text(
                                item.statusActionHint,
                                style: TextStyle(
                                  fontSize: 12,
                                  color: item.statusColor.withValues(alpha: 0.9),
                                ),
                              ),
                            ],
                          ),
                        ),
                      ],
                    ),
                  ),

                  const SizedBox(height: 16),
                  Text(
                    item.bookTitle,
                    style: const TextStyle(fontSize: 17, fontWeight: FontWeight.w900, color: AppTheme.dark),
                  ),
                  const SizedBox(height: 4),
                  Text(
                    item.bookAuthor,
                    style: TextStyle(fontSize: 13, color: Colors.grey.shade700),
                  ),

                  const SizedBox(height: 16),
                  _buildDetailRow('Kode Booking', item.bookingCode),
                  _buildDetailRow('Nomor Resi', item.receiptNumber),
                  _buildDetailRow('Kode Buku', item.bookCode),
                  _buildDetailRow('Nama Pemustaka', item.borrowerName),
                  _buildDetailRow('Tanggal Pengajuan / Pinjam', dateFmt.format(item.borrowDate)),
                  _buildDetailRow('Jatuh Tempo Kembali', dateFmt.format(item.dueDate)),
                  if (item.returnDate != null)
                    _buildDetailRow('Tanggal Dikembalikan', dateFmt.format(item.returnDate!)),

                  const SizedBox(height: 12),
                  const Text(
                    'Catatan dari Pustakawan',
                    style: TextStyle(fontSize: 12.5, fontWeight: FontWeight.bold, color: AppTheme.dark),
                  ),
                  const SizedBox(height: 6),
                  Container(
                    width: double.infinity,
                    padding: const EdgeInsets.all(12),
                    decoration: BoxDecoration(
                      color: const Color(0xFFF9FAFB),
                      borderRadius: BorderRadius.circular(10),
                      border: Border.all(color: Colors.grey.shade300),
                    ),
                    child: Text(
                      item.notes.isNotEmpty
                          ? item.notes
                          : 'Belum ada catatan tambahan dari pustakawan.',
                      style: TextStyle(fontSize: 12.5, color: Colors.grey.shade800, height: 1.4),
                    ),
                  ),

                  const SizedBox(height: 18),
                  SizedBox(
                    width: double.infinity,
                    child: ElevatedButton(
                      onPressed: () => Navigator.pop(ctx),
                      style: ElevatedButton.styleFrom(
                        backgroundColor: AppTheme.dark,
                        foregroundColor: Colors.white,
                        padding: const EdgeInsets.symmetric(vertical: 12),
                      ),
                      child: const Text('Tutup Rincian', style: TextStyle(fontWeight: FontWeight.bold)),
                    ),
                  ),
                ],
              ),
            ),
          ),
        );
      },
    );
  }

  Widget _buildDetailRow(String label, String value) {
    return Padding(
      padding: const EdgeInsets.symmetric(vertical: 5),
      child: Row(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          SizedBox(
            width: 145,
            child: Text(
              label,
              style: TextStyle(fontSize: 12.5, color: Colors.grey.shade600),
            ),
          ),
          const Text(': ', style: TextStyle(fontSize: 12.5)),
          Expanded(
            child: Text(
              value,
              style: const TextStyle(fontSize: 12.5, fontWeight: FontWeight.bold, color: AppTheme.dark),
            ),
          ),
        ],
      ),
    );
  }
}

