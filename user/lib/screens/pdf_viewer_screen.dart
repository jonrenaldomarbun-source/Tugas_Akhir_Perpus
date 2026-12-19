import 'dart:convert';
import 'dart:typed_data';
import 'package:flutter/material.dart';
import 'package:http/http.dart' as http;
import 'package:syncfusion_flutter_pdfviewer/pdfviewer.dart';
import 'package:url_launcher/url_launcher.dart';
import '../services/api_service.dart';
import '../theme/app_theme.dart';

class PdfViewerScreen extends StatefulWidget {
  final String title;
  final String url;
  final String? category;
  final String? fileSize;

  const PdfViewerScreen({
    super.key,
    required this.title,
    required this.url,
    this.category,
    this.fileSize,
  });

  @override
  State<PdfViewerScreen> createState() => _PdfViewerScreenState();
}

class _PdfViewerScreenState extends State<PdfViewerScreen> {
  late PdfViewerController _pdfViewerController;
  Uint8List? _pdfBytes;
  int _pageCount = 0;
  int _currentPage = 1;
  bool _isLoading = true;
  String? _errorMessage;
  int _reloadKey = 0;

  @override
  void initState() {
    super.initState();
    _pdfViewerController = PdfViewerController();
    _fetchPdf();
  }

  @override
  void dispose() {
    _pdfViewerController.dispose();
    super.dispose();
  }

  Future<void> _fetchPdf() async {
    setState(() {
      _isLoading = true;
      _errorMessage = null;
      _pdfBytes = null;
    });

    final fullUrl = ApiService.resolveUrl(widget.url);
    if (fullUrl.isEmpty) {
      if (mounted) {
        setState(() {
          _isLoading = false;
          _errorMessage = 'Tautan file PDF tidak ditemukan atau kosong.';
        });
      }
      return;
    }

    try {
      if (fullUrl.startsWith('data:')) {
        final commaIdx = fullUrl.indexOf(',');
        if (commaIdx == -1) {
          throw Exception('Format Data URL PDF tidak valid.');
        }
        final bytes = base64Decode(fullUrl.substring(commaIdx + 1));
        if (bytes.isEmpty) {
          throw Exception('File PDF kosong (0 bytes).');
        }
        if (!mounted) return;
        setState(() {
          _pdfBytes = bytes;
          _isLoading = false;
          _reloadKey++;
        });
        return;
      }

      final uri = Uri.parse(fullUrl);
      final response = await http.get(uri).timeout(
        const Duration(seconds: 15),
        onTimeout: () => throw Exception('Koneksi timeout saat mengunduh dokumen PDF.'),
      );

      if (!mounted) return;

      if (response.statusCode == 200) {
        if (response.bodyBytes.isEmpty) {
          setState(() {
            _isLoading = false;
            _errorMessage = 'File PDF kosong (0 bytes).';
          });
          return;
        }

        setState(() {
          _pdfBytes = response.bodyBytes;
          _isLoading = false;
          _reloadKey++;
        });
      } else {
        setState(() {
          _isLoading = false;
          _errorMessage = 'Server merespon dengan status code: ${response.statusCode} (${response.reasonPhrase ?? 'Error'})';
        });
      }
    } catch (e) {
      if (!mounted) return;
      setState(() {
        _isLoading = false;
        _errorMessage = 'Gagal memuat file PDF: $e';
      });
    }
  }

  Future<void> _openInExternalBrowser() async {
    final fullUrl = ApiService.resolveUrl(widget.url);
    if (fullUrl.isEmpty) {
      ScaffoldMessenger.of(context).showSnackBar(
        const SnackBar(
          content: Text('Tautan PDF tidak valid.'),
          backgroundColor: AppTheme.redBrand,
        ),
      );
      return;
    }

    final uri = Uri.parse(fullUrl);
    try {
      final launched = await launchUrl(uri, mode: LaunchMode.externalApplication);
      if (!launched) {
        await launchUrl(uri, mode: LaunchMode.platformDefault);
      }
    } catch (e) {
      if (mounted) {
        ScaffoldMessenger.of(context).showSnackBar(
          SnackBar(
            content: Text('Gagal membuka tautan: $e'),
            backgroundColor: AppTheme.redBrand,
          ),
        );
      }
    }
  }

  void _showJumpToPageDialog() {
    if (_pageCount <= 1) return;
    final textController = TextEditingController(text: '$_currentPage');

    showDialog(
      context: context,
      builder: (ctx) => AlertDialog(
        shape: RoundedRectangleBorder(borderRadius: BorderRadius.circular(16)),
        title: const Row(
          children: [
            Icon(Icons.find_in_page, color: AppTheme.gold, size: 22),
            SizedBox(width: 8),
            Text('Lompat ke Halaman', style: TextStyle(fontSize: 15, fontWeight: FontWeight.bold)),
          ],
        ),
        content: Column(
          mainAxisSize: MainAxisSize.min,
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Text(
              'Masukkan nomor halaman (1 - $_pageCount):',
              style: const TextStyle(fontSize: 12, color: Color(0xFF6B7280)),
            ),
            const SizedBox(height: 12),
            TextField(
              controller: textController,
              keyboardType: TextInputType.number,
              autofocus: true,
              decoration: InputDecoration(
                hintText: 'Contoh: 3',
                border: OutlineInputBorder(borderRadius: BorderRadius.circular(10)),
                contentPadding: const EdgeInsets.symmetric(horizontal: 14, vertical: 10),
              ),
            ),
          ],
        ),
        actions: [
          TextButton(
            onPressed: () => Navigator.pop(ctx),
            child: const Text('Batal'),
          ),
          ElevatedButton(
            onPressed: () {
              final target = int.tryParse(textController.text.trim());
              if (target != null && target >= 1 && target <= _pageCount) {
                _pdfViewerController.jumpToPage(target);
                Navigator.pop(ctx);
              } else {
                ScaffoldMessenger.of(context).showSnackBar(
                  SnackBar(
                    content: Text('Nomor halaman harus antara 1 sampai $_pageCount'),
                    backgroundColor: AppTheme.redBrand,
                    duration: const Duration(seconds: 2),
                  ),
                );
              }
            },
            style: ElevatedButton.styleFrom(
              backgroundColor: AppTheme.dark,
              foregroundColor: Colors.white,
            ),
            child: const Text('Lompat'),
          ),
        ],
      ),
    );
  }

  @override
  Widget build(BuildContext context) {
    final fullUrl = ApiService.resolveUrl(widget.url);

    return Scaffold(
      backgroundColor: const Color(0xFFF3F4F6),
      appBar: AppBar(
        backgroundColor: Colors.white,
        elevation: 1,
        leading: IconButton(
          icon: const Icon(Icons.arrow_back_ios_new, size: 18, color: AppTheme.dark),
          onPressed: () => Navigator.pop(context),
          tooltip: 'Kembali',
        ),
        titleSpacing: 0,
        title: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          mainAxisSize: MainAxisSize.min,
          children: [
            Text(
              widget.title,
              style: const TextStyle(
                fontSize: 13.5,
                fontWeight: FontWeight.bold,
                color: AppTheme.dark,
              ),
              maxLines: 1,
              overflow: TextOverflow.ellipsis,
            ),
            const SizedBox(height: 2),
            Row(
              children: [
                if (widget.category != null && widget.category!.isNotEmpty) ...[
                  Container(
                    padding: const EdgeInsets.symmetric(horizontal: 6, vertical: 1.5),
                    decoration: BoxDecoration(
                      color: const Color(0xFFF5EBD7),
                      borderRadius: BorderRadius.circular(4),
                    ),
                    child: Text(
                      widget.category!,
                      style: const TextStyle(
                        fontSize: 9,
                        color: Color(0xFF8A6E2F),
                        fontWeight: FontWeight.bold,
                      ),
                    ),
                  ),
                  const SizedBox(width: 6),
                ],
                if (_pageCount > 0)
                  Text(
                    'Hal $_currentPage dari $_pageCount',
                    style: const TextStyle(fontSize: 10.5, color: Color(0xFF6B7280), fontWeight: FontWeight.w500),
                  ),
              ],
            ),
          ],
        ),
        actions: [
          IconButton(
            icon: const Icon(Icons.refresh, size: 20, color: AppTheme.dark),
            onPressed: _fetchPdf,
            tooltip: 'Muat Ulang',
          ),
          IconButton(
            icon: const Icon(Icons.download, size: 20, color: AppTheme.gold),
            onPressed: _openInExternalBrowser,
            tooltip: 'Unduh / Buka Dokumen',
          ),
          const SizedBox(width: 4),
        ],
      ),
      body: Stack(
        children: [
          // PDF Viewer from memory bytes
          if (_errorMessage == null && _pdfBytes != null)
            SfPdfViewer.memory(
              _pdfBytes!,
              key: ValueKey('pdf_viewer_$_reloadKey'),
              controller: _pdfViewerController,
              canShowScrollHead: true,
              canShowScrollStatus: true,
              enableDoubleTapZooming: true,
              onDocumentLoaded: (PdfDocumentLoadedDetails details) {
                if (mounted) {
                  setState(() {
                    _isLoading = false;
                    _pageCount = details.document.pages.count;
                  });
                }
              },
              onDocumentLoadFailed: (PdfDocumentLoadFailedDetails details) {
                if (mounted) {
                  setState(() {
                    _isLoading = false;
                    _errorMessage = details.description;
                  });
                }
              },
              onPageChanged: (PdfPageChangedDetails details) {
                if (mounted) {
                  setState(() {
                    _currentPage = details.newPageNumber;
                  });
                }
              },
            ),

          // Loading Overlay
          if (_isLoading && _errorMessage == null)
            Container(
              color: Colors.white.withValues(alpha: 0.95),
              child: Center(
                child: Container(
                  margin: const EdgeInsets.all(24),
                  padding: const EdgeInsets.symmetric(horizontal: 24, vertical: 28),
                  decoration: BoxDecoration(
                    color: Colors.white,
                    borderRadius: BorderRadius.circular(20),
                    boxShadow: [
                      BoxShadow(
                        color: Colors.black.withValues(alpha: 0.08),
                        blurRadius: 20,
                        offset: const Offset(0, 8),
                      ),
                    ],
                  ),
                  child: Column(
                    mainAxisSize: MainAxisSize.min,
                    children: [
                      Container(
                        width: 56,
                        height: 56,
                        decoration: BoxDecoration(
                          color: const Color(0xFFFEF2F2),
                          borderRadius: BorderRadius.circular(14),
                          border: Border.all(color: const Color(0xFFFECACA)),
                        ),
                        child: const Center(
                          child: Icon(Icons.picture_as_pdf, color: AppTheme.redBrand, size: 30),
                        ),
                      ),
                      const SizedBox(height: 18),
                      const SizedBox(
                        width: 28,
                        height: 28,
                        child: CircularProgressIndicator(
                          strokeWidth: 3,
                          valueColor: AlwaysStoppedAnimation<Color>(AppTheme.gold),
                        ),
                      ),
                      const SizedBox(height: 14),
                      const Text(
                        'Mengunduh & Memuat Dokumen...',
                        style: TextStyle(
                          fontSize: 14,
                          fontWeight: FontWeight.bold,
                          color: AppTheme.dark,
                        ),
                      ),
                      const SizedBox(height: 6),
                      Text(
                        widget.title,
                        style: const TextStyle(fontSize: 11, color: Color(0xFF6B7280)),
                        textAlign: TextAlign.center,
                        maxLines: 2,
                        overflow: TextOverflow.ellipsis,
                      ),
                    ],
                  ),
                ),
              ),
            ),

          // Error State
          if (_errorMessage != null)
            Center(
              child: Container(
                margin: const EdgeInsets.all(24),
                padding: const EdgeInsets.all(24),
                decoration: BoxDecoration(
                  color: Colors.white,
                  borderRadius: BorderRadius.circular(20),
                  border: Border.all(color: const Color(0xFFE5E7EB)),
                  boxShadow: [
                    BoxShadow(
                      color: Colors.black.withValues(alpha: 0.06),
                      blurRadius: 16,
                      offset: const Offset(0, 6),
                    ),
                  ],
                ),
                child: Column(
                  mainAxisSize: MainAxisSize.min,
                  children: [
                    Container(
                      width: 60,
                      height: 60,
                      decoration: BoxDecoration(
                        color: const Color(0xFFFEF2F2),
                        borderRadius: BorderRadius.circular(16),
                      ),
                      child: const Icon(Icons.error_outline_rounded, color: AppTheme.redBrand, size: 34),
                    ),
                    const SizedBox(height: 16),
                    const Text(
                      'Gagal Menampilkan Dokumen',
                      style: TextStyle(
                        fontSize: 15,
                        fontWeight: FontWeight.bold,
                        color: AppTheme.dark,
                      ),
                      textAlign: TextAlign.center,
                    ),
                    const SizedBox(height: 8),
                    Text(
                      _errorMessage!,
                      style: const TextStyle(fontSize: 11.5, color: Color(0xFF6B7280), height: 1.3),
                      textAlign: TextAlign.center,
                    ),
                    const SizedBox(height: 16),
                    Container(
                      padding: const EdgeInsets.all(10),
                      decoration: BoxDecoration(
                        color: const Color(0xFFF9FAFB),
                        borderRadius: BorderRadius.circular(8),
                        border: Border.all(color: const Color(0xFFE5E7EB)),
                      ),
                      child: SelectableText(
                        fullUrl.isNotEmpty ? fullUrl : 'Tautan tidak ditemukan',
                        style: const TextStyle(fontSize: 10, color: Colors.blueGrey),
                      ),
                    ),
                    const SizedBox(height: 20),
                    Row(
                      mainAxisAlignment: MainAxisAlignment.center,
                      children: [
                        OutlinedButton.icon(
                          onPressed: _fetchPdf,
                          icon: const Icon(Icons.refresh, size: 16),
                          label: const Text('Coba Lagi', style: TextStyle(fontSize: 12)),
                          style: OutlinedButton.styleFrom(
                            foregroundColor: AppTheme.dark,
                            side: const BorderSide(color: Color(0xFFD1D5DB)),
                            shape: RoundedRectangleBorder(borderRadius: BorderRadius.circular(10)),
                          ),
                        ),
                        const SizedBox(width: 10),
                        ElevatedButton.icon(
                          onPressed: _openInExternalBrowser,
                          icon: const Icon(Icons.open_in_browser, size: 16),
                          label: const Text('Buka di Browser', style: TextStyle(fontSize: 12)),
                          style: ElevatedButton.styleFrom(
                            backgroundColor: AppTheme.dark,
                            foregroundColor: Colors.white,
                            elevation: 0,
                            shape: RoundedRectangleBorder(borderRadius: BorderRadius.circular(10)),
                          ),
                        ),
                      ],
                    ),
                  ],
                ),
              ),
            ),
        ],
      ),
      bottomNavigationBar: _pageCount > 0
          ? Container(
              padding: const EdgeInsets.symmetric(horizontal: 16, vertical: 10),
              decoration: BoxDecoration(
                color: Colors.white,
                border: const Border(top: BorderSide(color: Color(0xFFE5E7EB))),
                boxShadow: [
                  BoxShadow(
                    color: Colors.black.withValues(alpha: 0.04),
                    blurRadius: 10,
                    offset: const Offset(0, -3),
                  ),
                ],
              ),
              child: SafeArea(
                child: Row(
                  mainAxisAlignment: MainAxisAlignment.spaceBetween,
                  children: [
                    // Zoom Controls
                    Row(
                      children: [
                        _buildCircleActionButton(
                          icon: Icons.zoom_out,
                          tooltip: 'Zoom Out',
                          onPressed: () {
                            _pdfViewerController.zoomLevel = (_pdfViewerController.zoomLevel - 0.25).clamp(1.0, 3.0);
                          },
                        ),
                        const SizedBox(width: 6),
                        _buildCircleActionButton(
                          icon: Icons.zoom_in,
                          tooltip: 'Zoom In',
                          onPressed: () {
                            _pdfViewerController.zoomLevel = (_pdfViewerController.zoomLevel + 0.25).clamp(1.0, 3.0);
                          },
                        ),
                      ],
                    ),

                    // Page Navigation
                    Row(
                      children: [
                        IconButton(
                          icon: const Icon(Icons.chevron_left, size: 24),
                          color: _currentPage > 1 ? AppTheme.dark : const Color(0xFFD1D5DB),
                          onPressed: _currentPage > 1
                              ? () => _pdfViewerController.previousPage()
                              : null,
                          tooltip: 'Halaman Sebelumnya',
                        ),
                        InkWell(
                          onTap: _showJumpToPageDialog,
                          borderRadius: BorderRadius.circular(8),
                          child: Container(
                            padding: const EdgeInsets.symmetric(horizontal: 10, vertical: 6),
                            decoration: BoxDecoration(
                              color: const Color(0xFFF3F4F6),
                              borderRadius: BorderRadius.circular(8),
                              border: Border.all(color: const Color(0xFFE5E7EB)),
                            ),
                            child: Row(
                              children: [
                                Text(
                                  '$_currentPage / $_pageCount',
                                  style: const TextStyle(
                                    fontSize: 12,
                                    fontWeight: FontWeight.bold,
                                    color: AppTheme.dark,
                                  ),
                                ),
                                const SizedBox(width: 4),
                                const Icon(Icons.keyboard_arrow_down, size: 14, color: Color(0xFF6B7280)),
                              ],
                            ),
                          ),
                        ),
                        IconButton(
                          icon: const Icon(Icons.chevron_right, size: 24),
                          color: _currentPage < _pageCount ? AppTheme.dark : const Color(0xFFD1D5DB),
                          onPressed: _currentPage < _pageCount
                              ? () => _pdfViewerController.nextPage()
                              : null,
                          tooltip: 'Halaman Selanjutnya',
                        ),
                      ],
                    ),

                    // Jump Page action button
                    _buildCircleActionButton(
                      icon: Icons.find_in_page,
                      tooltip: 'Lompat Halaman',
                      onPressed: _showJumpToPageDialog,
                    ),
                  ],
                ),
              ),
            )
          : null,
    );
  }

  Widget _buildCircleActionButton({
    required IconData icon,
    required String tooltip,
    required VoidCallback onPressed,
  }) {
    return Material(
      color: const Color(0xFFF9FAFB),
      shape: const CircleBorder(side: BorderSide(color: Color(0xFFE5E7EB))),
      child: IconButton(
        icon: Icon(icon, size: 18, color: AppTheme.dark),
        onPressed: onPressed,
        tooltip: tooltip,
        constraints: const BoxConstraints(minWidth: 36, minHeight: 36),
        padding: EdgeInsets.zero,
      ),
    );
  }
}
