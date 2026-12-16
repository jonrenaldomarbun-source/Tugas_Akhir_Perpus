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
  bool _useSampleData = false;
  BookingStatus? _selectedFilter;
  String _userName = 'Pegawai Demo BPK';
  String _userEmail = 'pegawai.demo@bpk.go.id';

  @override
  void initState() {
    super.initState();
    _loadBookings();
  }

  Future<void> _loadBookings() async {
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

    final serverBookings = await ApiService.getMyBookings();
    if (!mounted) return;

    setState(() {
      if (serverBookings.isNotEmpty && !_useSampleData) {
        _bookings = serverBookings;
      } else {
        // Jika belum ada data booking di server atau mode contoh aktif, tampilkan data contoh
        _useSampleData = true;
        _bookings = BookingModel.sampleBookings(
          borrowerName: _userName,
          borrowerEmail: _userEmail,
        );
      }
      _isLoading = false;
    });
  }

  Future<void> _toggleSampleMode(bool value) async {
    setState(() {
      _useSampleData = value;
    });
    await _loadBookings();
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
            padding: const EdgeInsets.only(right: 8),
            child: TextButton.icon(
              onPressed: () {
                Navigator.push(
                  context,
                  MaterialPageRoute(builder: (_) => const BookingBukuScreen()),
                ).then((_) => _loadBookings());
              },
              icon: const Icon(Icons.add_circle_outline, size: 18, color: Colors.white),
              label: Text(
                isMobile ? 'Booking' : 'Ajukan Booking',
                style: const TextStyle(color: Colors.white, fontWeight: FontWeight.bold, fontSize: 12),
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
                // Top back link
                Row(
                  mainAxisAlignment: MainAxisAlignment.spaceBetween,
                  children: [
                    TextButton.icon(
                      onPressed: () => Navigator.pop(context),
                      icon: const Icon(Icons.arrow_back, size: 16, color: Color(0xFF6B7280)),
                      label: const Text(
                        'Kembali ke Beranda',
                        style: TextStyle(color: Color(0xFF6B7280), fontSize: 13, fontWeight: FontWeight.bold),
                      ),
                    ),
                    // Toggle Data Contoh vs Data Server
                    InkWell(
                      onTap: () => _toggleSampleMode(!_useSampleData),
                      borderRadius: BorderRadius.circular(20),
                      child: Container(
                        padding: const EdgeInsets.symmetric(horizontal: 10, vertical: 5),
                        decoration: BoxDecoration(
                          color: _useSampleData ? const Color(0xFFFEF3C7) : const Color(0xFFE0F2FE),
                          borderRadius: BorderRadius.circular(20),
                          border: Border.all(
                            color: _useSampleData ? const Color(0xFFF59E0B) : const Color(0xFF0284C7),
                          ),
                        ),
                        child: Row(
                          mainAxisSize: MainAxisSize.min,
                          children: [
                            Icon(
                              _useSampleData ? Icons.science_outlined : Icons.cloud_done_outlined,
                              size: 14,
                              color: _useSampleData ? const Color(0xFFB45309) : const Color(0xFF0369A1),
                            ),
                            const SizedBox(width: 5),
                            Text(
                              _useSampleData ? 'Data Contoh' : 'Data Server',
                              style: TextStyle(
                                fontSize: 11,
                                fontWeight: FontWeight.bold,
                                color: _useSampleData ? const Color(0xFFB45309) : const Color(0xFF0369A1),
                              ),
                            ),
                          ],
                        ),
                      ),
                    ),
                  ],
                ),
                const SizedBox(height: 8),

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
                                'Tips: Segera ambil buku yang berstatus Siap Diambil agar tidak dibatalkan dan stok dapat dipesan pemustaka lain.',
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
                        label: 'Menunggu Persetujuan',
                        status: BookingStatus.menungguPersetujuan,
                      ),
                      const SizedBox(width: 8),
                      _buildFilterChip(
                        label: 'Siap Diambil',
                        status: BookingStatus.siapDiambil,
                      ),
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
            Align(
              alignment: Alignment.centerRight,
              child: Text(
                'Ketuk untuk rincian →',
                style: TextStyle(
                  fontSize: 11,
                  fontWeight: FontWeight.bold,
                  color: Colors.grey.shade600,
                ),
              ),
            ),
          ],
        ),
      ),
    );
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
                  _buildDetailRow('Kode / Call Number', item.bookCode),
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

