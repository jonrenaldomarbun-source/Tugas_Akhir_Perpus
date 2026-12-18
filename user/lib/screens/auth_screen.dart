import 'dart:async';
import 'dart:convert';
import 'package:flutter/material.dart';
import 'package:http/http.dart' as http;
import 'package:url_launcher/url_launcher.dart';
import '../services/api_service.dart';
import '../theme/app_theme.dart';
import 'face_capture_dialog.dart';
import 'home_screen.dart';

class AuthScreen extends StatefulWidget {
  const AuthScreen({super.key});

  @override
  State<AuthScreen> createState() => _AuthScreenState();
}

class _AuthScreenState extends State<AuthScreen> {
  // 'external' | 'internal'
  String _userType = 'external';
  bool _isRegisterMode = false;
  bool _isLoading = false;
  bool _obscurePassword = true;
  bool _obscureConfirm = true;

  String? _errorMessage;
  List<String> _errorDetails = [];
  String? _successMessage;
  String? _devVerifyUrl;
  bool _needsEmailVerification = false;
  bool _isResendingVerification = false;

  final _formKey = GlobalKey<FormState>();
  final _nameCtrl = TextEditingController();
  final _emailCtrl = TextEditingController();
  final _nipCtrl = TextEditingController();
  final _unitKerjaCtrl = TextEditingController();
  final _phoneCtrl = TextEditingController();
  final _passwordCtrl = TextEditingController();
  final _confirmPasswordCtrl = TextEditingController();

  @override
  void dispose() {
    _nameCtrl.dispose();
    _emailCtrl.dispose();
    _nipCtrl.dispose();
    _unitKerjaCtrl.dispose();
    _phoneCtrl.dispose();
    _passwordCtrl.dispose();
    _confirmPasswordCtrl.dispose();
    super.dispose();
  }

  void _switchUserType(String type) {
    if (_userType == type) return;
    setState(() {
      _userType = type;
      _errorMessage = null;
      _errorDetails = [];
      _successMessage = null;
      _needsEmailVerification = false;
    });
  }

  void _toggleMode() {
    setState(() {
      _isRegisterMode = !_isRegisterMode;
      _errorMessage = null;
      _errorDetails = [];
      _successMessage = null;
      _needsEmailVerification = false;
    });
  }

  Future<void> _submit() async {
    if (!_formKey.currentState!.validate()) return;

    setState(() {
      _isLoading = true;
      _errorMessage = null;
      _errorDetails = [];
      _successMessage = null;
      _needsEmailVerification = false;
    });

    Map<String, dynamic> res;
    if (_userType == 'internal') {
      if (_isRegisterMode) {
        res = await ApiService.registerInternal(
          fullName: _nameCtrl.text.trim(),
          email: _emailCtrl.text.trim(),
          nip: _nipCtrl.text.trim(),
          unitKerja: _unitKerjaCtrl.text.trim(),
          password: _passwordCtrl.text,
          confirmPassword: _confirmPasswordCtrl.text,
        );
      } else {
        res = await ApiService.loginInternal(
          email: _emailCtrl.text.trim(),
          password: _passwordCtrl.text,
        );
      }
    } else {
      if (_isRegisterMode) {
        res = await ApiService.registerExternal(
          fullName: _nameCtrl.text.trim(),
          email: _emailCtrl.text.trim(),
          phone: _phoneCtrl.text.trim(),
          password: _passwordCtrl.text,
          confirmPassword: _confirmPasswordCtrl.text,
        );
      } else {
        res = await ApiService.loginExternal(
          email: _emailCtrl.text.trim(),
          password: _passwordCtrl.text,
        );
      }
    }

    if (!mounted) return;
    setState(() => _isLoading = false);

    if (res['success'] == true) {
      if (_isRegisterMode) {
        final data = res['data'];
        final devUrl = (data is Map<String, dynamic>) ? (data['dev_verify_url'] ?? '').toString() : '';
        setState(() {
          _successMessage = (res['message'] ??
                  (_userType == 'internal'
                      ? 'Registrasi berhasil! Silakan verifikasi akun internal Anda sebelum login.'
                      : 'Registrasi berhasil! Silakan cek kotak masuk atau folder spam email Anda untuk verifikasi sebelum login.'))
              .toString();
          _devVerifyUrl = (_userType == 'internal' && devUrl.isNotEmpty) ? devUrl : null;
          _isRegisterMode = false;
          _passwordCtrl.clear();
          _confirmPasswordCtrl.clear();
        });
      } else {
        _goToHome();
      }
    } else {
      final rawErrs = res['errors'];
      final List<String> details = [];
      if (rawErrs is List) {
        for (final item in rawErrs) {
          details.add(item.toString());
        }
      } else if (rawErrs is String && rawErrs.isNotEmpty) {
        details.add(rawErrs);
      }
      final msg = (res['message'] ?? 'Autentikasi gagal').toString();
      setState(() {
        _errorMessage = msg;
        _errorDetails = details;
        _needsEmailVerification = !_isRegisterMode && msg.toLowerCase().contains('belum diverifikasi');
      });
    }
  }

  Future<void> _loginWithFace() async {
    final email = _emailCtrl.text.trim();

    setState(() {
      _isLoading = true;
      _errorMessage = null;
      _errorDetails = [];
      _successMessage = null;
    });

    final chRes = await ApiService.getFaceChallenge();
    if (!mounted) return;
    if (chRes['success'] != true || chRes['data'] is! Map<String, dynamic>) {
      setState(() {
        _isLoading = false;
        _errorMessage = (chRes['message'] ?? 'Gagal memulai sesi verifikasi wajah. Gunakan password.').toString();
      });
      return;
    }

    final chData = chRes['data'] as Map<String, dynamic>;
    final challengeToken = (chData['challenge_token'] ?? '').toString();
    final instruction = (chData['instruction'] ?? 'Hadapkan wajah ke kamera.').toString();

    setState(() => _isLoading = false);

    final List<String>? frames = await showDialog<List<String>>(
      context: context,
      barrierDismissible: false,
      builder: (_) => FaceCaptureDialog(
        title: 'Login dengan Wajah',
        instruction: instruction,
        sampleCount: 3,
      ),
    );

    if (frames == null || frames.isEmpty || !mounted) return;

    setState(() {
      _isLoading = true;
      _errorMessage = null;
    });

    final loginRes = await ApiService.loginInternalWithFace(
      email: email,
      images: frames,
      challengeToken: challengeToken,
    );

    if (!mounted) return;
    setState(() => _isLoading = false);

    if (loginRes['success'] == true) {
      _goToHome();
    } else {
      setState(() {
        _errorMessage = (loginRes['message'] ?? 'Login wajah gagal. Silakan gunakan password.').toString();
      });
    }
  }

  Future<void> _resendVerification() async {
    final email = _emailCtrl.text.trim();
    if (email.isEmpty) {
      setState(() {
        _errorMessage = 'Masukkan alamat email terlebih dahulu.';
        _errorDetails = [];
      });
      return;
    }

    setState(() => _isResendingVerification = true);
    final res = await ApiService.resendVerification(
      email: email,
      userType: _userType,
    );
    if (!mounted) return;
    setState(() => _isResendingVerification = false);

    if (res['success'] == true) {
      final data = res['data'];
      final devUrl = (data is Map<String, dynamic>) ? (data['dev_verify_url'] ?? '').toString() : '';
      setState(() {
        _errorMessage = null;
        _errorDetails = [];
        _needsEmailVerification = false;
        _successMessage = (res['message'] ??
                'Tautan verifikasi baru telah dikirim. Silakan cek kotak masuk atau folder spam email Anda.')
            .toString();
        _devVerifyUrl = (_userType == 'internal' && devUrl.isNotEmpty) ? devUrl : null;
      });
    } else {
      final rawErrs = res['errors'];
      final List<String> details = [];
      if (rawErrs is List) {
        for (final item in rawErrs) {
          details.add(item.toString());
        }
      } else if (rawErrs is String && rawErrs.isNotEmpty) {
        details.add(rawErrs);
      }
      setState(() {
        _errorMessage = (res['message'] ?? 'Gagal mengirim ulang email verifikasi').toString();
        _errorDetails = details;
      });
    }
  }

  void _goToHome() {
    Navigator.of(context).pushAndRemoveUntil(
      MaterialPageRoute(builder: (_) => const HomeScreen()),
      (route) => false,
    );
  }

  Future<void> _launchOAuth(String provider, String url) async {
    setState(() {
      _isLoading = true;
      _errorMessage = null;
      _errorDetails = [];
    });
    final providers = await ApiService.getOAuthProviders();
    if (!mounted) return;

    final isConfigured = providers[provider] == true;
    if (!isConfigured) {
      setState(() => _isLoading = false);
      final label = provider == 'google' ? 'Google' : 'Facebook';
      final envHint = provider == 'google'
          ? 'GOOGLE_CLIENT_ID & GOOGLE_CLIENT_SECRET'
          : 'FACEBOOK_CLIENT_ID & FACEBOOK_CLIENT_SECRET';
      await showDialog(
        context: context,
        builder: (ctx) => AlertDialog(
          shape: RoundedRectangleBorder(borderRadius: BorderRadius.circular(16)),
          title: Text('OAuth $label Belum Dikonfigurasi'),
          content: Text(
            'Tombol Login dengan $label belum bisa digunakan karena kredensial $envHint di file cms/.env masih berisi placeholder.\n\n'
            'Silakan isi Client ID & Secret asli dari ${provider == 'google' ? 'Google Cloud Console' : 'Facebook Developers'} sesuai panduan di README.md, lalu restart server Go.',
            style: const TextStyle(fontSize: 13),
          ),
          actions: [
            ElevatedButton(
              onPressed: () => Navigator.pop(ctx),
              child: const Text('Mengerti'),
            ),
          ],
        ),
      );
      return;
    }

    final initRes = await ApiService.initGoogleOAuth();
    if (!mounted) return;
    setState(() => _isLoading = false);

    if (initRes['success'] != true) {
      setState(() {
        _errorMessage = (initRes['message'] ?? 'Gagal memulai login Google').toString();
      });
      return;
    }

    final authUrl = (initRes['auth_url'] ?? '').toString();
    final pollToken = (initRes['poll_token'] ?? '').toString();
    final uri = Uri.parse(authUrl);

    if (!await launchUrl(uri, mode: LaunchMode.externalApplication)) {
      if (!mounted) return;
      ScaffoldMessenger.of(context).showSnackBar(
        const SnackBar(content: Text('Tidak dapat membuka browser untuk login Google')),
      );
      return;
    }

    if (!mounted) return;
    bool cancelled = false;
    Timer? pollTimer;

    await showDialog(
      context: context,
      barrierDismissible: false,
      builder: (dialogCtx) {
        pollTimer ??= Timer.periodic(const Duration(milliseconds: 1500), (timer) async {
          if (cancelled) {
            timer.cancel();
            return;
          }
          final pollRes = await ApiService.pollOAuthResult(pollToken);
          final status = (pollRes['status'] ?? 'pending').toString();
          if (status == 'completed') {
            timer.cancel();
            if (dialogCtx.mounted) Navigator.of(dialogCtx).pop();
            if (mounted) _goToHome();
          } else if (status == 'failed' || status == 'expired') {
            timer.cancel();
            if (dialogCtx.mounted) Navigator.of(dialogCtx).pop();
            if (mounted) {
              setState(() {
                _errorMessage = (pollRes['message'] ?? 'Login Google gagal atau kedaluwarsa').toString();
              });
            }
          }
        });

        return AlertDialog(
          shape: RoundedRectangleBorder(borderRadius: BorderRadius.circular(16)),
          title: const Row(
            children: [
              SizedBox(
                width: 20,
                height: 20,
                child: CircularProgressIndicator(strokeWidth: 2.5, color: AppTheme.maroon),
              ),
              SizedBox(width: 12),
              Expanded(child: Text('Menunggu Login Google', style: TextStyle(fontSize: 16))),
            ],
          ),
          content: const Text(
            'Silakan selesaikan proses masuk dengan akun Google di browser yang terbuka.\n\n'
            'Aplikasi akan otomatis masuk setelah Anda selesai memilih akun.',
            style: TextStyle(fontSize: 13),
          ),
          actions: [
            TextButton(
              onPressed: () {
                cancelled = true;
                pollTimer?.cancel();
                Navigator.of(dialogCtx).pop();
              },
              child: const Text('Batal'),
            ),
          ],
        );
      },
    );
    pollTimer?.cancel();
  }

  void _fillDemoAccount() {
    setState(() {
      _errorMessage = null;
      _errorDetails = [];
      _successMessage = null;
      if (_userType == 'internal') {
        _emailCtrl.text = 'pegawai.demo@bpk.go.id';
      } else {
        _emailCtrl.text = 'publik.demo@gmail.com';
      }
      _passwordCtrl.text = 'DemoUser123';
    });
  }

  Future<void> _showForgotPasswordDialog() async {
    final emailCtrl = TextEditingController(text: _emailCtrl.text.trim());
    final tokenCtrl = TextEditingController();
    final newPassCtrl = TextEditingController();
    final confirmPassCtrl = TextEditingController();
    bool stepReset = false;
    bool loading = false;
    String? feedback;

    await showDialog(
      context: context,
      builder: (ctx) => StatefulBuilder(
        builder: (ctx, setDialogState) => AlertDialog(
          shape: RoundedRectangleBorder(borderRadius: BorderRadius.circular(16)),
          title: Text(stepReset ? 'Atur Ulang Kata Sandi' : 'Lupa Kata Sandi'),
          content: SingleChildScrollView(
            child: Column(
              mainAxisSize: MainAxisSize.min,
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [
                if (!stepReset) ...[
                  const Text(
                    'Masukkan email terdaftar Anda untuk menerima token reset kata sandi.',
                    style: TextStyle(fontSize: 13),
                  ),
                  const SizedBox(height: 12),
                  TextField(
                    controller: emailCtrl,
                    keyboardType: TextInputType.emailAddress,
                    decoration: const InputDecoration(labelText: 'Email'),
                  ),
                ] else ...[
                  const Text(
                    'Masukkan token reset dari email (atau log server saat dev) beserta kata sandi baru.',
                    style: TextStyle(fontSize: 13),
                  ),
                  const SizedBox(height: 12),
                  TextField(
                    controller: tokenCtrl,
                    decoration: const InputDecoration(labelText: 'Token Reset'),
                  ),
                  const SizedBox(height: 10),
                  TextField(
                    controller: newPassCtrl,
                    obscureText: true,
                    decoration: const InputDecoration(labelText: 'Kata Sandi Baru'),
                  ),
                  const SizedBox(height: 10),
                  TextField(
                    controller: confirmPassCtrl,
                    obscureText: true,
                    decoration: const InputDecoration(labelText: 'Konfirmasi Kata Sandi Baru'),
                  ),
                ],
                if (feedback != null) ...[
                  const SizedBox(height: 10),
                  Text(
                    feedback!,
                    style: TextStyle(
                      fontSize: 12,
                      color: feedback!.startsWith('Berhasil') ? AppTheme.successGreen : AppTheme.redBrand,
                      fontWeight: FontWeight.w600,
                    ),
                  ),
                ],
              ],
            ),
          ),
          actions: [
            TextButton(
              onPressed: () => Navigator.pop(ctx),
              child: const Text('Tutup'),
            ),
            if (!stepReset)
              TextButton(
                onPressed: () => setDialogState(() {
                  stepReset = true;
                  feedback = null;
                }),
                child: const Text('Sudah punya token'),
              ),
            ElevatedButton(
              onPressed: loading
                  ? null
                  : () async {
                      setDialogState(() {
                        loading = true;
                        feedback = null;
                      });
                      if (!stepReset) {
                        final res = await ApiService.forgotPassword(emailCtrl.text.trim());
                        setDialogState(() {
                          loading = false;
                          if (res['success'] == true) {
                            stepReset = true;
                            feedback = 'Berhasil: ${res['message']}';
                          } else {
                            feedback = (res['message'] ?? 'Gagal mengirim permintaan').toString();
                          }
                        });
                      } else {
                        final res = await ApiService.resetPassword(
                          token: tokenCtrl.text.trim(),
                          password: newPassCtrl.text,
                          confirmPassword: confirmPassCtrl.text,
                        );
                        setDialogState(() {
                          loading = false;
                          if (res['success'] == true) {
                            feedback = 'Berhasil: Kata sandi berhasil diubah. Silakan login.';
                          } else {
                            feedback = (res['message'] ?? 'Gagal mereset kata sandi').toString();
                          }
                        });
                      }
                    },
              child: loading
                  ? const SizedBox(
                      width: 16,
                      height: 16,
                      child: CircularProgressIndicator(strokeWidth: 2, color: Colors.white),
                    )
                  : Text(stepReset ? 'Simpan Sandi Baru' : 'Kirim Permintaan'),
            ),
          ],
        ),
      ),
    );
  }

  @override
  Widget build(BuildContext context) {
    final isInternal = _userType == 'internal';
    final topInset = MediaQuery.paddingOf(context).top;

    return Scaffold(
      backgroundColor: AppTheme.surface,
      body: SingleChildScrollView(
        child: Column(
          children: [
            // Banner Maroon Melengkung (serasi dengan Beranda)
            Container(
              width: double.infinity,
              padding: EdgeInsets.fromLTRB(20, topInset + 18, 20, 54),
              decoration: const BoxDecoration(
                gradient: AppTheme.bpkBannerGradient,
                borderRadius: BorderRadius.vertical(bottom: Radius.circular(30)),
              ),
              child: Center(
                child: ConstrainedBox(
                  constraints: const BoxConstraints(maxWidth: 460),
                  child: Column(
                    children: [
                      // Baris Identitas BPK RI
                      Row(
                        children: [
                          Image.asset(
                            'assets/images/bpk.png',
                            height: 40,
                            fit: BoxFit.contain,
                            errorBuilder: (_, __, ___) =>
                                const Icon(Icons.account_balance, color: AppTheme.tertiaryFixed, size: 32),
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
                                        fontSize: 19,
                                        fontWeight: FontWeight.bold,
                                        color: AppTheme.tertiaryFixed,
                                      ),
                                    ),
                                    const SizedBox(width: 6),
                                    const Text(
                                      'Perpustakaan',
                                      style: TextStyle(
                                        color: Colors.white,
                                        fontSize: 16,
                                        fontWeight: FontWeight.w700,
                                      ),
                                    ),
                                  ],
                                ),
                                const Text(
                                  'BPK RI Perwakilan Provinsi Lampung',
                                  style: TextStyle(
                                    color: Colors.white70,
                                    fontSize: 11.5,
                                    fontWeight: FontWeight.w500,
                                  ),
                                  overflow: TextOverflow.ellipsis,
                                ),
                              ],
                            ),
                          ),
                          Container(
                            padding: const EdgeInsets.symmetric(horizontal: 10, vertical: 5),
                            decoration: BoxDecoration(
                              color: Colors.white.withValues(alpha: 0.14),
                              borderRadius: BorderRadius.circular(20),
                              border: Border.all(color: Colors.white24),
                            ),
                            child: const Row(
                              mainAxisSize: MainAxisSize.min,
                              children: [
                                Icon(Icons.verified_user_rounded, color: AppTheme.tertiaryFixed, size: 14),
                                SizedBox(width: 4),
                                Text(
                                  'v2.4',
                                  style: TextStyle(
                                    color: Colors.white,
                                    fontSize: 11,
                                    fontWeight: FontWeight.w700,
                                  ),
                                ),
                              ],
                            ),
                          ),
                        ],
                      ),
                      const SizedBox(height: 18),
                      // Logo LION
                      Image.asset(
                        'assets/images/lion.png',
                        height: 64,
                        fit: BoxFit.contain,
                        errorBuilder: (_, __, ___) =>
                            const Icon(Icons.menu_book_rounded, color: AppTheme.tertiaryFixed, size: 48),
                      ),
                    ],
                  ),
                ),
              ),
            ),

            // Kartu Form Utama (Overlap rapi di atas lengkungan banner)
            Transform.translate(
              offset: const Offset(0, -30),
              child: Padding(
                padding: const EdgeInsets.symmetric(horizontal: 16),
                child: Center(
                  child: ConstrainedBox(
                    constraints: const BoxConstraints(maxWidth: 460),
                    child: Container(
                      decoration: BoxDecoration(
                        color: AppTheme.surfaceLowest,
                        borderRadius: BorderRadius.circular(24),
                        border: Border.all(color: AppTheme.surfaceContainer),
                        boxShadow: [
                          BoxShadow(
                            color: AppTheme.primary.withValues(alpha: 0.08),
                            blurRadius: 24,
                            offset: const Offset(0, 10),
                          ),
                        ],
                      ),
                      padding: const EdgeInsets.fromLTRB(22, 24, 22, 20),
                      child: Form(
                        key: _formKey,
                        child: Column(
                          crossAxisAlignment: CrossAxisAlignment.stretch,
                          children: [
                            Text(
                              _isRegisterMode ? 'Buat Akun Baru' : 'Selamat Datang',
                              textAlign: TextAlign.center,
                              style: AppTheme.headlineSerif(
                                fontSize: 22,
                                fontWeight: FontWeight.bold,
                                color: AppTheme.onSurface,
                              ),
                            ),
                            const SizedBox(height: 4),
                            Text(
                              isInternal
                                  ? 'Akses Pegawai BPK RI (@bpk.go.id)'
                                  : 'Akses Pengunjung Umum & Peneliti Eksternal',
                              textAlign: TextAlign.center,
                              style: const TextStyle(
                                fontSize: 12.5,
                                color: AppTheme.onSurfaceVariant,
                                fontWeight: FontWeight.w500,
                              ),
                            ),
                            const SizedBox(height: 18),

                            // Selector Tipe Pengguna: Eksternal vs Internal
                            Container(
                              padding: const EdgeInsets.all(4),
                              decoration: BoxDecoration(
                                color: AppTheme.surfaceLow,
                                borderRadius: BorderRadius.circular(14),
                                border: Border.all(color: AppTheme.surfaceContainer),
                              ),
                              child: Row(
                                children: [
                                  Expanded(
                                    child: _TypeTab(
                                      label: 'Eksternal (Publik)',
                                      icon: Icons.public_rounded,
                                      active: !isInternal,
                                      onTap: () => _switchUserType('external'),
                                    ),
                                  ),
                                  Expanded(
                                    child: _TypeTab(
                                      label: 'Internal (BPK)',
                                      icon: Icons.badge_rounded,
                                      active: isInternal,
                                      onTap: () => _switchUserType('internal'),
                                    ),
                                  ),
                                ],
                              ),
                            ),
                            const SizedBox(height: 16),

                            if (_successMessage != null) ...[
                              _AlertBox(
                                message: _successMessage!,
                                isSuccess: true,
                              ),
                              if (_userType == 'internal' && _devVerifyUrl != null)
                                Padding(
                                  padding: const EdgeInsets.only(bottom: 12),
                                  child: OutlinedButton.icon(
                                    onPressed: _isLoading
                                        ? null
                                        : () async {
                                            setState(() => _isLoading = true);
                                            try {
                                              final resolvedVerifyUrl = ApiService.resolveUrl(_devVerifyUrl!);
                                              final r = await http.get(Uri.parse(resolvedVerifyUrl)).timeout(const Duration(seconds: 10));
                                              final body = jsonDecode(r.body) as Map<String, dynamic>;
                                              if (!mounted) return;
                                              setState(() {
                                                _isLoading = false;
                                                if (body['success'] == true) {
                                                  _successMessage = 'Email internal berhasil diverifikasi! Silakan tekan Masuk.';
                                                  _devVerifyUrl = null;
                                                } else {
                                                  _errorMessage = (body['message'] ?? 'Verifikasi gagal').toString();
                                                }
                                              });
                                            } catch (e) {
                                              if (!mounted) return;
                                              setState(() {
                                                _isLoading = false;
                                                _errorMessage = 'Gagal verifikasi: $e';
                                              });
                                            }
                                          },
                                    icon: const Icon(Icons.mark_email_read, size: 18, color: Color(0xFF059669)),
                                    label: const Text(
                                      'Verifikasi Email Sekarang (Mode Dev)',
                                      style: TextStyle(fontWeight: FontWeight.bold, color: Color(0xFF065F46)),
                                    ),
                                    style: OutlinedButton.styleFrom(
                                      side: const BorderSide(color: Color(0xFF10B981)),
                                      backgroundColor: const Color(0xFFECFDF5),
                                    ),
                                  ),
                                ),
                            ],
                            if (_errorMessage != null)
                              _AlertBox(
                                message: _errorMessage!,
                                details: _errorDetails,
                                isSuccess: false,
                                action: _needsEmailVerification
                                    ? SizedBox(
                                        width: double.infinity,
                                        child: OutlinedButton.icon(
                                          onPressed: (_isLoading || _isResendingVerification)
                                              ? null
                                              : _resendVerification,
                                          icon: _isResendingVerification
                                              ? const SizedBox(
                                                  width: 14,
                                                  height: 14,
                                                  child: CircularProgressIndicator(
                                                    strokeWidth: 2,
                                                    color: Color(0xFF991B1B),
                                                  ),
                                                )
                                              : const Icon(
                                                  Icons.mark_email_unread_outlined,
                                                  size: 16,
                                                  color: Color(0xFF991B1B),
                                                ),
                                          label: Text(
                                            _isResendingVerification
                                                ? 'Mengirim ulang...'
                                                : 'Kirim Ulang Email Verifikasi',
                                            style: const TextStyle(
                                              fontSize: 12.5,
                                              fontWeight: FontWeight.w700,
                                              color: Color(0xFF991B1B),
                                            ),
                                          ),
                                          style: OutlinedButton.styleFrom(
                                            padding: const EdgeInsets.symmetric(vertical: 8, horizontal: 12),
                                            side: const BorderSide(color: Color(0xFFFCA5A5)),
                                            backgroundColor: Colors.white,
                                            shape: RoundedRectangleBorder(
                                              borderRadius: BorderRadius.circular(8),
                                            ),
                                          ),
                                        ),
                                      )
                                    : null,
                              ),

                            if (_isRegisterMode) ...[
                              TextFormField(
                                controller: _nameCtrl,
                                decoration: const InputDecoration(
                                  labelText: 'Nama Lengkap',
                                  prefixIcon: Icon(Icons.person_outline),
                                ),
                                validator: (v) => (v == null || v.trim().isEmpty) ? 'Nama lengkap wajib diisi' : null,
                              ),
                              const SizedBox(height: 12),
                            ],

                            TextFormField(
                              controller: _emailCtrl,
                              keyboardType: TextInputType.emailAddress,
                              decoration: InputDecoration(
                                labelText: isInternal ? 'Email Dinas (@bpk.go.id)' : 'Alamat Email',
                                hintText: isInternal ? 'nama@bpk.go.id' : 'nama@gmail.com',
                                prefixIcon: const Icon(Icons.email_outlined),
                              ),
                              validator: (v) => (v == null || v.trim().isEmpty) ? 'Email wajib diisi' : null,
                            ),
                            const SizedBox(height: 12),

                            if (_isRegisterMode && isInternal) ...[
                              TextFormField(
                                controller: _nipCtrl,
                                decoration: const InputDecoration(
                                  labelText: 'NIP',
                                  prefixIcon: Icon(Icons.badge_outlined),
                                ),
                                validator: (v) => (v == null || v.trim().isEmpty) ? 'NIP wajib diisi' : null,
                              ),
                              const SizedBox(height: 12),
                              TextFormField(
                                controller: _unitKerjaCtrl,
                                decoration: const InputDecoration(
                                  labelText: 'Unit Kerja',
                                  prefixIcon: Icon(Icons.apartment_outlined),
                                ),
                                validator: (v) => (v == null || v.trim().isEmpty) ? 'Unit kerja wajib diisi' : null,
                              ),
                              const SizedBox(height: 12),
                            ],

                            if (_isRegisterMode && !isInternal) ...[
                              TextFormField(
                                controller: _phoneCtrl,
                                keyboardType: TextInputType.phone,
                                decoration: const InputDecoration(
                                  labelText: 'Nomor HP / WhatsApp (Opsional)',
                                  prefixIcon: Icon(Icons.phone_outlined),
                                ),
                              ),
                              const SizedBox(height: 12),
                            ],

                            TextFormField(
                              controller: _passwordCtrl,
                              obscureText: _obscurePassword,
                              decoration: InputDecoration(
                                labelText: 'Kata Sandi',
                                prefixIcon: const Icon(Icons.lock_outline),
                                suffixIcon: IconButton(
                                  icon: Icon(_obscurePassword ? Icons.visibility_off : Icons.visibility),
                                  onPressed: () => setState(() => _obscurePassword = !_obscurePassword),
                                ),
                              ),
                              validator: (v) => (v == null || v.isEmpty) ? 'Kata sandi wajib diisi' : null,
                            ),

                            if (_isRegisterMode) ...[
                              const SizedBox(height: 12),
                              TextFormField(
                                controller: _confirmPasswordCtrl,
                                obscureText: _obscureConfirm,
                                decoration: InputDecoration(
                                  labelText: 'Konfirmasi Kata Sandi',
                                  prefixIcon: const Icon(Icons.lock_reset_outlined),
                                  suffixIcon: IconButton(
                                    icon: Icon(_obscureConfirm ? Icons.visibility_off : Icons.visibility),
                                    onPressed: () => setState(() => _obscureConfirm = !_obscureConfirm),
                                  ),
                                ),
                                validator: (v) => (v == null || v.isEmpty) ? 'Konfirmasi kata sandi wajib diisi' : null,
                              ),
                            ],

                            if (!_isRegisterMode)
                              Row(
                                mainAxisAlignment: MainAxisAlignment.spaceBetween,
                                children: [
                                  TextButton.icon(
                                    onPressed: _fillDemoAccount,
                                    icon: const Icon(Icons.bolt, size: 15),
                                    label: const Text('Isi Akun Demo', style: TextStyle(fontSize: 12)),
                                  ),
                                  TextButton(
                                    onPressed: _showForgotPasswordDialog,
                                    child: const Text('Lupa Kata Sandi?', style: TextStyle(fontSize: 12)),
                                  ),
                                ],
                              )
                            else
                              const SizedBox(height: 16),

                            ElevatedButton(
                              onPressed: _isLoading ? null : _submit,
                              style: ElevatedButton.styleFrom(
                                backgroundColor: AppTheme.primary,
                                foregroundColor: Colors.white,
                                elevation: 0,
                                padding: const EdgeInsets.symmetric(vertical: 14),
                                shape: RoundedRectangleBorder(borderRadius: BorderRadius.circular(14)),
                              ),
                              child: _isLoading
                                  ? const SizedBox(
                                      height: 20,
                                      width: 20,
                                      child: CircularProgressIndicator(strokeWidth: 2, color: Colors.white),
                                    )
                                  : Text(
                                      _isRegisterMode ? 'Daftar Sekarang' : 'Masuk ke Portal',
                                      style: const TextStyle(fontWeight: FontWeight.w700, fontSize: 14),
                                    ),
                            ),

                            // Opsi Login Wajah khusus Internal saat mode Login
                            if (isInternal && !_isRegisterMode) ...[
                              const SizedBox(height: 10),
                              OutlinedButton.icon(
                                onPressed: _isLoading ? null : _loginWithFace,
                                icon: const Icon(Icons.face_retouching_natural, color: AppTheme.primary, size: 20),
                                label: const Text(
                                  'Login dengan Wajah',
                                  style: TextStyle(fontWeight: FontWeight.w700, fontSize: 13.5),
                                ),
                                style: OutlinedButton.styleFrom(
                                  foregroundColor: AppTheme.primary,
                                  side: BorderSide(color: AppTheme.primary.withValues(alpha: 0.35)),
                                  backgroundColor: AppTheme.primary.withValues(alpha: 0.04),
                                  padding: const EdgeInsets.symmetric(vertical: 13),
                                  shape: RoundedRectangleBorder(borderRadius: BorderRadius.circular(14)),
                                ),
                              ),
                            ],

                            // OAuth hanya untuk Eksternal saat mode Login
                            if (!isInternal && !_isRegisterMode) ...[
                              const SizedBox(height: 18),
                              const Row(
                                children: [
                                  Expanded(child: Divider(color: AppTheme.surfaceHigh)),
                                  Padding(
                                    padding: EdgeInsets.symmetric(horizontal: 12),
                                    child: Text(
                                      'atau masuk dengan',
                                      style: TextStyle(fontSize: 11.5, color: AppTheme.onSurfaceVariant),
                                    ),
                                  ),
                                  Expanded(child: Divider(color: AppTheme.surfaceHigh)),
                                ],
                              ),
                              const SizedBox(height: 14),
                              OutlinedButton.icon(
                                onPressed: _isLoading
                                    ? null
                                    : () => _launchOAuth('google', ApiService.googleOAuthUrl),
                                icon: const Icon(Icons.g_mobiledata_rounded, size: 26, color: Color(0xFFDB4437)),
                                label: const Text(
                                  'Masuk dengan Google',
                                  style: TextStyle(
                                    fontWeight: FontWeight.w700,
                                    fontSize: 13.5,
                                    color: AppTheme.onSurface,
                                  ),
                                ),
                                style: OutlinedButton.styleFrom(
                                  backgroundColor: AppTheme.surfaceLow,
                                  side: const BorderSide(color: AppTheme.surfaceContainer),
                                  padding: const EdgeInsets.symmetric(vertical: 12),
                                  shape: RoundedRectangleBorder(borderRadius: BorderRadius.circular(14)),
                                ),
                              ),
                            ],

                            const SizedBox(height: 16),
                            Row(
                              mainAxisAlignment: MainAxisAlignment.center,
                              children: [
                                Text(
                                  _isRegisterMode ? 'Sudah punya akun?' : 'Belum punya akun?',
                                  style: const TextStyle(fontSize: 13, color: AppTheme.onSurfaceVariant),
                                ),
                                TextButton(
                                  onPressed: _toggleMode,
                                  child: Text(
                                    _isRegisterMode ? 'Masuk di sini' : 'Daftar di sini',
                                    style: const TextStyle(fontWeight: FontWeight.w700, color: AppTheme.primary),
                                  ),
                                ),
                              ],
                            ),
                          ],
                        ),
                      ),
                    ),
                  ),
                ),
              ),
            ),
            const Padding(
              padding: EdgeInsets.only(bottom: 20),
              child: Text(
                '© 2026 Perpustakaan BPK RI Perwakilan Lampung',
                style: TextStyle(fontSize: 11, color: AppTheme.outline),
              ),
            ),
          ],
        ),
      ),
    );
  }
}

class _TypeTab extends StatelessWidget {
  final String label;
  final IconData icon;
  final bool active;
  final VoidCallback onTap;

  const _TypeTab({
    required this.label,
    required this.icon,
    required this.active,
    required this.onTap,
  });

  @override
  Widget build(BuildContext context) {
    return GestureDetector(
      onTap: onTap,
      child: AnimatedContainer(
        duration: const Duration(milliseconds: 180),
        padding: const EdgeInsets.symmetric(vertical: 10, horizontal: 8),
        decoration: BoxDecoration(
          color: active ? AppTheme.primary : Colors.transparent,
          borderRadius: BorderRadius.circular(10),
          boxShadow: active
              ? [BoxShadow(color: AppTheme.primary.withValues(alpha: 0.22), blurRadius: 8, offset: const Offset(0, 2))]
              : null,
        ),
        child: Row(
          mainAxisAlignment: MainAxisAlignment.center,
          children: [
            Icon(
              icon,
              size: 15,
              color: active ? AppTheme.tertiaryFixed : AppTheme.onSurfaceVariant,
            ),
            const SizedBox(width: 6),
            Flexible(
              child: Text(
                label,
                maxLines: 1,
                overflow: TextOverflow.ellipsis,
                style: TextStyle(
                  fontSize: 12,
                  fontWeight: active ? FontWeight.w700 : FontWeight.w600,
                  color: active ? Colors.white : AppTheme.onSurfaceVariant,
                ),
              ),
            ),
          ],
        ),
      ),
    );
  }
}

class _AlertBox extends StatelessWidget {
  final String message;
  final List<String> details;
  final bool isSuccess;
  final Widget? action;

  const _AlertBox({
    required this.message,
    this.details = const [],
    required this.isSuccess,
    this.action,
  });

  @override
  Widget build(BuildContext context) {
    final bgColor = isSuccess ? const Color(0xFFECFDF5) : const Color(0xFFFEF2F2);
    final borderColor = isSuccess ? const Color(0xFFA7F3D0) : const Color(0xFFFECACA);
    final textColor = isSuccess ? const Color(0xFF065F46) : const Color(0xFF991B1B);

    return Container(
      margin: const EdgeInsets.only(bottom: 14),
      padding: const EdgeInsets.all(12),
      decoration: BoxDecoration(
        color: bgColor,
        border: Border.all(color: borderColor),
        borderRadius: BorderRadius.circular(10),
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Text(
            message,
            style: TextStyle(color: textColor, fontWeight: FontWeight.w700, fontSize: 12.5),
          ),
          for (final d in details)
            Padding(
              padding: const EdgeInsets.only(top: 4),
              child: Text('• $d', style: TextStyle(color: textColor, fontSize: 12)),
            ),
          if (action != null) ...[
            const SizedBox(height: 10),
            action!,
          ],
        ],
      ),
    );
  }
}

