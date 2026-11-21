import '../services/api_service.dart';

class CollectionModel {
  final int id;
  final String title;
  final String category;
  final String? description;
  final String? filePath;
  final String? fileType;
  final String? fileSize;
  final String? createdAt;
  final String? regNumber;
  final String? author;

  CollectionModel({
    required this.id,
    required this.title,
    required this.category,
    this.description,
    this.filePath,
    this.fileType = 'pdf',
    this.fileSize,
    this.createdAt,
    this.regNumber,
    this.author,
  });

  factory CollectionModel.fromJson(Map<String, dynamic> json) {
    final rawPath = json['file_path'] ?? json['pdf_file'] ?? json['file_url'];
    
    // Parse Category Name
    String catName = 'Dokumen Digital';
    if (json['category'] != null) {
      if (json['category'] is Map) {
        catName = json['category']['name'] ?? json['category']['code'] ?? 'Dokumen Digital';
      } else if (json['category'] is String) {
        catName = json['category'];
      }
    } else if (json['collection_type'] != null) {
      catName = json['collection_type'].toString().toUpperCase();
    }

    return CollectionModel(
      id: json['id'] is int ? json['id'] : int.tryParse('${json['id']}') ?? 0,
      title: json['title'] ?? 'Koleksi Digital PDF',
      category: catName,
      description: json['synopsis'] ?? json['description'],
      filePath: ApiService.resolveUrl(rawPath),
      fileType: json['file_type'] ?? 'pdf',
      fileSize: json['file_size'] ?? 'PDF',
      createdAt: json['created_at']?.toString(),
      regNumber: json['reg_number'],
      author: json['author'],
    );
  }
}
