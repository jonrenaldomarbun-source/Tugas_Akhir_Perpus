import 'dart:typed_data';
import 'package:file_picker/file_picker.dart';
import 'package:flutter/material.dart';
import 'package:intl/intl.dart';
import '../services/api_service.dart';
import '../services/session_service.dart';
import '../theme/app_theme.dart';
import '../widgets/responsive_layout.dart';

class JadwalKunjunganScreen extends StatefulWidget {
  const JadwalKunjunganScreen({super.key});

  @override
  State<JadwalKunjunganScreen> createState() => _JadwalKunjunganScreenState();
}

class _JadwalKunjunganScreenState extends State<JadwalKunjunganScreen> {
  final _formKey = GlobalKey<FormState>();

  final _fullNameCtrl = TextEditingController();
  final _institutionNameCtrl = TextEditingController();
  final _nipCtrl = TextEditingController();
  final _ktpCtrl = TextEditingController();
  final _waCtrl = TextEditingController();
  final _emailCtrl = TextEditingController();

  String _institutionType = 'Perguruan Tinggi';
  final List<String> _institutionOptions = [
    'BPK RI',
    'LSM',
    'Perguruan Tinggi',
    'Sekolah Menengah/Kejuruan',
    'Media',
    'Lainnya',
  ];

  DateTime _visitDate = DateTime.now().add(const Duration(days: 1));
  TimeOfDay _visitTime = const TimeOfDay(hour: 09, minute: 00);

  final Map<String, bool> _visitReasons = {
    'Peminjaman - Pengembalian Buku': false,
    'Membaca Buku / Majalah / Koleksi Cetak lainnya': true,
    'Diskusi / Rapat': false,
    'Mengerjakan Tugas': false,
    'Penelitian': false,
    'Kunjungan Biasa': false,
  };

  bool _isSubmitting = false;
  Uint8List? _letterBytes;
  String? _letterFilename;

  @override
  void initState() {
    super.initState();
    _loadSession();
  }

  Future<void> _loadSession() async {
    final v = await SessionService.getVisitorSession();
    final u = await SessionService.getAuthUser();
    if (!mounted) return;
    if (v != null) {
      _fullNameCtrl.text = v.name;
      _emailCtrl.text = v.email;
      if (v.telepon != null) _waCtrl.text = v.telepon!;
      if (v.instansi != null) _institutionNameCtrl.text = v.instansi!;
      if (v.nip != null) {
        _nipCtrl.text = v.nip!;
        setState(() => _institutionType = 'BPK RI');
      }
      if (v.nomorKtp != null) _ktpCtrl.text = v.nomorKtp!;
    } else if (u != null) {
      _fullNameCtrl.text = u.name;
      _emailCtrl.text = u.email;
      if (u.whatsapp.isNotEmpty) _waCtrl.text = u.whatsapp;
      if (u.institution.isNotEmpty) {
        _institutionNameCtrl.text = u.institution;
      }
      if (u.isInternal) {
        if (u.nipKtp.isNotEmpty) _nipCtrl.text = u.nipKtp;
        setState(() => _institutionType = 'BPK RI');
      }
    }
  }

  @override
  void dispose() {
    _fullNameCtrl.dispose();
    _institutionNameCtrl.dispose();
    _nipCtrl.dispose();
    _ktpCtrl.dispose();
    _waCtrl.dispose();
    _emailCtrl.dispose();
    super.dispose();
  }

  Future<void> _pickVisitLetter() async {
    final files = await FilePicker.pickFiles(
      type: FileType.custom,
      allowedExtensions: ['pdf', 'jpg', 'jpeg', 'png'],
    );
    if (files.isEmpty) return;

    final file = files.first;
    final bytes = await file.xFile.readAsBytes();
    if (bytes.isEmpty) {
      if (mounted) {
        ScaffoldMessenger.of(context).showSnackBar(
          const SnackBar(content: Text('Gagal membaca berkas surat kunjungan')),
        );
      }
      return;
    }

    const maxBytes = 4 * 1024 * 1024; // 4 MB
    if (bytes.length > maxBytes) {
      if (mounted) {
        ScaffoldMessenger.of(context).showSnackBar(
          const SnackBar(
            content: Text('Ukuran berkas maksimal 4 MB'),
            backgroundColor: Colors.orange,
          ),
        );
      }
      return;
    }

    setState(() {
      _letterBytes = bytes;
      _letterFilename = file.name;
    });
  }

  Future<void> _submitVisit() async {
    if (!_formKey.currentState!.validate()) return;

    final selectedReasons = _visitReasons.entries.where((e) => e.value).map((e) => e.key).toList();
    if (selectedReasons.isEmpty) {
      ScaffoldMessenger.of(context).showSnackBar(
        const SnackBar(content: Text('Pilih minimal 1 alasan kunjungan'), backgroundColor: Colors.orange),
      );
      return;
    }

    setState(() => _isSubmitting = true);

    final timeString = '${_visitTime.hour.toString().padLeft(2, '0')}:${_visitTime.minute.toString().padLeft(2, '0')}';

    final payload = {
      'institution_name': _institutionNameCtrl.text.trim(),
      'person_in_charge': _fullNameCtrl.text.trim(),
      'phone': _waCtrl.text.trim(),
      'email': _emailCtrl.text.trim(),
      'total_visitor': 1,
      'visit_date': DateFormat('yyyy-MM-dd').format(_visitDate),
      'time_slot': '$timeString WIB',
      'purpose': selectedReasons.join(', '),
      'room_location': 'Ruang Baca Perpustakaan LION BPK',
    };

    final res = await ApiService.submitVisit(
      payload,
      letterBytes: _letterBytes,
      letterFilename: _letterFilename,
    );
    setState(() => _isSubmitting = false);

    if (res['status'] == 'success') {
      if (mounted) {
        showDialog(
          context: context,
          builder: (ctx) => AlertDialog(
            title: const Row(
              children: [
                Icon(Icons.event_available, color: AppTheme.successGreen, size: 28),
                SizedBox(width: 10),
                Expanded(child: Text('Jadwal Dipesan!')),
              ],
            ),
            content: Text(res['message'] ?? 'Jadwal kunjungan Anda berhasil dibooking! Petugas Humas & TU akan segera menghubungi via WhatsApp.'),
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
          SnackBar(content: Text(res['message'] ?? 'Gagal memproses kunjungan'), backgroundColor: AppTheme.redBrand),
        );
      }
    }
  }

  @override
  Widget build(BuildContext context) {
    final isMobile = ResponsiveBreakpoints.isMobile(context);

    return Scaffold(
      backgroundColor: AppTheme.bodyStart,
      appBar: AppBar(
        title: const Text('Booking Jadwal Kunjungan'),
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
              infoWidget: _buildInfoPengumumanCard(),
              formWidget: _buildFormCard(isMobile),
            ),
          ],
        ),
      ),
    );
  }

  Widget _buildInfoPengumumanCard() {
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
                  'Pengumuman Kunjungan',
                  style: TextStyle(color: AppTheme.maroon, fontSize: 16, fontWeight: FontWeight.bold),
                ),
              ),
            ],
          ),
          SizedBox(height: 14),
          Text(
            'Dalam rangka mendukung kebijakan efisiensi energi dan pengurangan biaya operasional (Inpres No. 1 Tahun 2025 & SE Kepala BPK Perwakilan Lampung No. 1/SE/XVIII.BLP/03/2023), maka penggunaan ruangan perpustakaan berupa kunjungan fisik wajib dilaporkan terlebih dahulu kepada Kepala Subbagian Humas & TU melalui formulir online LION ini.',
            style: TextStyle(color: Color(0xFF4B5563), fontSize: 12, height: 1.5),
          ),
          SizedBox(height: 12),
          Text(
            '• Formulir dapat dimanfaatkan oleh Pegawai dan Non-Pegawai BPK yang berkepentingan.\n'
            '• Konfirmasi dan jadwal kunjungan hanya dilayani pada hari dan jam kerja.',
            style: TextStyle(color: Color(0xFF4B5563), fontSize: 12, height: 1.5),
          ),
        ],
      ),
    );
  }

  Widget _buildFormCard(bool isMobile) {
    final isBpk = _institutionType == 'BPK RI';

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
                const Icon(Icons.calendar_month, color: AppTheme.gold, size: 24),
                const SizedBox(width: 10),
                Expanded(
                  child: Text(
                    'Formulir Booking Jadwal Kunjungan',
                    style: TextStyle(
                      fontSize: isMobile ? 16 : 18,
                      fontWeight: FontWeight.bold,
                      color: AppTheme.dark,
                    ),
                  ),
                ),
              ],
            ),
            const SizedBox(height: 20),

            // Nama Lengkap
            TextFormField(
              controller: _fullNameCtrl,
              decoration: const InputDecoration(labelText: 'NAMA LENGKAP PEMOHON *', hintText: 'Masukkan nama lengkap Anda'),
              validator: (v) => v == null || v.trim().isEmpty ? 'Nama lengkap wajib diisi' : null,
            ),
            const SizedBox(height: 16),

            // Asal Instansi (Radio Wrap / Grid)
            Container(
              padding: const EdgeInsets.all(14),
              decoration: BoxDecoration(
                color: const Color(0xFFF9FAFB),
                borderRadius: BorderRadius.circular(16),
                border: Border.all(color: const Color(0xFFE5E7EB)),
              ),
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  const Text('ASAL INSTANSI *', style: TextStyle(fontSize: 12, fontWeight: FontWeight.bold, color: Color(0xFF374151))),
                  const SizedBox(height: 8),
                  Wrap(
                    spacing: 12,
                    runSpacing: 8,
                    children: _institutionOptions.map((inst) {
                      final isSelected = _institutionType == inst;
                      return ChoiceChip(
                        label: Text(inst, style: TextStyle(fontSize: 12, fontWeight: isSelected ? FontWeight.bold : FontWeight.normal)),
                        selected: isSelected,
                        selectedColor: AppTheme.goldLight,
                        onSelected: (val) {
                          if (val) setState(() => _institutionType = inst);
                        },
                      );
                    }).toList(),
                  ),
                ],
              ),
            ),
            const SizedBox(height: 16),

            // Conditional fields based on institution
            if (isBpk)
              TextFormField(
                controller: _nipCtrl,
                decoration: const InputDecoration(labelText: 'NIP / ID PEGAWAI *', hintText: 'Contoh: 5400xxxxx'),
                validator: (v) => v == null || v.trim().isEmpty ? 'NIP wajib diisi' : null,
              )
            else ...[
              TextFormField(
                controller: _institutionNameCtrl,
                decoration: const InputDecoration(labelText: 'NAMA INSTANSI *', hintText: 'Contoh: Universitas Lampung / Media'),
                validator: (v) => v == null || v.trim().isEmpty ? 'Nama instansi wajib diisi' : null,
              ),
              const SizedBox(height: 16),
              TextFormField(
                controller: _ktpCtrl,
                decoration: const InputDecoration(labelText: 'NOMOR KTP / NIK *', hintText: '16 digit NIK KTP'),
                keyboardType: TextInputType.number,
                validator: (v) => v == null || v.trim().isEmpty ? 'Nomor KTP/NIK wajib diisi' : null,
              ),
            ],
            const SizedBox(height: 16),

            // WhatsApp & Email (Row on desktop)
            isMobile
                ? Column(
                    children: [
                      TextFormField(
                        controller: _waCtrl,
                        decoration: const InputDecoration(labelText: 'NOMOR WHATSAPP / HP *', hintText: '08xxxxxxxxxx'),
                        keyboardType: TextInputType.phone,
                        validator: (v) => v == null || v.trim().isEmpty ? 'Nomor WhatsApp wajib diisi' : null,
                      ),
                      const SizedBox(height: 14),
                      TextFormField(
                        controller: _emailCtrl,
                        decoration: const InputDecoration(labelText: 'ALAMAT EMAIL RESMI *', hintText: 'nama@example.com'),
                        keyboardType: TextInputType.emailAddress,
                        validator: (v) => v == null || v.trim().isEmpty ? 'Email wajib diisi' : null,
                      ),
                    ],
                  )
                : Row(
                    children: [
                      Expanded(
                        child: TextFormField(
                          controller: _waCtrl,
                          decoration: const InputDecoration(labelText: 'NOMOR WHATSAPP / HP *', hintText: '08xxxxxxxxxx'),
                          keyboardType: TextInputType.phone,
                          validator: (v) => v == null || v.trim().isEmpty ? 'Nomor WhatsApp wajib diisi' : null,
                        ),
                      ),
                      const SizedBox(width: 16),
                      Expanded(
                        child: TextFormField(
                          controller: _emailCtrl,
                          decoration: const InputDecoration(labelText: 'ALAMAT EMAIL RESMI *', hintText: 'nama@example.com'),
                          keyboardType: TextInputType.emailAddress,
                          validator: (v) => v == null || v.trim().isEmpty ? 'Email wajib diisi' : null,
                        ),
                      ),
                    ],
                  ),
            const SizedBox(height: 18),

            // Alasan Kunjungan Checkbox Group
            Container(
              padding: const EdgeInsets.all(16),
              decoration: BoxDecoration(
                color: const Color(0xFFF9FAFB),
                borderRadius: BorderRadius.circular(16),
                border: Border.all(color: const Color(0xFFE5E7EB)),
              ),
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  const Text('ALASAN KUNJUNGAN *', style: TextStyle(fontSize: 12, fontWeight: FontWeight.bold, color: Color(0xFF374151))),
                  const SizedBox(height: 2),
                  const Text('Dapat memilih lebih dari satu:', style: TextStyle(fontSize: 11, color: Color(0xFF6B7280))),
                  const SizedBox(height: 10),
                  ..._visitReasons.keys.map((reason) {
                    return CheckboxListTile(
                      value: _visitReasons[reason],
                      title: Text(reason, style: const TextStyle(fontSize: 13, color: AppTheme.dark)),
                      dense: true,
                      activeColor: AppTheme.gold,
                      contentPadding: EdgeInsets.zero,
                      controlAffinity: ListTileControlAffinity.leading,
                      onChanged: (val) {
                        setState(() => _visitReasons[reason] = val ?? false);
                      },
                    );
                  }),
                ],
              ),
            ),
            const SizedBox(height: 18),

            // Tanggal & Jam (Side-by-side or stacked)
            isMobile
                ? Column(
                    children: [
                      _buildDateSelector(),
                      const SizedBox(height: 12),
                      _buildTimeSelector(),
                    ],
                  )
                : Row(
                    children: [
                      Expanded(child: _buildDateSelector()),
                      const SizedBox(width: 16),
                      Expanded(child: _buildTimeSelector()),
                    ],
                  ),
            const SizedBox(height: 18),

            // Upload Surat Kunjungan (PDF/JPG/PNG, maks 4 MB)
            Container(
              padding: const EdgeInsets.all(14),
              decoration: BoxDecoration(
                color: const Color(0xFFF9FAFB),
                borderRadius: BorderRadius.circular(14),
                border: Border.all(
                  color: _letterBytes != null ? AppTheme.successGreen : const Color(0xFFE5E7EB),
                ),
              ),
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  const Text(
                    'SURAT PERMOHONAN KUNJUNGAN (PDF / JPG / PNG)',
                    style: TextStyle(fontSize: 11.5, fontWeight: FontWeight.bold, color: Color(0xFF374151)),
                  ),
                  const SizedBox(height: 4),
                  const Text(
                    'Unggah surat tugas/permohonan resmi (maks. 4 MB) untuk verifikasi persetujuan admin.',
                    style: TextStyle(fontSize: 11, color: Color(0xFF6B7280)),
                  ),
                  const SizedBox(height: 10),
                  Row(
                    children: [
                      Expanded(
                        child: Text(
                          _letterFilename ?? 'Belum ada berkas dipilih',
                          style: TextStyle(
                            fontSize: 12,
                            fontWeight: _letterFilename != null ? FontWeight.w600 : FontWeight.normal,
                            color: _letterFilename != null ? AppTheme.dark : const Color(0xFF6B7280),
                          ),
                          overflow: TextOverflow.ellipsis,
                        ),
                      ),
                      const SizedBox(width: 10),
                      if (_letterBytes != null)
                        IconButton(
                          onPressed: () => setState(() {
                            _letterBytes = null;
                            _letterFilename = null;
                          }),
                          icon: const Icon(Icons.close, size: 18, color: Colors.red),
                          tooltip: 'Hapus berkas',
                        ),
                      OutlinedButton.icon(
                        onPressed: _pickVisitLetter,
                        icon: const Icon(Icons.upload_file_rounded, size: 16),
                        label: Text(_letterBytes != null ? 'Ganti' : 'Pilih Berkas'),
                        style: OutlinedButton.styleFrom(
                          foregroundColor: AppTheme.primary,
                          side: const BorderSide(color: AppTheme.primary),
                          shape: RoundedRectangleBorder(borderRadius: BorderRadius.circular(10)),
                        ),
                      ),
                    ],
                  ),
                ],
              ),
            ),
            const SizedBox(height: 24),

            // Submit Button
            SizedBox(
              height: 48,
              child: ElevatedButton(
                onPressed: _isSubmitting ? null : _submitVisit,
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
                            Icon(Icons.event_available, size: 18),
                            SizedBox(width: 8),
                            Text('BOOKING JADWAL KUNJUNGAN', style: TextStyle(fontSize: 13, fontWeight: FontWeight.bold)),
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

  Widget _buildDateSelector() {
    return Container(
      padding: const EdgeInsets.all(12),
      decoration: BoxDecoration(
        color: Colors.white,
        borderRadius: BorderRadius.circular(12),
        border: Border.all(color: const Color(0xFFD1D5DB)),
      ),
      child: Row(
        children: [
          const Icon(Icons.calendar_today, color: AppTheme.gold, size: 20),
          const SizedBox(width: 10),
          Expanded(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                const Text('TANGGAL KUNJUNGAN', style: TextStyle(fontSize: 10, fontWeight: FontWeight.bold, color: Colors.black54)),
                Text(DateFormat('dd MMMM yyyy').format(_visitDate), style: const TextStyle(fontSize: 13, fontWeight: FontWeight.bold, color: AppTheme.dark)),
              ],
            ),
          ),
          TextButton(
            onPressed: () async {
              final picked = await showDatePicker(
                context: context,
                initialDate: _visitDate,
                firstDate: DateTime.now(),
                lastDate: DateTime.now().add(const Duration(days: 60)),
              );
              if (picked != null) setState(() => _visitDate = picked);
            },
            child: const Text('Pilih', style: TextStyle(fontSize: 12, fontWeight: FontWeight.bold)),
          ),
        ],
      ),
    );
  }

  Widget _buildTimeSelector() {
    return Container(
      padding: const EdgeInsets.all(12),
      decoration: BoxDecoration(
        color: Colors.white,
        borderRadius: BorderRadius.circular(12),
        border: Border.all(color: const Color(0xFFD1D5DB)),
      ),
      child: Row(
        children: [
          const Icon(Icons.access_time, color: AppTheme.gold, size: 20),
          const SizedBox(width: 10),
          Expanded(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                const Text('JAM RENCANA KUNJUNGAN', style: TextStyle(fontSize: 10, fontWeight: FontWeight.bold, color: Colors.black54)),
                Text('${_visitTime.hour.toString().padLeft(2, '0')}:${_visitTime.minute.toString().padLeft(2, '0')} WIB', style: const TextStyle(fontSize: 13, fontWeight: FontWeight.bold, color: AppTheme.dark)),
              ],
            ),
          ),
          TextButton(
            onPressed: () async {
              final picked = await showTimePicker(
                context: context,
                initialTime: _visitTime,
              );
              if (picked != null) setState(() => _visitTime = picked);
            },
            child: const Text('Pilih', style: TextStyle(fontSize: 12, fontWeight: FontWeight.bold)),
          ),
        ],
      ),
    );
  }
}
