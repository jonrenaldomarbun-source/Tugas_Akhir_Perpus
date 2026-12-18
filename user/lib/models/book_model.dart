import '../services/api_service.dart';

class BookModel {
  final int id;
  final String bookNumber;
  final String? ddcCode;
  final String title;
  final String? author;
  final String? category;
  final String? description;
  final String? edition;
  final String? publisher;
  final String? physicalDescription;
  final String? bookYear;
  final String? isbn;
  final String? subject;
  final String? language;
  final String? coverImage;
  final int stock;
  final String status;

  BookModel({
    required this.id,
    required this.bookNumber,
    this.ddcCode,
    required this.title,
    this.author,
    this.category,
    this.description,
    this.edition,
    this.publisher,
    this.physicalDescription,
    this.bookYear,
    this.isbn,
    this.subject,
    this.language,
    this.coverImage,
    this.stock = 1,
    this.status = 'Tersedia',
  });

  factory BookModel.fromJson(Map<String, dynamic> json) {
    final rawCover = json['cover_url'] ?? json['cover_image_url'] ?? json['cover_image'] ?? json['cover_sampul'];
    
    // Parse Stock & Status
    final stockAvailable = json['stock_available'] is int
        ? json['stock_available'] as int
        : (json['stock'] is int ? json['stock'] as int : int.tryParse('${json['stock_available'] ?? json['stock']}') ?? 1);

    final rawStatus = (json['status'] ?? '').toString().toLowerCase();
    String normalizedStatus = 'Tersedia';
    if (rawStatus == 'borrowed' || rawStatus == 'dipinjam' || stockAvailable <= 0) {
      normalizedStatus = 'Dipinjam';
    }

    // Parse Category Name
    String catName = 'Umum';
    if (json['category'] != null) {
      if (json['category'] is Map) {
        catName = json['category']['name'] ?? json['category']['code'] ?? 'Umum';
      } else if (json['category'] is String) {
        catName = json['category'];
      }
    } else if (json['category_name'] != null) {
      catName = json['category_name'];
    }

    // Parse Book Call Number / BMN Code
    final bmn = json['bmn_code']?.toString();
    final ddc = json['ddc_code']?.toString();
    final bookNum = (bmn != null && bmn.isNotEmpty)
        ? bmn
        : ((ddc != null && ddc.isNotEmpty) ? ddc : (json['book_number'] ?? 'BK-${json['id']}'));

    return BookModel(
      id: json['id'] is int ? json['id'] : int.tryParse('${json['id']}') ?? 0,
      bookNumber: bookNum,
      ddcCode: (ddc != null && ddc.isNotEmpty) ? ddc : null,
      title: json['title'] ?? json['judul_buku'] ?? 'Untitled',
      author: json['author'] ?? json['pengarang'],
      category: catName,
      description: json['synopsis'] ?? json['description'] ?? json['deskripsi'],
      edition: json['edition'] ?? json['edisi'],
      publisher: json['publisher'] ?? json['penerbit'],
      physicalDescription: json['physical_desc'] ?? json['physical_description'] ?? json['deskripsi_fisik'],
      bookYear: json['publish_year']?.toString() ?? json['book_year']?.toString() ?? json['tahun_terbit']?.toString(),
      isbn: json['isbn'],
      subject: catName,
      language: json['language'] ?? json['bahasa'] ?? 'Indonesia',
      coverImage: ApiService.resolveUrl(rawCover),
      stock: stockAvailable,
      status: normalizedStatus,
    );
  }

  @override
  bool operator ==(Object other) =>
      identical(this, other) ||
      other is BookModel &&
          runtimeType == other.runtimeType &&
          id == other.id &&
          bookNumber == other.bookNumber;

  @override
  int get hashCode => id.hashCode ^ bookNumber.hashCode;
}
