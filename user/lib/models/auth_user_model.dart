class AuthUserModel {
  final int id;
  final String name;
  final String email;
  final String nipKtp;
  final String role;
  final String userType; // 'internal' | 'external'
  final String institution;
  final String unitKerja;
  final String whatsapp;
  final bool isEmailVerified;
  final bool isActive;

  AuthUserModel({
    required this.id,
    required this.name,
    required this.email,
    this.nipKtp = '',
    this.role = 'external',
    this.userType = 'external',
    this.institution = '',
    this.unitKerja = '',
    this.whatsapp = '',
    this.isEmailVerified = false,
    this.isActive = true,
  });

  bool get isInternal => userType == 'internal';

  factory AuthUserModel.fromJson(Map<String, dynamic> json) {
    return AuthUserModel(
      id: (json['id'] as num?)?.toInt() ?? 0,
      name: (json['name'] ?? '').toString(),
      email: (json['email'] ?? '').toString(),
      nipKtp: (json['nip_ktp'] ?? '').toString(),
      role: (json['role'] ?? 'external').toString(),
      userType: (json['user_type'] ?? 'external').toString(),
      institution: (json['institution'] ?? '').toString(),
      unitKerja: (json['unit_kerja'] ?? '').toString(),
      whatsapp: (json['whatsapp'] ?? '').toString(),
      isEmailVerified: json['is_email_verified'] == true,
      isActive: json['is_active'] ?? true,
    );
  }

  Map<String, dynamic> toJson() => {
        'id': id,
        'name': name,
        'email': email,
        'nip_ktp': nipKtp,
        'role': role,
        'user_type': userType,
        'institution': institution,
        'unit_kerja': unitKerja,
        'whatsapp': whatsapp,
        'is_email_verified': isEmailVerified,
        'is_active': isActive,
      };
}

