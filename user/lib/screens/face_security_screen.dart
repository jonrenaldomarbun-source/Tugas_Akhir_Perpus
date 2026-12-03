import 'package:flutter/material.dart';
import '../services/api_service.dart';
import '../theme/app_theme.dart';
import 'face_capture_dialog.dart';

/// Halaman manajemen biometrik wajah (pendaftaran, pembaruan, dan penghapusan sesuai UU PDP)
class FaceSecurityScreen extends StatefulWidget {
  const FaceSecurityScreen({super.key});

  @override
  State<FaceSecurityScreen> createState() => _FaceSecurityScreenState();
}

class _FaceSecurityScreenState extends State<FaceSecurityScreen> {
  bool _isLoading = true;
  bool _isSubmitting = false;
  bool _enrolled = false;
  bool _consentAccepted = false;
  String? _statusMessage;
  String? _errorMessage;
  String? _lastVerifiedAt;
  int _sampleCount = 0;

  @override
  void initState() {
    super.initState();
    _loadStatus();
  }

  Future<void> _loadStatus() async {
    setState(() {
      _isLoading = true;
      _errorMessage = null;
    });
    final res = await ApiService.getFaceStatus();
    if (!mounted) return;
    setState(() {
      _isLoading = false;
      if (res['success'] == true && res['data'] is Map<String, dynamic>) {
        final d = res['data'] as Map<String, dynamic>;
        _enrolled = d['enrolled'] == true;
        _sampleCount = (d['sample_count'] ?? 0) as int;
        _lastVerifiedAt = d['last_verified_at']?.toString();
      } else {
        _errorMessage = res['message']?.toString();
      }
    });
  }

  Future<void> _startEnroll() async {
    if (!_consentAccepted) {
      setState(() {
        _errorMessage = 'Silakan centang persetujuan pemrosesan data biometrik terlebih dahulu.';
      });
      return;
    }

    final List<String>? frames = await showDialog<List<String>>(
      context: context,
      barrierDismissible: false,
      builder: (_) => const FaceCaptureDialog(
        title: 'Pendaftaran Wajah Internal',
        instruction:
            'Posisikan wajah di dalam bingkai oval. Sistem akan mengambil 3 sampel wajah secara berurutan.',
        sampleCount: 3,
      ),
    );

    if (frames == null || frames.isEmpty) return;

    setState(() {
      _isSubmitting = true;
      _errorMessage = null;
      _statusMessage = null;
    });

    final res = await ApiService.enrollFace(images: frames, consentAccepted: true);
    if (!mounted) return;
    setState(() => _isSubmitting = false);

    if (res['success'] == true) {
      setState(() {
        _statusMessage = 'Wajah Anda berhasil didaftarkan! Anda kini dapat login dengan wajah.';
      });
      await _loadStatus();
    } else {
      setState(() {
        _errorMessage = res['message']?.toString() ?? 'Pendaftaran wajah gagal.';
      });
    }
  }

  Future<void> _confirmDelete() async {
    final ok = await showDialog<bool>(
      context: context,
      builder: (ctx) => AlertDialog(
        title: const Text('Hapus Data Wajah?'),
        content: const Text(
          'Data template wajah terenkripsi Anda akan dihapus permanen dari sistem (sesuai hak penghapusan UU PDP). Anda tetap dapat login menggunakan email & password.',
        ),
        actions: [
          TextButton(onPressed: () => Navigator.pop(ctx, false), child: const Text('Batal')),
          ElevatedButton(
            style: ElevatedButton.styleFrom(backgroundColor: Colors.red, foregroundColor: Colors.white),
            onPressed: () => Navigator.pop(ctx, true),
            child: const Text('Hapus Permanen'),
          ),
        ],
      ),
    );
    if (ok != true) return;

    setState(() {
      _isSubmitting = true;
      _errorMessage = null;
      _statusMessage = null;
    });

    final res = await ApiService.deleteFace();
    if (!mounted) return;
    setState(() => _isSubmitting = false);

    if (res['success'] == true) {
      setState(() {
        _enrolled = false;
        _consentAccepted = false;
        _statusMessage = 'Data biometrik wajah berhasil dihapus permanen.';
      });
      await _loadStatus();
    } else {
      setState(() => _errorMessage = res['message']?.toString());
    }
  }

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      appBar: AppBar(
        title: const Text(
          'Keamanan Biometrik Wajah',
          style: TextStyle(color: Colors.white, fontWeight: FontWeight.bold),
        ),
        backgroundColor: AppTheme.maroon,
        foregroundColor: Colors.white,
        iconTheme: const IconThemeData(color: Colors.white),
      ),
      body: Center(
        child: ConstrainedBox(
          constraints: const BoxConstraints(maxWidth: 560),
          child: _isLoading
              ? const Center(child: CircularProgressIndicator())
              : ListView(
                  padding: const EdgeInsets.all(20),
                  children: [
                    Card(
                      shape: RoundedRectangleBorder(borderRadius: BorderRadius.circular(16)),
                      child: Padding(
                        padding: const EdgeInsets.all(18),
                        child: Row(
                          children: [
                            CircleAvatar(
                              radius: 26,
                              backgroundColor: _enrolled ? const Color(0xFFDCFCE7) : const Color(0xFFFEF3C7),
                              child: Icon(
                                _enrolled ? Icons.verified_user : Icons.face_retouching_off,
                                color: _enrolled ? const Color(0xFF15803D) : const Color(0xFFB45309),
                                size: 28,
                              ),
                            ),
                            const SizedBox(width: 14),
                            Expanded(
                              child: Column(
                                crossAxisAlignment: CrossAxisAlignment.start,
                                children: [
                                  Text(
                                    _enrolled ? 'Login Wajah Aktif' : 'Wajah Belum Terdaftar',
                                    style: const TextStyle(fontSize: 16, fontWeight: FontWeight.bold),
                                  ),
                                  const SizedBox(height: 4),
                                  Text(
                                    _enrolled
                                        ? 'Tersimpan $_sampleCount sampel terenkripsi. Login terakhir: ${_lastVerifiedAt ?? "Belum pernah"}'
                                        : 'Daftarkan wajah Anda untuk mempercepat login internal.',
                                    style: const TextStyle(fontSize: 12.5, color: Color(0xFF4B5563)),
                                  ),
                                ],
                              ),
                            ),
                          ],
                        ),
                      ),
                    ),
                    const SizedBox(height: 14),
                    if (_statusMessage != null)
                      Container(
                        margin: const EdgeInsets.only(bottom: 12),
                        padding: const EdgeInsets.all(12),
                        decoration: BoxDecoration(
                          color: const Color(0xFFF0FDF4),
                          borderRadius: BorderRadius.circular(10),
                          border: Border.all(color: const Color(0xFF86EFAC)),
                        ),
                        child: Text(_statusMessage!, style: const TextStyle(color: Color(0xFF166534))),
                      ),
                    if (_errorMessage != null)
                      Container(
                        margin: const EdgeInsets.only(bottom: 12),
                        padding: const EdgeInsets.all(12),
                        decoration: BoxDecoration(
                          color: const Color(0xFFFEF2F2),
                          borderRadius: BorderRadius.circular(10),
                          border: Border.all(color: const Color(0xFFFECACA)),
                        ),
                        child: Text(_errorMessage!, style: const TextStyle(color: Color(0xFF991B1B))),
                      ),
                    Container(
                      padding: const EdgeInsets.all(14),
                      decoration: BoxDecoration(
                        color: const Color(0xFFF9FAFB),
                        borderRadius: BorderRadius.circular(12),
                        border: Border.all(color: const Color(0xFFE5E7EB)),
                      ),
                      child: Column(
                        crossAxisAlignment: CrossAxisAlignment.start,
                        children: [
                          const Text(
                            'Persetujuan Data Biometrik (UU PDP No. 27/2022)',
                            style: TextStyle(fontWeight: FontWeight.bold, fontSize: 13.5),
                          ),
                          const SizedBox(height: 6),
                          const Text(
                            '• Foto wajah Anda tidak pernah disimpan; sistem hanya menyimpan template numerik terenkripsi (AES-256).\n'
                            '• Data hanya digunakan untuk verifikasi login internal Portal LION BPK.\n'
                            '• Anda berhak menghapus data wajah ini kapan saja.',
                            style: TextStyle(fontSize: 12.5, color: Color(0xFF4B5563), height: 1.45),
                          ),
                          const SizedBox(height: 8),
                          CheckboxListTile(
                            contentPadding: EdgeInsets.zero,
                            value: _consentAccepted,
                            onChanged: (v) => setState(() => _consentAccepted = v ?? false),
                            title: const Text(
                              'Saya menyetujui pemrosesan data biometrik wajah saya untuk keperluan login.',
                              style: TextStyle(fontSize: 12.5, fontWeight: FontWeight.w600),
                            ),
                          ),
                        ],
                      ),
                    ),
                    const SizedBox(height: 16),
                    ElevatedButton.icon(
                      onPressed: _isSubmitting ? null : _startEnroll,
                      style: ElevatedButton.styleFrom(
                        backgroundColor: AppTheme.maroon,
                        foregroundColor: Colors.white,
                        padding: const EdgeInsets.symmetric(vertical: 14),
                      ),
                      icon: const Icon(Icons.face),
                      label: Text(_isSubmitting
                          ? 'Memproses...'
                          : (_enrolled ? 'Perbarui Data Wajah' : 'Daftarkan Wajah Sekarang')),
                    ),
                    if (_enrolled) ...[
                      const SizedBox(height: 10),
                      OutlinedButton.icon(
                        onPressed: _isSubmitting ? null : _confirmDelete,
                        style: OutlinedButton.styleFrom(
                          foregroundColor: Colors.red.shade700,
                          side: BorderSide(color: Colors.red.shade300),
                          padding: const EdgeInsets.symmetric(vertical: 13),
                        ),
                        icon: const Icon(Icons.delete_forever),
                        label: const Text('Hapus Data Wajah Permanen'),
                      ),
                    ],
                  ],
                ),
        ),
      ),
    );
  }
}

