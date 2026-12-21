import 'dart:convert';
import 'package:flutter/material.dart';
import 'package:intl/intl.dart';
import '../models/book_model.dart';
import '../models/visitor_model.dart';
import '../services/api_service.dart';
import '../services/session_service.dart';
import '../theme/app_theme.dart';
import '../widgets/responsive_layout.dart';
import 'booking_saya_screen.dart';

class BookingBukuScreen extends StatefulWidget {
  final BookModel? initialBook;

  const BookingBukuScreen({super.key, this.initialBook});

  @override
  State<BookingBukuScreen> createState() => _BookingBukuScreenState();
}

class _BookingBukuScreenState extends State<BookingBukuScreen> {
  final _formKey = GlobalKey<FormState>();

  VisitorModel? _visitor;
  List<BookModel> _booksCatalog = [];
  BookModel? _selectedBook;

  final _namaCtrl = TextEditingController();
  final _waCtrl = TextEditingController();
  final _emailCtrl = TextEditingController();
  final _noBukuCtrl = TextEditingController();
  final _judulCtrl = TextEditingController();
  final _pengarangCtrl = TextEditingController();
  final _tahunCtrl = TextEditingController();

  DateTime _borrowDate = DateTime.now();
  DateTime get _returnDate => _borrowDate.add(const Duration(days: 21));

  bool _isLoadingCatalog = true;
  bool _isSubmitting = false;

  @override
  void initState() {
    super.initState();
    if (widget.initialBook != null) {
      _selectedBook = widget.initialBook;
      _noBukuCtrl.text = widget.initialBook!.bookNumber;
      _judulCtrl.text = widget.initialBook!.title;
      _pengarangCtrl.text = widget.initialBook!.author ?? '';
      _tahunCtrl.text = widget.initialBook!.bookYear ?? '';
    }
    _loadSessionAndCatalog();
  }

  Future<void> _loadSessionAndCatalog() async {
    final v = await SessionService.getVisitorSession();
    _visitor = v;

    if (v != null) {
      _namaCtrl.text = v.name;
      _emailCtrl.text = v.email;
      if (v.telepon != null && v.telepon!.isNotEmpty) _waCtrl.text = v.telepon!;
    }

    final catalog = await ApiService.getBooks();
    
    BookModel? matchedBook;
    if (widget.initialBook != null) {
      try {
        matchedBook = catalog.firstWhere(
          (b) => b.id == widget.initialBook!.id || (b.bookNumber.isNotEmpty && b.bookNumber == widget.initialBook!.bookNumber),
          orElse: () => widget.initialBook!,
        );
      } catch (_) {
        matchedBook = widget.initialBook;
      }
    }

    if (mounted) {
      setState(() {
        _booksCatalog = catalog;
        if (matchedBook != null) {
          if (!_booksCatalog.any((b) => b == matchedBook)) {
            _booksCatalog.insert(0, matchedBook);
          }
          _selectedBook = matchedBook;
          _onSelectBook(matchedBook);
        }
        _isLoadingCatalog = false;
      });
    }
  }

  void _onSelectBook(BookModel? book) {
    setState(() {
      _selectedBook = book;
      if (book != null) {
        _noBukuCtrl.text = book.bookNumber;
        _judulCtrl.text = book.title;
        _pengarangCtrl.text = book.author ?? '';
        _tahunCtrl.text = book.bookYear ?? '';
      }
    });
  }

  @override
  void dispose() {
    _namaCtrl.dispose();
    _waCtrl.dispose();
    _emailCtrl.dispose();
    _noBukuCtrl.dispose();
    _judulCtrl.dispose();
    _pengarangCtrl.dispose();
    _tahunCtrl.dispose();
    super.dispose();
  }

  Future<void> _submitBooking() async {
    if (!_formKey.currentState!.validate()) return;

    if (_visitor == null || !_visitor!.hasCheckedIn) {
      _showWarningDialog('Silakan isi Daftar Hadir terlebih dahulu untuk melakukan booking buku.');
      return;
    }

    if (_visitor!.type != 'Internal') {
      _showWarningDialog('Layanan Booking Buku saat ini khusus diperuntukkan bagi Pegawai Internal BPK RI.');
      return;
    }

    if (_selectedBook != null && (_selectedBook!.stock <= 0 || _selectedBook!.status.toLowerCase() == 'dipinjam')) {
      _showWarningDialog('Maaf, buku "${_selectedBook!.title}" saat ini sedang tidak tersedia (stok habis atau sedang dipinjam). Silakan pilih buku lain.');
      return;
    }

    setState(() => _isSubmitting = true);

    final payload = {
      'borrower_name': _namaCtrl.text.trim(),
      'borrower_phone': _waCtrl.text.trim(),
      'borrower_email': _emailCtrl.text.trim(),
      'book_id': _selectedBook?.id ?? 0,
      'book_code': _noBukuCtrl.text.trim(),
      'book_title': _judulCtrl.text.trim(),
    };

    final res = await ApiService.submitBooking(payload);
    setState(() => _isSubmitting = false);

    if (res['status'] == 'success') {
      if (mounted) {
        showDialog(
          context: context,
          builder: (ctx) => AlertDialog(
            title: const Row(
              children: [
                Icon(Icons.check_circle, color: AppTheme.successGreen, size: 28),
                SizedBox(width: 10),
                Expanded(child: Text('Booking Berhasil!')),
              ],
            ),
            content: Column(
              mainAxisSize: MainAxisSize.min,
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Text(res['message'] ?? 'Pengajuan booking buku berhasil.'),
                const SizedBox(height: 12),
                Container(
                  padding: const EdgeInsets.all(12),
                  decoration: BoxDecoration(
                    color: Colors.blue.shade50,
                    borderRadius: BorderRadius.circular(8),
                  ),
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      Text('Tanggal Pinjam: ${DateFormat('dd MMMM yyyy').format(_borrowDate)}',
                          style: const TextStyle(fontWeight: FontWeight.bold, fontSize: 12)),
                      Text('Jatuh Tempo Kembali: ${DateFormat('dd MMMM yyyy').format(_returnDate)}',
                          style: const TextStyle(fontWeight: FontWeight.bold, fontSize: 12, color: AppTheme.dark)),
                      const SizedBox(height: 4),
                      const Text('Maksimal peminjaman 21 hari kalender.',
                          style: TextStyle(fontSize: 11, color: Colors.black54)),
                    ],
                  ),
                ),
              ],
            ),
            actions: [
              TextButton(
                onPressed: () {
                  Navigator.pop(ctx);
                  Navigator.pop(context);
                },
                child: const Text('OK'),
              ),
            ],
          ),
        );
      }
    } else {
      if (mounted) {
        ScaffoldMessenger.of(context).showSnackBar(
          SnackBar(
            content: Text(res['message'] ?? 'Gagal mengajukan booking'),
            backgroundColor: AppTheme.redBrand,
          ),
        );
      }
    }
  }

  void _showWarningDialog(String msg) {
    showDialog(
      context: context,
      builder: (ctx) => AlertDialog(
        title: const Row(
          children: [
            Icon(Icons.warning_amber, color: Colors.orange),
            SizedBox(width: 8),
            Text('Perhatian'),
          ],
        ),
        content: Text(msg),
        actions: [
          TextButton(onPressed: () => Navigator.pop(ctx), child: const Text('Tutup')),
        ],
      ),
    );
  }

  @override
  Widget build(BuildContext context) {
    final isMobile = ResponsiveBreakpoints.isMobile(context);

    return Scaffold(
      backgroundColor: AppTheme.bodyStart,
      appBar: AppBar(
        title: const Text('Booking Buku Perpustakaan'),
        actions: [
          TextButton.icon(
            onPressed: () {
              Navigator.push(
                context,
                MaterialPageRoute(builder: (_) => const BookingSayaScreen()),
              );
            },
            icon: const Icon(Icons.bookmarks_outlined, size: 18, color: Colors.white),
            label: const Text(
              'Booking Saya',
              style: TextStyle(color: Colors.white, fontWeight: FontWeight.bold, fontSize: 12),
            ),
          ),
        ],
      ),
      body: SingleChildScrollView(
        child: Column(
          children: [
            // Top Nav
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

            // 2-Column Layout
            TwoColumnResponsiveLayout(
              infoWidget: _buildInfoSyaratCard(),
              formWidget: _buildFormCard(isMobile),
            ),
          ],
        ),
      ),
    );
  }

  Widget _buildInfoSyaratCard() {
    return Container(
      padding: const EdgeInsets.all(22),
      decoration: BoxDecoration(
        color: const Color(0xFFFEF2F2),
        borderRadius: BorderRadius.circular(20),
        border: Border.all(color: const Color(0xFFFECACA)),
      ),
      child: const Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Row(
            children: [
              Icon(Icons.info_outline, color: AppTheme.maroon, size: 22),
              SizedBox(width: 8),
              Expanded(
                child: Text(
                  'Syarat & Ketentuan Booking',
                  style: TextStyle(color: AppTheme.maroon, fontSize: 16, fontWeight: FontWeight.bold),
                ),
              ),
            ],
          ),
          SizedBox(height: 14),
          Text(
            '1. Hanya untuk pegawai BPK Perwakilan Provinsi Lampung.\n'
            '2. Peminjaman Buku dibatasi maksimal 3 (tiga) buku dalam satu kali periode peminjaman.\n'
            '3. Batas waktu peminjaman yaitu maksimal 21 hari kalender.\n'
            '4. Ketersediaan buku yang ingin dipinjam akan dikonfirmasi oleh petugas perpustakaan melalui nomor WhatsApp Anda.\n'
            '5. Konfirmasi hanya dilayani pada hari dan jam kerja.',
            style: TextStyle(color: Color(0xFF4B5563), fontSize: 12, height: 1.6),
          ),
        ],
      ),
    );
  }

  Widget _buildFormCard(bool isMobile) {
    return Container(
      padding: EdgeInsets.all(isMobile ? 20 : 30),
      decoration: BoxDecoration(
        color: Colors.white,
        borderRadius: BorderRadius.circular(24),
        border: Border.all(color: const Color(0xFFE5E7EB)),
        boxShadow: const [
          BoxShadow(color: Colors.black12, blurRadius: 10, offset: Offset(0, 4)),
        ],
      ),
      child: Form(
        key: _formKey,
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            Row(
              children: [
                const Icon(Icons.book, color: AppTheme.gold, size: 24),
                const SizedBox(width: 10),
                Expanded(
                  child: Text(
                    'Formulir Booking Buku',
                    style: TextStyle(fontSize: isMobile ? 16 : 18, fontWeight: FontWeight.bold, color: AppTheme.dark),
                  ),
                ),
              ],
            ),
            const SizedBox(height: 20),

            // Section: Pilih Buku dari Katalog
            Container(
              padding: const EdgeInsets.all(16),
              decoration: BoxDecoration(
                color: const Color(0xFFFFFBEB),
                borderRadius: BorderRadius.circular(16),
                border: Border.all(color: const Color(0xFFFDE68A)),
              ),
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  const Text(
                    'PILIH BUKU DARI KATALOG PERPUSTAKAAN',
                    style: TextStyle(fontWeight: FontWeight.bold, fontSize: 12, color: AppTheme.dark),
                  ),
                  const SizedBox(height: 4),
                  const Text(
                    'Pilih buku fisik yang sudah terdaftar di katalog atau input manual di bawah:',
                    style: TextStyle(fontSize: 11, color: Color(0xFF6B7280)),
                  ),
                  const SizedBox(height: 12),
                  _isLoadingCatalog
                      ? const Center(child: CircularProgressIndicator())
                      : DropdownButtonFormField<BookModel?>(
                          key: ValueKey('dropdown_book_${_selectedBook?.id}_${_booksCatalog.length}'),
                          isExpanded: true,
                          initialValue: _selectedBook,
                          decoration: const InputDecoration(
                            fillColor: Colors.white,
                            contentPadding: EdgeInsets.symmetric(horizontal: 12, vertical: 10),
                            hintText: '-- Pilih Buku yang Ingin Dipinjam --',
                          ),
                          items: [
                            const DropdownMenuItem<BookModel?>(
                              value: null,
                              child: Text('✏️ Buku Lainnya / Input Manual', style: TextStyle(fontSize: 13, color: Colors.blue)),
                            ),
                            ..._booksCatalog.map((b) {
                              final isAvail = b.stock > 0 && b.status.toLowerCase() != 'dipinjam';
                              return DropdownMenuItem<BookModel?>(
                                value: b,
                                child: Text(
                                  '${b.title} (${b.bookNumber}) ${isAvail ? "[Stok: ${b.stock}]" : "[HABIS / DIPINJAM]"}',
                                  style: TextStyle(
                                    fontSize: 13,
                                    color: isAvail ? Colors.black87 : Colors.red.shade700,
                                    fontWeight: isAvail ? FontWeight.normal : FontWeight.w600,
                                  ),
                                  overflow: TextOverflow.ellipsis,
                                ),
                              );
                            }),
                          ],
                          onChanged: _onSelectBook,
                        ),
                  if (_selectedBook != null) ...[
                    const SizedBox(height: 12),
                    Container(
                      padding: const EdgeInsets.all(10),
                      decoration: BoxDecoration(
                        color: Colors.white,
                        borderRadius: BorderRadius.circular(10),
                        border: Border.all(color: const Color(0xFFFDE68A)),
                      ),
                      child: Row(
                        children: [
                          Container(
                            width: 46,
                            height: 60,
                            decoration: BoxDecoration(
                              color: const Color(0xFFF3F4F6),
                              borderRadius: BorderRadius.circular(6),
                              border: Border.all(color: const Color(0xFFE5E7EB)),
                            ),
                            clipBehavior: Clip.antiAlias,
                            child: _buildSelectedBookCover(_selectedBook!.coverImage),
                          ),
                          const SizedBox(width: 10),
                          Expanded(
                            child: Column(
                              crossAxisAlignment: CrossAxisAlignment.start,
                              children: [
                                Row(
                                  children: [
                                    Expanded(
                                      child: Text(
                                        _selectedBook!.title,
                                        style: const TextStyle(fontWeight: FontWeight.bold, fontSize: 12.5, color: AppTheme.dark),
                                        maxLines: 1,
                                        overflow: TextOverflow.ellipsis,
                                      ),
                                    ),
                                    const SizedBox(width: 6),
                                    Container(
                                      padding: const EdgeInsets.symmetric(horizontal: 6, vertical: 2),
                                      decoration: BoxDecoration(
                                        color: (_selectedBook!.stock > 0 && _selectedBook!.status.toLowerCase() != 'dipinjam')
                                            ? const Color(0xFFDCFCE7)
                                            : const Color(0xFFFEE2E2),
                                        borderRadius: BorderRadius.circular(4),
                                      ),
                                      child: Text(
                                        (_selectedBook!.stock > 0 && _selectedBook!.status.toLowerCase() != 'dipinjam')
                                            ? 'Stok: ${_selectedBook!.stock}'
                                            : 'Stok Habis',
                                        style: TextStyle(
                                          fontSize: 9.5,
                                          fontWeight: FontWeight.bold,
                                          color: (_selectedBook!.stock > 0 && _selectedBook!.status.toLowerCase() != 'dipinjam')
                                              ? const Color(0xFF15803D)
                                              : const Color(0xFFB91C1C),
                                        ),
                                      ),
                                    ),
                                  ],
                                ),
                                const SizedBox(height: 2),
                                Text(
                                  'Pengarang: ${_selectedBook!.author ?? "—"} • No: ${_selectedBook!.bookNumber}',
                                  style: const TextStyle(fontSize: 10.5, color: Color(0xFF6B7280)),
                                  maxLines: 1,
                                  overflow: TextOverflow.ellipsis,
                                ),
                              ],
                            ),
                          ),
                        ],
                      ),
                    ),
                  ],
                ],
              ),
            ),
            const SizedBox(height: 20),

            // Nama Peminjam & Kontak WhatsApp (Row on desktop)
            isMobile
                ? Column(
                    children: [
                      TextFormField(
                        controller: _namaCtrl,
                        decoration: const InputDecoration(labelText: 'NAMA PEMINJAM *', hintText: 'Masukkan nama peminjam'),
                        validator: (v) => v == null || v.trim().isEmpty ? 'Nama peminjam wajib diisi' : null,
                      ),
                      const SizedBox(height: 14),
                      TextFormField(
                        controller: _waCtrl,
                        decoration: const InputDecoration(labelText: 'KONTAK (NO. WHATSAPP) *', hintText: '08xxxxxxxxxx'),
                        keyboardType: TextInputType.phone,
                        validator: (v) => v == null || v.trim().isEmpty ? 'Kontak WhatsApp wajib diisi' : null,
                      ),
                    ],
                  )
                : Row(
                    children: [
                      Expanded(
                        child: TextFormField(
                          controller: _namaCtrl,
                          decoration: const InputDecoration(labelText: 'NAMA PEMINJAM *', hintText: 'Masukkan nama peminjam'),
                          validator: (v) => v == null || v.trim().isEmpty ? 'Nama peminjam wajib diisi' : null,
                        ),
                      ),
                      const SizedBox(width: 16),
                      Expanded(
                        child: TextFormField(
                          controller: _waCtrl,
                          decoration: const InputDecoration(labelText: 'KONTAK (NO. WHATSAPP) *', hintText: '08xxxxxxxxxx'),
                          keyboardType: TextInputType.phone,
                          validator: (v) => v == null || v.trim().isEmpty ? 'Kontak WhatsApp wajib diisi' : null,
                        ),
                      ),
                    ],
                  ),
            const SizedBox(height: 14),

            // Email
            TextFormField(
              controller: _emailCtrl,
              decoration: const InputDecoration(labelText: 'ALAMAT EMAIL *', hintText: 'nama@example.com'),
              keyboardType: TextInputType.emailAddress,
              validator: (v) => v == null || v.trim().isEmpty ? 'Email wajib diisi' : null,
            ),
            const SizedBox(height: 14),

            // No Buku & Judul Buku
            isMobile
                ? Column(
                    children: [
                      TextFormField(
                        controller: _noBukuCtrl,
                        decoration: const InputDecoration(labelText: 'KODE BUKU *', hintText: 'Contoh: 0001'),
                        validator: (v) => v == null || v.trim().isEmpty ? 'No Buku wajib diisi' : null,
                      ),
                      const SizedBox(height: 14),
                      TextFormField(
                        controller: _judulCtrl,
                        decoration: const InputDecoration(labelText: 'JUDUL BUKU *', hintText: 'Masukkan judul buku'),
                        validator: (v) => v == null || v.trim().isEmpty ? 'Judul buku wajib diisi' : null,
                      ),
                    ],
                  )
                : Row(
                    children: [
                      Expanded(
                        child: TextFormField(
                          controller: _noBukuCtrl,
                          decoration: const InputDecoration(labelText: 'KODE BUKU *', hintText: 'Contoh: 0001'),
                          validator: (v) => v == null || v.trim().isEmpty ? 'No Buku wajib diisi' : null,
                        ),
                      ),
                      const SizedBox(width: 16),
                      Expanded(
                        child: TextFormField(
                          controller: _judulCtrl,
                          decoration: const InputDecoration(labelText: 'JUDUL BUKU *', hintText: 'Masukkan judul buku'),
                          validator: (v) => v == null || v.trim().isEmpty ? 'Judul buku wajib diisi' : null,
                        ),
                      ),
                    ],
                  ),
            const SizedBox(height: 14),

            // Pengarang & Tahun
            isMobile
                ? Column(
                    children: [
                      TextFormField(
                        controller: _pengarangCtrl,
                        decoration: const InputDecoration(labelText: 'PENGARANG BUKU', hintText: 'Nama pengarang'),
                      ),
                      const SizedBox(height: 14),
                      TextFormField(
                        controller: _tahunCtrl,
                        decoration: const InputDecoration(labelText: 'TAHUN TERBIT', hintText: 'Contoh: 2024'),
                        keyboardType: TextInputType.number,
                      ),
                    ],
                  )
                : Row(
                    children: [
                      Expanded(
                        child: TextFormField(
                          controller: _pengarangCtrl,
                          decoration: const InputDecoration(labelText: 'PENGARANG BUKU', hintText: 'Nama pengarang'),
                        ),
                      ),
                      const SizedBox(width: 16),
                      Expanded(
                        child: TextFormField(
                          controller: _tahunCtrl,
                          decoration: const InputDecoration(labelText: 'TAHUN TERBIT', hintText: 'Contoh: 2024'),
                          keyboardType: TextInputType.number,
                        ),
                      ),
                    ],
                  ),
            const SizedBox(height: 16),

            // Tanggal Pinjam & Kembali Info
            Container(
              padding: const EdgeInsets.all(14),
              decoration: BoxDecoration(
                color: const Color(0xFFF9FAFB),
                borderRadius: BorderRadius.circular(12),
                border: Border.all(color: const Color(0xFFE5E7EB)),
              ),
              child: Row(
                children: [
                  const Icon(Icons.calendar_today, color: AppTheme.gold, size: 20),
                  const SizedBox(width: 12),
                  Expanded(
                    child: Column(
                      crossAxisAlignment: CrossAxisAlignment.start,
                      children: [
                        Text('Tanggal Pinjam: ${DateFormat('dd MMMM yyyy').format(_borrowDate)}',
                            style: const TextStyle(fontWeight: FontWeight.bold, fontSize: 12)),
                        Text('Jatuh Tempo Kembali: ${DateFormat('dd MMMM yyyy').format(_returnDate)} (21 hari)',
                            style: const TextStyle(fontWeight: FontWeight.bold, fontSize: 12, color: AppTheme.maroon)),
                      ],
                    ),
                  ),
                  TextButton(
                    onPressed: () async {
                      final picked = await showDatePicker(
                        context: context,
                        initialDate: _borrowDate,
                        firstDate: DateTime.now(),
                        lastDate: DateTime.now().add(const Duration(days: 30)),
                      );
                      if (picked != null) setState(() => _borrowDate = picked);
                    },
                    child: const Text('Ubah Tanggal', style: TextStyle(fontSize: 12, fontWeight: FontWeight.bold)),
                  ),
                ],
              ),
            ),
            const SizedBox(height: 24),

            // Submit Button
            SizedBox(
              height: 48,
              child: ElevatedButton(
                onPressed: _isSubmitting ? null : _submitBooking,
                style: ElevatedButton.styleFrom(
                  backgroundColor: AppTheme.dark,
                  foregroundColor: Colors.white,
                  shape: RoundedRectangleBorder(borderRadius: BorderRadius.circular(12)),
                ),
                child: _isSubmitting
                    ? const SizedBox(
                        width: 24,
                        height: 24,
                        child: CircularProgressIndicator(color: Colors.white, strokeWidth: 2.5),
                      )
                    : const FittedBox(
                        fit: BoxFit.scaleDown,
                        child: Row(
                          mainAxisAlignment: MainAxisAlignment.center,
                          children: [
                            Icon(Icons.send, size: 18),
                            SizedBox(width: 8),
                            Text('KIRIM PENGAJUAN PINJAMAN BUKU', style: TextStyle(fontSize: 13, fontWeight: FontWeight.bold)),
                          ],
                        ),
                      ),
              ),
            ),
          ],
        ),
      ),
    );
  }

  Widget _buildSelectedBookCover(String? coverImage) {
    if (coverImage == null || coverImage.isEmpty) {
      return const Icon(Icons.menu_book, color: Color(0xFF9CA3AF), size: 22);
    }
    if (coverImage.startsWith('data:image')) {
      try {
        final base64Str = coverImage.split(',').last;
        final bytes = base64Decode(base64Str);
        return Image.memory(
          bytes,
          fit: BoxFit.cover,
          errorBuilder: (c, e, s) => const Icon(Icons.menu_book, color: Color(0xFF9CA3AF), size: 22),
        );
      } catch (_) {
        return const Icon(Icons.menu_book, color: Color(0xFF9CA3AF), size: 22);
      }
    }
    final resolvedUrl = coverImage.startsWith('http')
        ? coverImage
        : '${ApiService.baseUrl.replaceAll('/api/v1', '')}$coverImage';
    return Image.network(
      resolvedUrl,
      fit: BoxFit.cover,
      errorBuilder: (c, e, s) => const Icon(Icons.menu_book, color: Color(0xFF9CA3AF), size: 22),
    );
  }
}
