import 'package:flutter/material.dart';
import '../models/visitor_model.dart';
import '../services/api_service.dart';
import '../services/session_service.dart';
import '../theme/app_theme.dart';
import '../widgets/responsive_layout.dart';

class DaftarHadirScreen extends StatefulWidget {
  final String type; // 'Internal' or 'Eksternal'
  final VoidCallback? onCheckInSuccess;

  const DaftarHadirScreen({
    super.key,
    required this.type,
    this.onCheckInSuccess,
  });

  @override
  State<DaftarHadirScreen> createState() => _DaftarHadirScreenState();
}

class _DaftarHadirScreenState extends State<DaftarHadirScreen> {
  final _formKeyInternal = GlobalKey<FormState>();
  final _formKeyEksternal = GlobalKey<FormState>();

  // Internal Controllers
  final _namaInternalCtrl = TextEditingController();
  final _nipCtrl = TextEditingController();
  String _unitKerjaSelected = 'Bidang Pemeriksaan Lampung I';
  final _emailInternalCtrl = TextEditingController();

  final List<String> _unitKerjaOptions = [
    'Bidang Pemeriksaan Lampung I',
    'Bidang Pemeriksaan Lampung II',
    'Subbagian Humas dan TU Kepala Perwakilan',
    'Subbagian SDM',
    'Subbagian Keuangan',
    'Subbagian Hukum',
    'Subbagian Umum dan TI',
  ];

  // Eksternal Controllers
  final _namaEksternalCtrl = TextEditingController();
  final _ktpCtrl = TextEditingController();
  final _instansiCtrl = TextEditingController();
  final _emailEksternalCtrl = TextEditingController();
  final _teleponCtrl = TextEditingController();

  bool _isLoading = false;

  @override
  void dispose() {
    _namaInternalCtrl.dispose();
    _nipCtrl.dispose();
    _emailInternalCtrl.dispose();
    _namaEksternalCtrl.dispose();
    _ktpCtrl.dispose();
    _instansiCtrl.dispose();
    _emailEksternalCtrl.dispose();
    _teleponCtrl.dispose();
    super.dispose();
  }

  Future<void> _submitInternal() async {
    if (!_formKeyInternal.currentState!.validate()) return;
    setState(() => _isLoading = true);

    final payload = {
      'visitor_name': _namaInternalCtrl.text.trim(),
      'visitor_type': 'internal',
      'nip_nik': _nipCtrl.text.trim(),
      'institution': _unitKerjaSelected,
      'verification_method': 'manual',
      'gate_location': 'Portal User - Resepsionis TU',
    };

    final res = await ApiService.submitAttendance(payload);
    setState(() => _isLoading = false);

    if (res['status'] == 'success') {
      final visitor = VisitorModel(
        hasCheckedIn: true,
        type: 'Internal',
        name: _namaInternalCtrl.text.trim(),
        email: _emailInternalCtrl.text.trim(),
        nip: _nipCtrl.text.trim(),
        unitKerja: _unitKerjaSelected,
        checkInTime: DateTime.now().toString(),
      );
      await SessionService.saveVisitorSession(visitor);

      if (widget.onCheckInSuccess != null) {
        widget.onCheckInSuccess!();
      }

      if (mounted) {
        ScaffoldMessenger.of(context).showSnackBar(
          SnackBar(
            content: Text(res['message'] ?? 'Daftar hadir Internal berhasil disimpan! Selamat datang di LION BPK.'),
            backgroundColor: AppTheme.successGreen,
          ),
        );
        Navigator.pop(context, true);
      }
    } else {
      if (mounted) {
        ScaffoldMessenger.of(context).showSnackBar(
          SnackBar(
            content: Text(res['message'] ?? 'Gagal menyimpan daftar hadir Internal'),
            backgroundColor: AppTheme.redBrand,
          ),
        );
      }
    }
  }

  Future<void> _submitEksternal() async {
    if (!_formKeyEksternal.currentState!.validate()) return;
    setState(() => _isLoading = true);

    final payload = {
      'visitor_name': _namaEksternalCtrl.text.trim(),
      'visitor_type': 'external',
      'nip_nik': _ktpCtrl.text.trim(),
      'institution': _instansiCtrl.text.trim(),
      'verification_method': 'manual',
      'gate_location': 'Portal User - Resepsionis TU',
    };

    final res = await ApiService.submitAttendance(payload);
    setState(() => _isLoading = false);

    if (res['status'] == 'success') {
      final visitor = VisitorModel(
        hasCheckedIn: true,
        type: 'Eksternal',
        name: _namaEksternalCtrl.text.trim(),
        email: _emailEksternalCtrl.text.trim(),
        nomorKtp: _ktpCtrl.text.trim(),
        instansi: _instansiCtrl.text.trim(),
        telepon: _teleponCtrl.text.trim(),
        checkInTime: DateTime.now().toString(),
      );
      await SessionService.saveVisitorSession(visitor);

      if (widget.onCheckInSuccess != null) {
        widget.onCheckInSuccess!();
      }

      if (mounted) {
        ScaffoldMessenger.of(context).showSnackBar(
          SnackBar(
            content: Text(res['message'] ?? 'Daftar hadir Eksternal berhasil disimpan! Selamat datang di LION BPK.'),
            backgroundColor: AppTheme.successGreen,
          ),
        );
        Navigator.pop(context, true);
      }
    } else {
      if (mounted) {
        ScaffoldMessenger.of(context).showSnackBar(
          SnackBar(
            content: Text(res['message'] ?? 'Gagal menyimpan daftar hadir Eksternal'),
            backgroundColor: AppTheme.redBrand,
          ),
        );
      }
    }
  }

  @override
  Widget build(BuildContext context) {
    final isInternal = widget.type == 'Internal';
    final isMobile = ResponsiveBreakpoints.isMobile(context);

    return Scaffold(
      backgroundColor: AppTheme.bodyStart,
      appBar: AppBar(
        title: Text(isInternal ? 'Daftar Hadir Internal BPK' : 'Daftar Hadir Eksternal / Tamu'),
      ),
      body: SingleChildScrollView(
        child: ResponsiveContainer(
          maxWidth: 780,
          padding: EdgeInsets.symmetric(horizontal: isMobile ? 12 : 24, vertical: 16),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              // Kembali button
              Align(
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
              const SizedBox(height: 16),

              // Main Form Card
              Container(
                padding: EdgeInsets.all(isMobile ? 16 : 32),
                decoration: BoxDecoration(
                  color: Colors.white,
                  borderRadius: BorderRadius.circular(24),
                  border: Border.all(color: const Color(0xFFE5E7EB)),
                  boxShadow: const [
                    BoxShadow(color: Colors.black12, blurRadius: 10, offset: Offset(0, 4)),
                  ],
                ),
                child: isInternal ? _buildInternalForm() : _buildEksternalForm(),
              ),
            ],
          ),
        ),
      ),
    );
  }

  Widget _buildInternalForm() {
    final isMobile = ResponsiveBreakpoints.isMobile(context);

    return Form(
      key: _formKeyInternal,
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          // Header Card
          Container(
            padding: const EdgeInsets.all(16),
            decoration: BoxDecoration(
              color: AppTheme.dark,
              borderRadius: BorderRadius.circular(16),
            ),
            child: Row(
              children: [
                Container(
                  width: 38,
                  height: 38,
                  decoration: BoxDecoration(
                    color: Colors.white,
                    borderRadius: BorderRadius.circular(10),
                  ),
                  padding: const EdgeInsets.all(4),
                  child: Image.asset(
                    'assets/images/bpk.png',
                    fit: BoxFit.contain,
                    errorBuilder: (c, e, s) => const Icon(Icons.business, color: AppTheme.gold, size: 26),
                  ),
                ),
                const SizedBox(width: 12),
                const Expanded(
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      Text(
                        'Daftar Hadir Internal BPK',
                        style: TextStyle(color: Colors.white, fontSize: 15, fontWeight: FontWeight.bold),
                      ),
                      Text(
                        'Pegawai BPK Perwakilan Provinsi Lampung',
                        style: TextStyle(color: Colors.white70, fontSize: 11),
                      ),
                    ],
                  ),
                ),
              ],
            ),
          ),
          const SizedBox(height: 20),

          // Nama Lengkap
          TextFormField(
            controller: _namaInternalCtrl,
            decoration: const InputDecoration(
              labelText: 'NAMA LENGKAP *',
              hintText: 'Masukkan nama lengkap pegawai',
              prefixIcon: Icon(Icons.person, color: AppTheme.gold),
            ),
            validator: (v) => v == null || v.trim().isEmpty ? 'Nama lengkap wajib diisi' : null,
          ),
          const SizedBox(height: 14),

          // NIP & Unit Kerja (Row on desktop, Column on mobile)
          isMobile
              ? Column(
                  children: [
                    TextFormField(
                      controller: _nipCtrl,
                      decoration: const InputDecoration(
                        labelText: 'NIP *',
                        hintText: 'Masukkan NIP pegawai',
                        prefixIcon: Icon(Icons.badge, color: AppTheme.gold),
                      ),
                      validator: (v) => v == null || v.trim().isEmpty ? 'NIP wajib diisi' : null,
                    ),
                    const SizedBox(height: 14),
                    DropdownButtonFormField<String>(
                      initialValue: _unitKerjaSelected,
                      isExpanded: true,
                      decoration: const InputDecoration(
                        labelText: 'UNIT KERJA *',
                        prefixIcon: Icon(Icons.work_outline, color: AppTheme.gold),
                      ),
                      items: _unitKerjaOptions.map((item) {
                        return DropdownMenuItem<String>(
                          value: item,
                          child: Text(item, style: const TextStyle(fontSize: 12), overflow: TextOverflow.ellipsis),
                        );
                      }).toList(),
                      onChanged: (val) {
                        if (val != null) setState(() => _unitKerjaSelected = val);
                      },
                    ),
                  ],
                )
              : Row(
                  children: [
                    Expanded(
                      flex: 1,
                      child: TextFormField(
                        controller: _nipCtrl,
                        decoration: const InputDecoration(
                          labelText: 'NIP *',
                          hintText: 'Masukkan NIP pegawai',
                          prefixIcon: Icon(Icons.badge, color: AppTheme.gold),
                        ),
                        validator: (v) => v == null || v.trim().isEmpty ? 'NIP wajib diisi' : null,
                      ),
                    ),
                    const SizedBox(width: 16),
                    Expanded(
                      flex: 1,
                      child: DropdownButtonFormField<String>(
                        initialValue: _unitKerjaSelected,
                        isExpanded: true,
                        decoration: const InputDecoration(
                          labelText: 'UNIT KERJA *',
                          prefixIcon: Icon(Icons.work_outline, color: AppTheme.gold),
                        ),
                        items: _unitKerjaOptions.map((item) {
                          return DropdownMenuItem<String>(
                            value: item,
                            child: Text(item, style: const TextStyle(fontSize: 13), overflow: TextOverflow.ellipsis),
                          );
                        }).toList(),
                        onChanged: (val) {
                          if (val != null) setState(() => _unitKerjaSelected = val);
                        },
                      ),
                    ),
                  ],
                ),
          const SizedBox(height: 14),

          // Email
          TextFormField(
            controller: _emailInternalCtrl,
            decoration: const InputDecoration(
              labelText: 'ALAMAT EMAIL RESMI BPK *',
              hintText: 'nama@bpk.go.id',
              prefixIcon: Icon(Icons.email, color: AppTheme.gold),
            ),
            keyboardType: TextInputType.emailAddress,
            validator: (v) {
              if (v == null || v.trim().isEmpty) return 'Email wajib diisi';
              if (!v.contains('@')) return 'Format email tidak valid';
              return null;
            },
          ),
          const SizedBox(height: 24),

          // Submit Button
          SizedBox(
            height: 48,
            child: ElevatedButton(
              onPressed: _isLoading ? null : _submitInternal,
              style: ElevatedButton.styleFrom(
                backgroundColor: AppTheme.dark,
                foregroundColor: Colors.white,
                shape: RoundedRectangleBorder(borderRadius: BorderRadius.circular(12)),
              ),
              child: _isLoading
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
                          Icon(Icons.check_circle_outline, size: 20),
                          SizedBox(width: 8),
                          Text('SIMPAN DAFTAR HADIR INTERNAL', style: TextStyle(fontSize: 13, fontWeight: FontWeight.bold)),
                        ],
                      ),
                    ),
            ),
          ),
        ],
      ),
    );
  }

  Widget _buildEksternalForm() {
    final isMobile = ResponsiveBreakpoints.isMobile(context);

    return Form(
      key: _formKeyEksternal,
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          // Header Card
          Container(
            padding: const EdgeInsets.all(16),
            decoration: BoxDecoration(
              color: AppTheme.maroon,
              borderRadius: BorderRadius.circular(16),
            ),
            child: const Row(
              children: [
                Icon(Icons.groups, color: Colors.white, size: 28),
                SizedBox(width: 12),
                Expanded(
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      Text(
                        'Daftar Hadir Eksternal / Tamu',
                        style: TextStyle(color: Colors.white, fontSize: 15, fontWeight: FontWeight.bold),
                      ),
                      Text(
                        'Pengunjung Umum & Non-Pegawai BPK',
                        style: TextStyle(color: Colors.white70, fontSize: 11),
                      ),
                    ],
                  ),
                ),
              ],
            ),
          ),
          const SizedBox(height: 20),

          // Nama Lengkap
          TextFormField(
            controller: _namaEksternalCtrl,
            decoration: const InputDecoration(
              labelText: 'NAMA LENGKAP PENGUNJUNG *',
              hintText: 'Masukkan nama lengkap Anda',
              prefixIcon: Icon(Icons.person, color: AppTheme.maroon),
            ),
            validator: (v) => v == null || v.trim().isEmpty ? 'Nama lengkap wajib diisi' : null,
          ),
          const SizedBox(height: 14),

          // NIK / KTP & Instansi
          isMobile
              ? Column(
                  children: [
                    TextFormField(
                      controller: _ktpCtrl,
                      decoration: const InputDecoration(
                        labelText: 'NOMOR KTP / NIK *',
                        hintText: '16 digit NIK',
                        prefixIcon: Icon(Icons.credit_card, color: AppTheme.maroon),
                      ),
                      keyboardType: TextInputType.number,
                      validator: (v) => v == null || v.trim().isEmpty ? 'Nomor KTP/NIK wajib diisi' : null,
                    ),
                    const SizedBox(height: 14),
                    TextFormField(
                      controller: _instansiCtrl,
                      decoration: const InputDecoration(
                        labelText: 'ASAL INSTANSI / KAMPUS / LEMBAGA *',
                        hintText: 'Contoh: Universitas Lampung / Umum',
                        prefixIcon: Icon(Icons.domain, color: AppTheme.maroon),
                      ),
                      validator: (v) => v == null || v.trim().isEmpty ? 'Instansi wajib diisi' : null,
                    ),
                  ],
                )
              : Row(
                  children: [
                    Expanded(
                      child: TextFormField(
                        controller: _ktpCtrl,
                        decoration: const InputDecoration(
                          labelText: 'NOMOR KTP / NIK *',
                          hintText: '16 digit NIK',
                          prefixIcon: Icon(Icons.credit_card, color: AppTheme.maroon),
                        ),
                        keyboardType: TextInputType.number,
                        validator: (v) => v == null || v.trim().isEmpty ? 'Nomor KTP/NIK wajib diisi' : null,
                      ),
                    ),
                    const SizedBox(width: 16),
                    Expanded(
                      child: TextFormField(
                        controller: _instansiCtrl,
                        decoration: const InputDecoration(
                          labelText: 'ASAL INSTANSI / KAMPUS / UMUM *',
                          hintText: 'Contoh: Universitas Lampung',
                          prefixIcon: Icon(Icons.domain, color: AppTheme.maroon),
                        ),
                        validator: (v) => v == null || v.trim().isEmpty ? 'Instansi wajib diisi' : null,
                      ),
                    ),
                  ],
                ),
          const SizedBox(height: 14),

          // Email & Telepon
          isMobile
              ? Column(
                  children: [
                    TextFormField(
                      controller: _emailEksternalCtrl,
                      decoration: const InputDecoration(
                        labelText: 'ALAMAT EMAIL *',
                        hintText: 'nama@example.com',
                        prefixIcon: Icon(Icons.email, color: AppTheme.maroon),
                      ),
                      keyboardType: TextInputType.emailAddress,
                      validator: (v) {
                        if (v == null || v.trim().isEmpty) return 'Email wajib diisi';
                        if (!v.contains('@')) return 'Format email tidak valid';
                        return null;
                      },
                    ),
                    const SizedBox(height: 14),
                    TextFormField(
                      controller: _teleponCtrl,
                      decoration: const InputDecoration(
                        labelText: 'NOMOR WHATSAPP / HP *',
                        hintText: '08xxxxxxxxxx',
                        prefixIcon: Icon(Icons.phone_android, color: AppTheme.maroon),
                      ),
                      keyboardType: TextInputType.phone,
                      validator: (v) => v == null || v.trim().isEmpty ? 'Nomor WhatsApp wajib diisi' : null,
                    ),
                  ],
                )
              : Row(
                  children: [
                    Expanded(
                      child: TextFormField(
                        controller: _emailEksternalCtrl,
                        decoration: const InputDecoration(
                          labelText: 'ALAMAT EMAIL *',
                          hintText: 'nama@example.com',
                          prefixIcon: Icon(Icons.email, color: AppTheme.maroon),
                        ),
                        keyboardType: TextInputType.emailAddress,
                        validator: (v) {
                          if (v == null || v.trim().isEmpty) return 'Email wajib diisi';
                          if (!v.contains('@')) return 'Format email tidak valid';
                          return null;
                        },
                      ),
                    ),
                    const SizedBox(width: 16),
                    Expanded(
                      child: TextFormField(
                        controller: _teleponCtrl,
                        decoration: const InputDecoration(
                          labelText: 'NOMOR WHATSAPP / HP *',
                          hintText: '08xxxxxxxxxx',
                          prefixIcon: Icon(Icons.phone_android, color: AppTheme.maroon),
                        ),
                        keyboardType: TextInputType.phone,
                        validator: (v) => v == null || v.trim().isEmpty ? 'Nomor WhatsApp wajib diisi' : null,
                      ),
                    ),
                  ],
                ),
          const SizedBox(height: 24),

          // Submit Button
          SizedBox(
            height: 48,
            child: ElevatedButton(
              onPressed: _isLoading ? null : _submitEksternal,
              style: ElevatedButton.styleFrom(
                backgroundColor: AppTheme.maroon,
                foregroundColor: Colors.white,
                shape: RoundedRectangleBorder(borderRadius: BorderRadius.circular(12)),
              ),
              child: _isLoading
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
                          Icon(Icons.check_circle_outline, size: 20),
                          SizedBox(width: 8),
                          Text('SIMPAN DAFTAR HADIR EKSTERNAL', style: TextStyle(fontSize: 13, fontWeight: FontWeight.bold)),
                        ],
                      ),
                    ),
            ),
          ),
        ],
      ),
    );
  }
}
