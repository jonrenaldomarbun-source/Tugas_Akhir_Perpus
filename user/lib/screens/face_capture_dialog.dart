import 'dart:async';
import 'dart:convert';
import 'package:camera/camera.dart';
import 'package:flutter/material.dart';
import '../theme/app_theme.dart';

/// Dialog pratinjau kamera dengan panduan oval wajah untuk mengambil beberapa frame
class FaceCaptureDialog extends StatefulWidget {
  final String title;
  final String instruction;
  final int sampleCount;

  const FaceCaptureDialog({
    super.key,
    required this.title,
    required this.instruction,
    this.sampleCount = 3,
  });

  @override
  State<FaceCaptureDialog> createState() => _FaceCaptureDialogState();
}

class _FaceCaptureDialogState extends State<FaceCaptureDialog> {
  CameraController? _controller;
  bool _isInitializing = true;
  bool _isCapturing = false;
  int _capturedCount = 0;
  String? _cameraError;

  @override
  void initState() {
    super.initState();
    _initCamera();
  }

  Future<void> _initCamera() async {
    try {
      final cameras = await availableCameras();
      if (cameras.isEmpty) {
        if (!mounted) return;
        setState(() {
          _isInitializing = false;
          _cameraError = 'Kamera tidak ditemukan di perangkat ini. Silakan login menggunakan password.';
        });
        return;
      }

      // Prioritaskan kamera depan
      final frontCam = cameras.firstWhere(
        (c) => c.lensDirection == CameraLensDirection.front,
        orElse: () => cameras.first,
      );

      final ctrl = CameraController(
        frontCam,
        ResolutionPreset.high,
        enableAudio: false,
        imageFormatGroup: ImageFormatGroup.jpeg,
      );
      await ctrl.initialize();
      try {
        await ctrl.setZoomLevel(1.0);
      } catch (_) {}
      try {
        await ctrl.setFocusMode(FocusMode.auto);
      } catch (_) {}
      if (!mounted) {
        await ctrl.dispose();
        return;
      }
      setState(() {
        _controller = ctrl;
        _isInitializing = false;
      });
    } catch (e) {
      if (!mounted) return;
      setState(() {
        _isInitializing = false;
        _cameraError =
            'Izin kamera ditolak atau kamera sedang dipakai aplikasi lain. Silakan gunakan login password.';
      });
    }
  }

  @override
  void dispose() {
    _controller?.dispose();
    super.dispose();
  }

  Future<void> _captureFrames() async {
    final ctrl = _controller;
    if (ctrl == null || !ctrl.value.isInitialized || _isCapturing) return;

    setState(() {
      _isCapturing = true;
      _capturedCount = 0;
    });

    final List<String> frames = [];
    try {
      for (int i = 0; i < widget.sampleCount; i++) {
        final XFile file = await ctrl.takePicture();
        final bytes = await file.readAsBytes();
        frames.add(base64Encode(bytes));
        if (!mounted) return;
        setState(() => _capturedCount = i + 1);
        if (i < widget.sampleCount - 1) {
          await Future.delayed(const Duration(milliseconds: 450));
        }
      }
      if (!mounted) return;
      Navigator.pop(context, frames);
    } catch (e) {
      if (!mounted) return;
      setState(() {
        _isCapturing = false;
        _cameraError = 'Gagal mengambil gambar wajah: $e';
      });
    }
  }

  @override
  Widget build(BuildContext context) {
    return Dialog(
      shape: RoundedRectangleBorder(borderRadius: BorderRadius.circular(20)),
      child: ConstrainedBox(
        constraints: const BoxConstraints(maxWidth: 420),
        child: Padding(
          padding: const EdgeInsets.all(20),
          child: Column(
            mainAxisSize: MainAxisSize.min,
            children: [
              Row(
                children: [
                  const Icon(Icons.face_retouching_natural, color: AppTheme.maroon),
                  const SizedBox(width: 8),
                  Expanded(
                    child: Text(
                      widget.title,
                      style: const TextStyle(fontSize: 16, fontWeight: FontWeight.bold),
                    ),
                  ),
                  IconButton(
                    icon: const Icon(Icons.close),
                    onPressed: _isCapturing ? null : () => Navigator.pop(context),
                  ),
                ],
              ),
              const SizedBox(height: 8),
              Container(
                width: double.infinity,
                padding: const EdgeInsets.all(10),
                decoration: BoxDecoration(
                  color: const Color(0xFFFFFBEB),
                  borderRadius: BorderRadius.circular(10),
                  border: Border.all(color: const Color(0xFFFDE68A)),
                ),
                child: Text(
                  widget.instruction,
                  textAlign: TextAlign.center,
                  style: const TextStyle(fontSize: 12.5, color: Color(0xFF92400E), fontWeight: FontWeight.w600),
                ),
              ),
              const SizedBox(height: 14),
              AspectRatio(
                aspectRatio: 3 / 4,
                child: ClipRRect(
                  borderRadius: BorderRadius.circular(16),
                  child: Container(
                    color: Colors.black87,
                    child: _isInitializing
                        ? const Center(child: CircularProgressIndicator(color: Colors.white))
                        : _cameraError != null
                            ? Center(
                                child: Padding(
                                  padding: const EdgeInsets.all(16),
                                  child: Text(
                                    _cameraError!,
                                    textAlign: TextAlign.center,
                                    style: const TextStyle(color: Colors.white, fontSize: 13),
                                  ),
                                ),
                              )
                            : Stack(
                                fit: StackFit.expand,
                                children: [
                                  LayoutBuilder(
                                    builder: (context, constraints) {
                                      return FittedBox(
                                        fit: BoxFit.cover,
                                        clipBehavior: Clip.hardEdge,
                                        child: SizedBox(
                                          width: constraints.maxWidth,
                                          child: CameraPreview(_controller!),
                                        ),
                                      );
                                    },
                                  ),
                                  // Panduan oval posisi wajah
                                  Center(
                                    child: Container(
                                      width: 190,
                                      height: 245,
                                      decoration: BoxDecoration(
                                        borderRadius: BorderRadius.circular(120),
                                        border: Border.all(
                                          color: _isCapturing ? Colors.greenAccent : AppTheme.gold,
                                          width: 3,
                                        ),
                                      ),
                                    ),
                                  ),
                                  if (_isCapturing)
                                    Positioned(
                                      bottom: 12,
                                      left: 16,
                                      right: 16,
                                      child: Container(
                                        padding: const EdgeInsets.symmetric(vertical: 6, horizontal: 12),
                                        decoration: BoxDecoration(
                                          color: Colors.black.withValues(alpha: 0.7),
                                          borderRadius: BorderRadius.circular(20),
                                        ),
                                        child: Text(
                                          'Mengambil sampel $_capturedCount / ${widget.sampleCount}...',
                                          textAlign: TextAlign.center,
                                          style: const TextStyle(color: Colors.white, fontSize: 12),
                                        ),
                                      ),
                                    ),
                                ],
                              ),
                  ),
                ),
              ),
              const SizedBox(height: 16),
              Row(
                children: [
                  Expanded(
                    child: OutlinedButton(
                      onPressed: _isCapturing ? null : () => Navigator.pop(context),
                      child: const Text('Gunakan Password'),
                    ),
                  ),
                  const SizedBox(width: 10),
                  Expanded(
                    child: ElevatedButton.icon(
                      onPressed: (_isInitializing || _cameraError != null || _isCapturing)
                          ? null
                          : _captureFrames,
                      style: ElevatedButton.styleFrom(
                        backgroundColor: AppTheme.maroon,
                        foregroundColor: Colors.white,
                      ),
                      icon: const Icon(Icons.camera_alt, size: 18),
                      label: Text(_isCapturing ? 'Memindai...' : 'Pindai Wajah'),
                    ),
                  ),
                ],
              ),
            ],
          ),
        ),
      ),
    );
  }
}

