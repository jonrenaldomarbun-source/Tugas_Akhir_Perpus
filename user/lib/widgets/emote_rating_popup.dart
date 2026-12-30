import 'dart:ui';
import 'package:flutter/material.dart';
import '../services/api_service.dart';

/// Pop-up rating emote di tengah layar tanpa kartu putih (transparan di atas
/// latar gelap blur), dilengkapi tombol X untuk batal dan teks aksi kecil
/// ("Tutup Aplikasi" atau "Keluar") di bawahnya.
class EmoteRatingPopup extends StatefulWidget {
  final String visitorName;
  final String visitorType;
  final String actionLabel;
  final Future<void> Function() onComplete;

  const EmoteRatingPopup({
    super.key,
    required this.visitorName,
    required this.visitorType,
    required this.actionLabel,
    required this.onComplete,
  });

  static Future<void> show(
    BuildContext context, {
    required String visitorName,
    required String visitorType,
    required String actionLabel,
    required Future<void> Function() onComplete,
  }) {
    return showGeneralDialog<void>(
      context: context,
      barrierDismissible: true,
      barrierLabel: 'Tutup',
      barrierColor: Colors.black.withValues(alpha: 0.76),
      transitionDuration: const Duration(milliseconds: 180),
      pageBuilder: (ctx, anim, secAnim) => EmoteRatingPopup(
        visitorName: visitorName,
        visitorType: visitorType,
        actionLabel: actionLabel,
        onComplete: onComplete,
      ),
      transitionBuilder: (ctx, animation, secAnimation, child) {
        return FadeTransition(
          opacity: animation,
          child: ScaleTransition(
            scale: Tween<double>(begin: 0.94, end: 1.0).animate(
              CurvedAnimation(parent: animation, curve: Curves.easeOutCubic),
            ),
            child: child,
          ),
        );
      },
    );
  }

  @override
  State<EmoteRatingPopup> createState() => _EmoteRatingPopupState();
}

class _EmoteRatingPopupState extends State<EmoteRatingPopup> {
  bool _isProcessing = false;
  int? _tappedScore;

  static const List<Map<String, dynamic>> _emojis = [
    {'score': 1, 'emoji': '😡', 'label': 'Sangat Buruk'},
    {'score': 2, 'emoji': '😟', 'label': 'Buruk'},
    {'score': 3, 'emoji': '😐', 'label': 'Cukup'},
    {'score': 4, 'emoji': '🙂', 'label': 'Baik'},
    {'score': 5, 'emoji': '😍', 'label': 'Sangat Baik'},
  ];

  Future<void> _selectEmoji(int score) async {
    if (_isProcessing) return;
    setState(() {
      _isProcessing = true;
      _tappedScore = score;
    });

    try {
      await ApiService.submitRating(
        score,
        name: widget.visitorName,
        type: widget.visitorType,
      );
    } catch (_) {
      // Tetap lanjutkan aksi keluar/tutup aplikasi meski jaringan bermasalah
    }

    if (!mounted) return;
    Navigator.of(context).pop();
    await widget.onComplete();
  }

  Future<void> _skipAndComplete() async {
    if (_isProcessing) return;
    setState(() => _isProcessing = true);
    if (!mounted) return;
    Navigator.of(context).pop();
    await widget.onComplete();
  }

  @override
  Widget build(BuildContext context) {
    return Material(
      type: MaterialType.transparency,
      child: Stack(
        children: [
          Positioned.fill(
            child: GestureDetector(
              onTap: _isProcessing ? null : () => Navigator.of(context).pop(),
              child: BackdropFilter(
                filter: ImageFilter.blur(sigmaX: 6, sigmaY: 6),
                child: const SizedBox.expand(),
              ),
            ),
          ),
          Center(
            child: Padding(
              padding: const EdgeInsets.symmetric(horizontal: 24),
              child: ConstrainedBox(
                constraints: const BoxConstraints(maxWidth: 360),
                child: Column(
                  mainAxisSize: MainAxisSize.min,
                  children: [
                    Align(
                      alignment: Alignment.centerRight,
                      child: InkWell(
                        onTap: _isProcessing ? null : () => Navigator.of(context).pop(),
                        borderRadius: BorderRadius.circular(20),
                        child: Container(
                          width: 36,
                          height: 36,
                          decoration: BoxDecoration(
                            color: Colors.white.withValues(alpha: 0.14),
                            shape: BoxShape.circle,
                            border: Border.all(
                              color: Colors.white.withValues(alpha: 0.22),
                            ),
                          ),
                          child: const Icon(
                            Icons.close_rounded,
                            color: Colors.white,
                            size: 20,
                          ),
                        ),
                      ),
                    ),
                    const SizedBox(height: 14),
                    const Text(
                      'Bagaimana pengalaman Anda?',
                      textAlign: TextAlign.center,
                      style: TextStyle(
                        fontSize: 16,
                        fontWeight: FontWeight.w700,
                        color: Colors.white,
                        letterSpacing: 0.2,
                      ),
                    ),
                    const SizedBox(height: 20),
                    if (_isProcessing)
                      const Padding(
                        padding: EdgeInsets.symmetric(vertical: 16),
                        child: SizedBox(
                          width: 28,
                          height: 28,
                          child: CircularProgressIndicator(
                            strokeWidth: 2.5,
                            color: Colors.white,
                          ),
                        ),
                      )
                    else
                      Wrap(
                        alignment: WrapAlignment.center,
                        spacing: 10,
                        runSpacing: 10,
                        children: _emojis.map((item) {
                          final score = item['score'] as int;
                          final isSelected = _tappedScore == score;
                          return Tooltip(
                            message: item['label'] as String,
                            child: InkWell(
                              onTap: () => _selectEmoji(score),
                              borderRadius: BorderRadius.circular(18),
                              child: AnimatedContainer(
                                duration: const Duration(milliseconds: 150),
                                padding: const EdgeInsets.all(10),
                                decoration: BoxDecoration(
                                  color: isSelected
                                      ? Colors.white.withValues(alpha: 0.24)
                                      : Colors.white.withValues(alpha: 0.10),
                                  borderRadius: BorderRadius.circular(18),
                                  border: Border.all(
                                    color: Colors.white.withValues(alpha: 0.18),
                                  ),
                                ),
                                child: Text(
                                  item['emoji'] as String,
                                  style: const TextStyle(fontSize: 30),
                                ),
                              ),
                            ),
                          );
                        }).toList(),
                      ),
                    const SizedBox(height: 22),
                    TextButton(
                      onPressed: _isProcessing ? null : _skipAndComplete,
                      style: TextButton.styleFrom(
                        foregroundColor: Colors.white70,
                        padding: const EdgeInsets.symmetric(horizontal: 18, vertical: 8),
                        minimumSize: Size.zero,
                        tapTargetSize: MaterialTapTargetSize.shrinkWrap,
                      ),
                      child: Text(
                        widget.actionLabel,
                        style: const TextStyle(
                          fontSize: 12.5,
                          fontWeight: FontWeight.w500,
                          color: Colors.white70,
                          letterSpacing: 0.2,
                        ),
                      ),
                    ),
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
