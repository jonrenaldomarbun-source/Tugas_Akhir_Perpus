import 'package:flutter/material.dart';
import 'package:intl/intl.dart';
import '../models/book_model.dart';
import '../models/collection_model.dart';
import '../models/visitor_model.dart';
import '../services/api_service.dart';
import '../services/session_service.dart';
import '../theme/app_theme.dart';
import '../widgets/responsive_layout.dart';
import 'booking_buku_screen.dart';
import 'pdf_viewer_screen.dart';

class KatalogKoleksiScreen extends StatefulWidget {
  const KatalogKoleksiScreen({super.key});

  @override
  State<KatalogKoleksiScreen> createState() => _KatalogKoleksiScreenState();
}

class _KatalogKoleksiScreenState extends State<KatalogKoleksiScreen> {
  int _activeTabIndex = 0; // 0: Buku Fisik, 1: PDF Digital
  final _searchCtrl = TextEditingController();

  List<BookModel> _books = [];
  List<CollectionModel> _collections = [];

  bool _isLoading = true;
  VisitorModel? _visitor;
  String _selectedCategory = 'Semua Kategori & Subjek';

  List<String> _categories = [
    'Semua Kategori & Subjek',
    'Audit Keuangan',
    'Ilmu Hukum',
    'Ilmu Ekonomi',
    'Administrasi Negara',
    'Kesehatan',
    'Ilmu Sosial',
    'Ilmu Politik dan Pemerintahan',
    'Bahasa',
    'Teknologi dan Ilmu-ilmu Terapan',
    'Manajemen',
    'Kesenian-Olahraga-Arsitektur-Fotografi',
  ];

  @override
  void initState() {
    super.initState();
    _loadVisitorSession();
    _loadData();
  }

  Future<void> _loadVisitorSession() async {
    final v = await SessionService.getVisitorSession();
    if (mounted) {
      setState(() {
        _visitor = v;
      });
    }
  }

  Future<void> _loadData() async {
    setState(() => _isLoading = true);

    final catParam = _selectedCategory == 'Semua Kategori & Subjek' ? '' : _selectedCategory;
    final searchParam = _searchCtrl.text.trim();

    final booksResult = await ApiService.getBooks(search: searchParam, category: catParam);
    final collectionsResult = await ApiService.getCollections(search: searchParam, category: catParam);

    final Set<String> dynamicCats = {'Semua Kategori & Subjek'};
    dynamicCats.addAll(_categories);
    for (var b in booksResult) {
      if (b.category != null && b.category!.isNotEmpty) dynamicCats.add(b.category!);
      if (b.subject != null && b.subject!.isNotEmpty) dynamicCats.add(b.subject!);
    }
    for (var c in collectionsResult) {
      if (c.category.isNotEmpty) dynamicCats.add(c.category);
    }

    if (mounted) {
      setState(() {
        _books = booksResult;
        _collections = collectionsResult;
        _categories = dynamicCats.toList();
        _isLoading = false;
      });
    }
  }

  String _formatDate(String? rawDate) {
    if (rawDate == null || rawDate.isEmpty) return 'Terbaru';
    try {
      final parsed = DateTime.parse(rawDate);
      return DateFormat('dd MMM yyyy').format(parsed);
    } catch (_) {
      return rawDate;
    }
  }

  @override
  void dispose() {
    _searchCtrl.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final isMobile = ResponsiveBreakpoints.isMobile(context);

    return Scaffold(
      backgroundColor: AppTheme.bodyStart,
      appBar: AppBar(
        title: const Text('Daftar Koleksi & Katalog'),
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
                  label: const Text(
                    'Kembali ke Beranda',
                    style: TextStyle(color: Color(0xFF6B7280), fontSize: 13, fontWeight: FontWeight.bold),
                  ),
                  style: TextButton.styleFrom(
                    backgroundColor: Colors.white,
                    padding: const EdgeInsets.symmetric(horizontal: 14, vertical: 8),
                    shape: RoundedRectangleBorder(
                      borderRadius: BorderRadius.circular(10),
                      side: const BorderSide(color: Color(0xFFE5E7EB)),
                    ),
                  ),
                ),
              ),
            ),

            // Main Full Width Card
            ResponsiveContainer(
              maxWidth: 1200,
              padding: EdgeInsets.symmetric(horizontal: isMobile ? 12 : 24, vertical: 16),
              child: Container(
                padding: EdgeInsets.all(isMobile ? 14 : 28),
                decoration: BoxDecoration(
                  color: Colors.white,
                  borderRadius: BorderRadius.circular(20),
                  border: Border.all(color: const Color(0xFFE5E7EB)),
                  boxShadow: const [
                    BoxShadow(color: Colors.black12, blurRadius: 10, offset: Offset(0, 4)),
                  ],
                ),
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.stretch,
                  children: [
                    // Header Title & Subtitle
                    Row(
                      children: [
                        Container(
                          width: 40,
                          height: 40,
                          decoration: BoxDecoration(
                            color: AppTheme.goldLight,
                            borderRadius: BorderRadius.circular(10),
                          ),
                          child: const Icon(Icons.collections_bookmark, color: AppTheme.gold, size: 22),
                        ),
                        const SizedBox(width: 12),
                        const Expanded(
                          child: Column(
                            crossAxisAlignment: CrossAxisAlignment.start,
                            children: [
                              Text(
                                'Daftar Koleksi & Katalog Perpustakaan',
                                style: TextStyle(fontSize: 17, fontWeight: FontWeight.w900, color: AppTheme.dark),
                              ),
                              Text(
                                'Jelajahi katalog buku fisik perpustakaan atau baca dokumen koleksi PDF digital.',
                                style: TextStyle(fontSize: 11.5, color: Color(0xFF6B7280)),
                              ),
                            ],
                          ),
                        ),
                      ],
                    ),
                    const SizedBox(height: 20),

                    // Tab Selector Pills (Katalog Buku Fisik vs Koleksi PDF Digital)
                    Container(
                      padding: const EdgeInsets.all(4),
                      decoration: BoxDecoration(
                        color: const Color(0xFFF3F4F6),
                        borderRadius: BorderRadius.circular(14),
                      ),
                      child: Row(
                        children: [
                          Expanded(
                            child: InkWell(
                              onTap: () => setState(() => _activeTabIndex = 0),
                              borderRadius: BorderRadius.circular(10),
                              child: Container(
                                padding: const EdgeInsets.symmetric(vertical: 9),
                                decoration: BoxDecoration(
                                  color: _activeTabIndex == 0 ? AppTheme.dark : Colors.transparent,
                                  borderRadius: BorderRadius.circular(10),
                                ),
                                child: FittedBox(
                                  fit: BoxFit.scaleDown,
                                  child: Row(
                                    mainAxisAlignment: MainAxisAlignment.center,
                                    children: [
                                      Icon(Icons.book, size: 15, color: _activeTabIndex == 0 ? AppTheme.gold : const Color(0xFF6B7280)),
                                      const SizedBox(width: 6),
                                      Text(
                                        'Katalog Buku Fisik',
                                        style: TextStyle(
                                          fontSize: 12.5,
                                          fontWeight: FontWeight.bold,
                                          color: _activeTabIndex == 0 ? Colors.white : const Color(0xFF6B7280),
                                        ),
                                      ),
                                    ],
                                  ),
                                ),
                              ),
                            ),
                          ),
                          Expanded(
                            child: InkWell(
                              onTap: () => setState(() => _activeTabIndex = 1),
                              borderRadius: BorderRadius.circular(10),
                              child: Container(
                                padding: const EdgeInsets.symmetric(vertical: 9),
                                decoration: BoxDecoration(
                                  color: _activeTabIndex == 1 ? AppTheme.dark : Colors.transparent,
                                  borderRadius: BorderRadius.circular(10),
                                ),
                                child: FittedBox(
                                  fit: BoxFit.scaleDown,
                                  child: Row(
                                    mainAxisAlignment: MainAxisAlignment.center,
                                    children: [
                                      Icon(Icons.picture_as_pdf, size: 15, color: _activeTabIndex == 1 ? AppTheme.redBrand : const Color(0xFF6B7280)),
                                      const SizedBox(width: 6),
                                      Text(
                                        'Koleksi PDF Digital',
                                        style: TextStyle(
                                          fontSize: 12.5,
                                          fontWeight: FontWeight.bold,
                                          color: _activeTabIndex == 1 ? Colors.white : const Color(0xFF6B7280),
                                        ),
                                      ),
                                    ],
                                  ),
                                ),
                              ),
                            ),
                          ),
                        ],
                      ),
                    ),
                    const SizedBox(height: 16),

                    // Search & Filter Box
                    Container(
                      padding: const EdgeInsets.all(12),
                      decoration: BoxDecoration(
                        color: const Color(0xFFF9FAFB),
                        borderRadius: BorderRadius.circular(14),
                        border: Border.all(color: const Color(0xFFE5E7EB)),
                      ),
                      child: isMobile
                          ? Column(
                              children: [
                                TextField(
                                  controller: _searchCtrl,
                                  onSubmitted: (_) => _loadData(),
                                  style: const TextStyle(fontSize: 13),
                                  decoration: InputDecoration(
                                    hintText: 'Cari judul, pengarang, subjek...',
                                    prefixIcon: const Icon(Icons.search, color: AppTheme.gold, size: 20),
                                    suffixIcon: _searchCtrl.text.isNotEmpty
                                        ? IconButton(
                                            icon: const Icon(Icons.clear, size: 18),
                                            onPressed: () {
                                              _searchCtrl.clear();
                                              _loadData();
                                            },
                                          )
                                        : null,
                                  ),
                                ),
                                const SizedBox(height: 8),
                                DropdownButtonFormField<String>(
                                  initialValue: _categories.contains(_selectedCategory) ? _selectedCategory : 'Semua Kategori & Subjek',
                                  isExpanded: true,
                                  decoration: const InputDecoration(
                                    contentPadding: EdgeInsets.symmetric(horizontal: 10, vertical: 8),
                                    prefixIcon: Icon(Icons.filter_list, color: AppTheme.gold, size: 18),
                                  ),
                                  items: _categories.map((cat) {
                                    return DropdownMenuItem(
                                      value: cat,
                                      child: Text(cat, style: const TextStyle(fontSize: 11.5), overflow: TextOverflow.ellipsis),
                                    );
                                  }).toList(),
                                  onChanged: (val) {
                                    if (val != null) {
                                      setState(() => _selectedCategory = val);
                                      _loadData();
                                    }
                                  },
                                ),
                                const SizedBox(height: 8),
                                SizedBox(
                                  width: double.infinity,
                                  height: 38,
                                  child: ElevatedButton.icon(
                                    onPressed: _loadData,
                                    icon: const Icon(Icons.search, size: 15),
                                    label: const Text('Cari', style: TextStyle(fontSize: 12, fontWeight: FontWeight.bold)),
                                    style: ElevatedButton.styleFrom(backgroundColor: AppTheme.dark),
                                  ),
                                ),
                              ],
                            )
                          : Row(
                              children: [
                                Expanded(
                                  flex: 3,
                                  child: TextField(
                                    controller: _searchCtrl,
                                    onSubmitted: (_) => _loadData(),
                                    style: const TextStyle(fontSize: 13),
                                    decoration: InputDecoration(
                                      hintText: 'Cari judul buku, pengarang, subjek, call number...',
                                      prefixIcon: const Icon(Icons.search, color: AppTheme.gold, size: 20),
                                      suffixIcon: _searchCtrl.text.isNotEmpty
                                          ? IconButton(
                                              icon: const Icon(Icons.clear, size: 18),
                                              onPressed: () {
                                                _searchCtrl.clear();
                                                _loadData();
                                              },
                                            )
                                          : null,
                                    ),
                                  ),
                                ),
                                const SizedBox(width: 10),
                                Expanded(
                                  flex: 2,
                                  child: DropdownButtonFormField<String>(
                                    initialValue: _categories.contains(_selectedCategory) ? _selectedCategory : 'Semua Kategori & Subjek',
                                    isExpanded: true,
                                    decoration: const InputDecoration(
                                      contentPadding: EdgeInsets.symmetric(horizontal: 10, vertical: 8),
                                      prefixIcon: Icon(Icons.filter_list, color: AppTheme.gold, size: 18),
                                    ),
                                    items: _categories.map((cat) {
                                      return DropdownMenuItem(
                                        value: cat,
                                        child: Text(cat, style: const TextStyle(fontSize: 11.5), overflow: TextOverflow.ellipsis),
                                      );
                                    }).toList(),
                                    onChanged: (val) {
                                      if (val != null) {
                                        setState(() => _selectedCategory = val);
                                        _loadData();
                                      }
                                    },
                                  ),
                                ),
                                const SizedBox(width: 10),
                                SizedBox(
                                  height: 42,
                                  child: ElevatedButton.icon(
                                    onPressed: _loadData,
                                    icon: const Icon(Icons.search, size: 15),
                                    label: const Text('Cari', style: TextStyle(fontSize: 12.5, fontWeight: FontWeight.bold)),
                                    style: ElevatedButton.styleFrom(
                                      backgroundColor: AppTheme.dark,
                                      padding: const EdgeInsets.symmetric(horizontal: 18),
                                    ),
                                  ),
                                ),
                              ],
                            ),
                    ),
                    const SizedBox(height: 20),

                    // Content: Physical Books or Digital PDFs from Database
                    _isLoading
                        ? const Center(
                            child: Padding(
                              padding: EdgeInsets.all(40),
                              child: CircularProgressIndicator(color: AppTheme.gold),
                            ),
                          )
                        : _activeTabIndex == 0
                            ? _buildPhysicalBooksGrid()
                            : _buildPdfCollectionsGrid(),
                  ],
                ),
              ),
            ),
          ],
        ),
      ),
    );
  }

  // ════════════════════════════════════════════════════════════════════
  // 1. KATALOG BUKU FISIK (KOMPAK, RESPONSIF, SAMA PERSIS DENGAN CMS)
  // ════════════════════════════════════════════════════════════════════
  Widget _buildPhysicalBooksGrid() {
    if (_books.isEmpty) {
      return _buildEmptyState('Belum Ada Buku di Katalog', 'Buku yang Anda cari belum ditemukan atau belum tersedia di database perpustakaan.');
    }

    final isMobile = ResponsiveBreakpoints.isMobile(context);
    final isTablet = ResponsiveBreakpoints.isTablet(context);

    return LayoutBuilder(
      builder: (context, constraints) {
        // Max card width: Mobile ~160px (2 cols), Tablet ~175px (3-4 cols), Desktop ~185px (5-7 cols)
        final double maxExtent = isMobile ? 160 : (isTablet ? 175 : 185);
        final double aspectRatio = isMobile ? 0.49 : 0.53;

        return GridView.builder(
          shrinkWrap: true,
          physics: const NeverScrollableScrollPhysics(),
          gridDelegate: SliverGridDelegateWithMaxCrossAxisExtent(
            maxCrossAxisExtent: maxExtent,
            mainAxisSpacing: 14,
            crossAxisSpacing: 14,
            childAspectRatio: aspectRatio,
          ),
          itemCount: _books.length,
          itemBuilder: (context, index) {
            final book = _books[index];
            return _buildBookCard(book);
          },
        );
      },
    );
  }

  Widget _buildBookCard(BookModel book) {
    final isInternal = _visitor?.type == 'Internal';
    final isAvailable = book.status == 'Tersedia';

    return Container(
      decoration: BoxDecoration(
        color: Colors.white,
        borderRadius: BorderRadius.circular(14),
        border: Border.all(color: const Color(0xFFE5E7EB)),
        boxShadow: const [
          BoxShadow(color: Color(0x0A000000), blurRadius: 6, offset: Offset(0, 2)),
        ],
      ),
      clipBehavior: Clip.antiAlias,
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          // 1. Cover Image with Ratio 3/3.8 (Kompak, Elegan, Tidak Kebesaran)
          AspectRatio(
            aspectRatio: 3 / 3.8,
            child: Container(
              decoration: const BoxDecoration(
                color: Color(0xFFF3F4F6),
                borderRadius: BorderRadius.vertical(top: Radius.circular(14)),
              ),
              clipBehavior: Clip.antiAlias,
              child: Stack(
                fit: StackFit.expand,
                children: [
                  book.coverImage != null && book.coverImage!.isNotEmpty
                      ? Image.network(
                          book.coverImage!,
                          fit: BoxFit.cover,
                          errorBuilder: (context, error, stackTrace) => _buildNoCoverWidget(),
                          loadingBuilder: (context, child, loadingProgress) {
                            if (loadingProgress == null) return child;
                            return Container(
                              color: const Color(0xFFF3F4F6),
                              child: const Center(
                                child: SizedBox(
                                  width: 18,
                                  height: 18,
                                  child: CircularProgressIndicator(strokeWidth: 2, color: AppTheme.gold),
                                ),
                              ),
                            );
                          },
                        )
                      : _buildNoCoverWidget(),

                  // Subjek / Kategori Badge (Top Left)
                  if ((book.subject ?? book.category) != null && (book.subject ?? book.category)!.isNotEmpty)
                    Positioned(
                      top: 6,
                      left: 6,
                      child: Container(
                        constraints: const BoxConstraints(maxWidth: 95),
                        padding: const EdgeInsets.symmetric(horizontal: 6, vertical: 2.5),
                        decoration: BoxDecoration(
                          color: const Color(0xDD1F2937),
                          borderRadius: BorderRadius.circular(20),
                          boxShadow: const [BoxShadow(color: Colors.black26, blurRadius: 2)],
                        ),
                        child: Row(
                          mainAxisSize: MainAxisSize.min,
                          children: [
                            const Icon(Icons.local_offer, size: 8, color: Color(0xFFBFA15F)),
                            const SizedBox(width: 3),
                            Flexible(
                              child: Text(
                                (book.subject ?? book.category ?? '').toUpperCase(),
                                style: const TextStyle(
                                  color: Color(0xFFE5D5B5),
                                  fontSize: 8,
                                  fontWeight: FontWeight.bold,
                                  letterSpacing: 0.3,
                                ),
                                overflow: TextOverflow.ellipsis,
                              ),
                            ),
                          ],
                        ),
                      ),
                    ),

                  // Status Badge (Top Right)
                  Positioned(
                    top: 6,
                    right: 6,
                    child: Container(
                      padding: const EdgeInsets.symmetric(horizontal: 6, vertical: 2.5),
                      decoration: BoxDecoration(
                        color: isAvailable ? const Color(0xFF10B981) : const Color(0xFFEF4444),
                        borderRadius: BorderRadius.circular(5),
                        boxShadow: const [BoxShadow(color: Colors.black26, blurRadius: 2)],
                      ),
                      child: Text(
                        isAvailable ? 'Tersedia' : 'Dipinjam',
                        style: const TextStyle(
                          color: Colors.white,
                          fontSize: 8,
                          fontWeight: FontWeight.bold,
                        ),
                      ),
                    ),
                  ),
                ],
              ),
            ),
          ),

          // 2. Info Details & Buttons (Kompak & Bersih)
          Expanded(
            child: Padding(
              padding: const EdgeInsets.fromLTRB(8, 6, 8, 8),
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                mainAxisAlignment: MainAxisAlignment.spaceBetween,
                children: [
                  Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      // Title
                      Text(
                        book.title,
                        style: const TextStyle(
                          fontWeight: FontWeight.bold,
                          fontSize: 12,
                          color: Color(0xFF111827),
                          height: 1.15,
                        ),
                        maxLines: 2,
                        overflow: TextOverflow.ellipsis,
                      ),
                      const SizedBox(height: 2),
                      // Author
                      Row(
                        children: [
                          const Icon(Icons.person_outline, size: 11, color: Color(0xFF9CA3AF)),
                          const SizedBox(width: 3),
                          Expanded(
                            child: Text(
                              book.author ?? '—',
                              style: const TextStyle(fontSize: 10, color: Color(0xFF6B7280)),
                              maxLines: 1,
                              overflow: TextOverflow.ellipsis,
                            ),
                          ),
                        ],
                      ),
                      if (book.bookNumber.isNotEmpty) ...[
                        const SizedBox(height: 3),
                        // Book Number Badge
                        Container(
                          padding: const EdgeInsets.symmetric(horizontal: 5, vertical: 1.5),
                          decoration: BoxDecoration(
                            color: const Color(0xFFF3F4F6),
                            borderRadius: BorderRadius.circular(4),
                            border: Border.all(color: const Color(0xFFE5E7EB)),
                          ),
                          child: Text(
                            'No: ${book.bookNumber}',
                            style: const TextStyle(
                              fontSize: 9,
                              fontFamily: 'monospace',
                              color: Color(0xFF4B5563),
                              fontWeight: FontWeight.w600,
                            ),
                            overflow: TextOverflow.ellipsis,
                          ),
                        ),
                      ],
                    ],
                  ),

                  // Action Buttons:
                  // If Internal: Detail + Pinjam
                  // If Eksternal: Full-Width Detail Button
                  if (isInternal)
                    Row(
                      children: [
                        Expanded(
                          child: SizedBox(
                            height: 28,
                            child: ElevatedButton.icon(
                              onPressed: () => _showBookDetailModal(book),
                              icon: const Icon(Icons.info_outline, size: 11, color: Color(0xFF374151)),
                              label: const Text('Detail', style: TextStyle(fontSize: 10, fontWeight: FontWeight.bold, color: Color(0xFF374151))),
                              style: ElevatedButton.styleFrom(
                                backgroundColor: const Color(0xFFF3F4F6),
                                elevation: 0,
                                padding: EdgeInsets.zero,
                                shape: RoundedRectangleBorder(
                                  borderRadius: BorderRadius.circular(6),
                                  side: const BorderSide(color: Color(0xFFE5E7EB)),
                                ),
                              ),
                            ),
                          ),
                        ),
                        const SizedBox(width: 4),
                        Expanded(
                          child: SizedBox(
                            height: 28,
                            child: ElevatedButton.icon(
                              onPressed: () {
                                Navigator.push(
                                  context,
                                  MaterialPageRoute(builder: (_) => BookingBukuScreen(initialBook: book)),
                                );
                              },
                              icon: const Icon(Icons.front_hand, size: 10, color: AppTheme.gold),
                              label: const Text('Pinjam', style: TextStyle(fontSize: 10, fontWeight: FontWeight.bold, color: Colors.white)),
                              style: ElevatedButton.styleFrom(
                                backgroundColor: AppTheme.dark,
                                elevation: 0,
                                padding: EdgeInsets.zero,
                                shape: RoundedRectangleBorder(borderRadius: BorderRadius.circular(6)),
                              ),
                            ),
                          ),
                        ),
                      ],
                    )
                  else
                    // Eksternal / Tamu -> FULL-WIDTH DETAIL BUTTON
                    SizedBox(
                      width: double.infinity,
                      height: 30,
                      child: ElevatedButton.icon(
                        onPressed: () => _showBookDetailModal(book),
                        icon: const Icon(Icons.info_outline, size: 12, color: Color(0xFF1E293B)),
                        label: const Text(
                          'Lihat Detail',
                          style: TextStyle(
                            fontSize: 11,
                            fontWeight: FontWeight.bold,
                            color: Color(0xFF1E293B),
                          ),
                        ),
                        style: ElevatedButton.styleFrom(
                          backgroundColor: const Color(0xFFF3F4F6),
                          elevation: 0,
                          padding: EdgeInsets.zero,
                          shape: RoundedRectangleBorder(
                            borderRadius: BorderRadius.circular(6),
                            side: const BorderSide(color: Color(0xFFE5E7EB)),
                          ),
                        ),
                      ),
                    ),
                ],
              ),
            ),
          ),
        ],
      ),
    );
  }

  // ════════════════════════════════════════════════════════════════════
  // 2. KOLEKSI PDF DIGITAL GRID (RESPONSIF & SAMA PERSIS CMS)
  // ════════════════════════════════════════════════════════════════════
  Widget _buildPdfCollectionsGrid() {
    if (_collections.isEmpty) {
      return _buildEmptyState('Belum Ada Dokumen PDF', 'Koleksi PDF digital belum ditemukan atau belum diunggah oleh administrator di database.');
    }

    final isMobile = ResponsiveBreakpoints.isMobile(context);

    return GridView.builder(
      shrinkWrap: true,
      physics: const NeverScrollableScrollPhysics(),
      gridDelegate: SliverGridDelegateWithMaxCrossAxisExtent(
        maxCrossAxisExtent: isMobile ? 380 : 360,
        mainAxisSpacing: 14,
        crossAxisSpacing: 14,
        childAspectRatio: isMobile ? 2.1 : 1.75,
      ),
      itemCount: _collections.length,
      itemBuilder: (context, index) {
        final col = _collections[index];

        return Container(
          decoration: BoxDecoration(
            color: Colors.white,
            borderRadius: BorderRadius.circular(16),
            border: Border.all(color: const Color(0xFFE5E7EB)),
            boxShadow: const [
              BoxShadow(color: Colors.black12, blurRadius: 4, offset: Offset(0, 2)),
            ],
          ),
          padding: const EdgeInsets.all(14),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            mainAxisAlignment: MainAxisAlignment.spaceBetween,
            children: [
              Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  // Header Badges: Category + File Size
                  Row(
                    mainAxisAlignment: MainAxisAlignment.spaceBetween,
                    children: [
                      Flexible(
                        child: Container(
                          padding: const EdgeInsets.symmetric(horizontal: 7, vertical: 3),
                          decoration: BoxDecoration(
                            color: const Color(0xFFF5EBD7),
                            borderRadius: BorderRadius.circular(16),
                            border: Border.all(color: AppTheme.gold.withValues(alpha: 0.3)),
                          ),
                          child: Row(
                            mainAxisSize: MainAxisSize.min,
                            children: [
                              const Icon(Icons.tag, size: 10, color: Color(0xFF8A6E2F)),
                              const SizedBox(width: 3),
                              Flexible(
                                child: Text(
                                  col.category.isNotEmpty ? col.category : 'Katalog PDF',
                                  style: const TextStyle(fontSize: 9.5, color: Color(0xFF8A6E2F), fontWeight: FontWeight.bold),
                                  overflow: TextOverflow.ellipsis,
                                ),
                              ),
                            ],
                          ),
                        ),
                      ),
                      const SizedBox(width: 6),
                      Container(
                        padding: const EdgeInsets.symmetric(horizontal: 7, vertical: 3),
                        decoration: BoxDecoration(
                          color: const Color(0xFFF3F4F6),
                          borderRadius: BorderRadius.circular(16),
                          border: Border.all(color: const Color(0xFFE5E7EB)),
                        ),
                        child: Row(
                          mainAxisSize: MainAxisSize.min,
                          children: [
                            const Icon(Icons.storage, size: 10, color: Color(0xFF6B7280)),
                            const SizedBox(width: 3),
                            Text(
                              col.fileSize ?? 'PDF',
                              style: const TextStyle(fontSize: 9.5, color: Color(0xFF6B7280), fontWeight: FontWeight.w600),
                            ),
                          ],
                        ),
                      ),
                    ],
                  ),
                  const SizedBox(height: 8),

                  // Title & Date
                  Text(
                    col.title,
                    style: const TextStyle(fontWeight: FontWeight.bold, fontSize: 12.5, color: AppTheme.dark, height: 1.2),
                    maxLines: 2,
                    overflow: TextOverflow.ellipsis,
                  ),
                  const SizedBox(height: 3),
                  Row(
                    children: [
                      const Icon(Icons.calendar_today, size: 10, color: Color(0xFF9CA3AF)),
                      const SizedBox(width: 3),
                      Text(
                        _formatDate(col.createdAt),
                        style: const TextStyle(fontSize: 10, color: Color(0xFF9CA3AF)),
                      ),
                    ],
                  ),

                  // Description if present
                  if (col.description != null && col.description!.isNotEmpty) ...[
                    const SizedBox(height: 6),
                    Container(
                      padding: const EdgeInsets.all(6),
                      decoration: BoxDecoration(
                        color: const Color(0xFFF9FAFB),
                        borderRadius: BorderRadius.circular(6),
                        border: Border.all(color: const Color(0xFFF3F4F6)),
                      ),
                      child: Text(
                        col.description!,
                        style: const TextStyle(fontSize: 10.5, color: Color(0xFF6B7280), height: 1.25),
                        maxLines: 2,
                        overflow: TextOverflow.ellipsis,
                      ),
                    ),
                  ],
                ],
              ),

              // Action Button: Baca PDF
              Padding(
                padding: const EdgeInsets.only(top: 8),
                child: SizedBox(
                  width: double.infinity,
                  height: 34,
                  child: ElevatedButton.icon(
                    onPressed: () => _openPdfViewer(col),
                    icon: const Icon(Icons.menu_book, size: 14, color: AppTheme.gold),
                    label: const Text('Baca PDF', style: TextStyle(fontSize: 11, fontWeight: FontWeight.bold)),
                    style: ElevatedButton.styleFrom(
                      backgroundColor: AppTheme.dark,
                      foregroundColor: Colors.white,
                      elevation: 0,
                      padding: EdgeInsets.zero,
                      shape: RoundedRectangleBorder(borderRadius: BorderRadius.circular(8)),
                    ),
                  ),
                ),
              ),
            ],
          ),
        );
      },
    );
  }

  void _openPdfViewer(CollectionModel col) {
    ApiService.trackCardClick('koleksi');
    final rawUrl = col.filePath;
    if (rawUrl == null || rawUrl.trim().isEmpty) {
      ScaffoldMessenger.of(context).showSnackBar(
        const SnackBar(
          content: Text('Tautan dokumen PDF tidak tersedia.'),
          backgroundColor: AppTheme.redBrand,
        ),
      );
      return;
    }

    final fullUrl = ApiService.resolveUrl(rawUrl);
    Navigator.push(
      context,
      MaterialPageRoute(
        builder: (context) => PdfViewerScreen(
          title: col.title,
          url: fullUrl,
          category: col.category,
          fileSize: col.fileSize,
        ),
      ),
    );
  }


  Widget _buildNoCoverWidget() {
    return Container(
      color: const Color(0xFFF3F4F6),
      child: const Center(
        child: Column(
          mainAxisAlignment: MainAxisAlignment.center,
          children: [
            Icon(Icons.menu_book, size: 30, color: Color(0xFF9CA3AF)),
            SizedBox(height: 4),
            Text(
              'No Cover',
              style: TextStyle(fontSize: 9.5, color: Color(0xFF9CA3AF), fontWeight: FontWeight.w600),
            ),
          ],
        ),
      ),
    );
  }

  Widget _buildEmptyState(String title, String desc) {
    return Container(
      padding: const EdgeInsets.all(32),
      alignment: Alignment.center,
      child: Column(
        children: [
          const Icon(Icons.menu_book, size: 40, color: Color(0xFFD1D5DB)),
          const SizedBox(height: 10),
          Text(title, style: const TextStyle(fontSize: 15, fontWeight: FontWeight.bold, color: AppTheme.dark)),
          const SizedBox(height: 4),
          Text(desc, style: const TextStyle(fontSize: 11.5, color: Color(0xFF9CA3AF)), textAlign: TextAlign.center),
        ],
      ),
    );
  }

  // ════════════════════════════════════════════════════════════════════
  // 3. DETAIL MODAL DIALOG
  // ════════════════════════════════════════════════════════════════════
  void _showBookDetailModal(BookModel book) {
    final isInternal = _visitor?.type == 'Internal';
    final isMobile = ResponsiveBreakpoints.isMobile(context);

    showDialog(
      context: context,
      barrierDismissible: true,
      builder: (ctx) {
        return Dialog(
          shape: RoundedRectangleBorder(borderRadius: BorderRadius.circular(20)),
          insetPadding: const EdgeInsets.symmetric(horizontal: 14, vertical: 20),
          clipBehavior: Clip.antiAlias,
          child: ConstrainedBox(
            constraints: const BoxConstraints(maxWidth: 720, maxHeight: 640),
            child: Column(
              mainAxisSize: MainAxisSize.min,
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [
                // Modal Header
                Container(
                  padding: const EdgeInsets.symmetric(horizontal: 16, vertical: 14),
                  color: AppTheme.dark,
                  child: Row(
                    mainAxisAlignment: MainAxisAlignment.spaceBetween,
                    children: [
                      const Row(
                        children: [
                          Icon(Icons.book, color: AppTheme.gold, size: 18),
                          SizedBox(width: 8),
                          Text(
                            'Detail Informasi Buku',
                            style: TextStyle(color: Colors.white, fontSize: 15, fontWeight: FontWeight.bold),
                          ),
                        ],
                      ),
                      IconButton(
                        onPressed: () => Navigator.pop(ctx),
                        icon: const Icon(Icons.close, color: Colors.white70, size: 18),
                        padding: EdgeInsets.zero,
                        constraints: const BoxConstraints(),
                        tooltip: 'Tutup',
                      ),
                    ],
                  ),
                ),

                // Modal Body
                Flexible(
                  child: SingleChildScrollView(
                    padding: EdgeInsets.all(isMobile ? 14 : 20),
                    child: isMobile
                        ? Column(
                            crossAxisAlignment: CrossAxisAlignment.start,
                            children: [
                              Center(child: _buildModalCoverCard(book)),
                              const SizedBox(height: 14),
                              _buildModalBookDetails(book),
                            ],
                          )
                        : Row(
                            crossAxisAlignment: CrossAxisAlignment.start,
                            children: [
                              _buildModalCoverCard(book),
                              const SizedBox(width: 20),
                              Expanded(child: _buildModalBookDetails(book)),
                            ],
                          ),
                  ),
                ),

                // Modal Footer Actions
                Container(
                  padding: const EdgeInsets.symmetric(horizontal: 16, vertical: 12),
                  decoration: const BoxDecoration(
                    color: Color(0xFFF9FAFB),
                    border: Border(top: BorderSide(color: Color(0xFFE5E7EB))),
                  ),
                  child: Row(
                    children: [
                      if (isInternal) ...[
                        Expanded(
                          child: ElevatedButton.icon(
                            onPressed: () {
                              Navigator.pop(ctx);
                              Navigator.push(
                                context,
                                MaterialPageRoute(builder: (_) => BookingBukuScreen(initialBook: book)),
                              );
                            },
                            icon: const Icon(Icons.front_hand, size: 14, color: AppTheme.gold),
                            label: const Text('Pinjam Buku Ini', style: TextStyle(fontWeight: FontWeight.bold, fontSize: 12)),
                            style: ElevatedButton.styleFrom(
                              backgroundColor: AppTheme.dark,
                              foregroundColor: Colors.white,
                              padding: const EdgeInsets.symmetric(vertical: 10),
                              shape: RoundedRectangleBorder(borderRadius: BorderRadius.circular(10)),
                            ),
                          ),
                        ),
                        const SizedBox(width: 10),
                      ],
                      Expanded(
                        flex: isInternal ? 0 : 1,
                        child: OutlinedButton(
                          onPressed: () => Navigator.pop(ctx),
                          style: OutlinedButton.styleFrom(
                            backgroundColor: Colors.white,
                            foregroundColor: const Color(0xFF4B5563),
                            side: const BorderSide(color: Color(0xFFD1D5DB)),
                            padding: const EdgeInsets.symmetric(horizontal: 20, vertical: 10),
                            shape: RoundedRectangleBorder(borderRadius: BorderRadius.circular(10)),
                          ),
                          child: const Text('Tutup', style: TextStyle(fontWeight: FontWeight.bold, fontSize: 12)),
                        ),
                      ),
                    ],
                  ),
                ),
              ],
            ),
          ),
        );
      },
    );
  }

  Widget _buildModalCoverCard(BookModel book) {
    return Container(
      width: 140,
      height: 190,
      decoration: BoxDecoration(
        color: const Color(0xFFF9FAFB),
        borderRadius: BorderRadius.circular(14),
        border: Border.all(color: const Color(0xFFE5E7EB)),
        boxShadow: const [BoxShadow(color: Colors.black12, blurRadius: 4, offset: Offset(0, 2))],
      ),
      clipBehavior: Clip.antiAlias,
      child: book.coverImage != null && book.coverImage!.isNotEmpty
          ? Image.network(
              book.coverImage!,
              fit: BoxFit.cover,
              errorBuilder: (context, error, stackTrace) => _buildNoCoverWidget(),
            )
          : _buildNoCoverWidget(),
    );
  }

  Widget _buildModalBookDetails(BookModel book) {
    final subj = book.subject ?? book.category ?? 'Umum';
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Text(
          book.title,
          style: const TextStyle(fontSize: 16, fontWeight: FontWeight.w900, color: AppTheme.dark, height: 1.2),
        ),
        const SizedBox(height: 3),
        Text(
          book.author != null && book.author!.isNotEmpty ? '${book.author} (Pengarang)' : 'Pengarang tidak diketahui',
          style: const TextStyle(fontSize: 11.5, color: Color(0xFF6B7280)),
        ),
        const SizedBox(height: 8),
        // Subjek badge
        Container(
          padding: const EdgeInsets.symmetric(horizontal: 8, vertical: 3),
          decoration: BoxDecoration(
            color: const Color(0xFFFEF2F2),
            borderRadius: BorderRadius.circular(16),
            border: Border.all(color: const Color(0xFFFECACA)),
          ),
          child: Row(
            mainAxisSize: MainAxisSize.min,
            children: [
              const Icon(Icons.tag, size: 10, color: AppTheme.redBrand),
              const SizedBox(width: 3),
              Text(
                subj,
                style: const TextStyle(fontSize: 10, color: AppTheme.redBrand, fontWeight: FontWeight.bold),
              ),
            ],
          ),
        ),
        const SizedBox(height: 10),

        // Metadata Table
        Container(
          decoration: BoxDecoration(
            color: Colors.white,
            borderRadius: BorderRadius.circular(10),
            border: Border.all(color: const Color(0xFFE5E7EB)),
          ),
          clipBehavior: Clip.antiAlias,
          child: Column(
            children: [
              _buildTableRow('Edisi', book.edition ?? '—', isFirst: true),
              _buildTableRow('Penerbit', book.publisher ?? '—'),
              _buildTableRow('Deskripsi Fisik', book.physicalDescription ?? book.description ?? '—'),
              _buildTableRow('ISBN', book.isbn ?? '—', isMono: true),
              _buildTableRow('Subjek', subj),
              _buildTableRow('Bahasa', book.language ?? 'Indonesia'),
              _buildTableRow('Call Number', book.bookNumber, isMono: true, isLast: true),
            ],
          ),
        ),
      ],
    );
  }

  Widget _buildTableRow(String label, String value, {bool isFirst = false, bool isLast = false, bool isMono = false}) {
    return Container(
      decoration: BoxDecoration(
        border: isLast ? null : const Border(bottom: BorderSide(color: Color(0xFFE5E7EB))),
      ),
      child: Row(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Container(
            width: 105,
            padding: const EdgeInsets.symmetric(horizontal: 10, vertical: 6),
            color: const Color(0xFFF9FAFB),
            child: Text(
              label,
              style: const TextStyle(fontSize: 11, fontWeight: FontWeight.w600, color: Color(0xFF4B5563)),
            ),
          ),
          Container(width: 1, height: 28, color: const Color(0xFFE5E7EB)),
          Expanded(
            child: Padding(
              padding: const EdgeInsets.symmetric(horizontal: 10, vertical: 6),
              child: Text(
                value,
                style: TextStyle(
                  fontSize: 11,
                  color: const Color(0xFF1F2937),
                  fontFamily: isMono ? 'monospace' : null,
                  fontWeight: isMono ? FontWeight.w600 : FontWeight.normal,
                ),
              ),
            ),
          ),
        ],
      ),
    );
  }
}
