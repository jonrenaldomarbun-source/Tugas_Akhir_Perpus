class VisitorModel {
  final bool hasCheckedIn;
  final String type; // 'Internal' or 'Eksternal'
  final String name;
  final String email;
  final String? nip;
  final String? unitKerja;
  final String? nomorKtp;
  final String? instansi;
  final String? telepon;
  final String? checkInTime;

  VisitorModel({
    required this.hasCheckedIn,
    required this.type,
    required this.name,
    required this.email,
    this.nip,
    this.unitKerja,
    this.nomorKtp,
    this.instansi,
    this.telepon,
    this.checkInTime,
  });

  bool get isInternal => type == 'Internal';

  Map<String, dynamic> toJson() {
    return {
      'hasCheckedIn': hasCheckedIn,
      'type': type,
      'name': name,
      'email': email,
      'nip': nip,
      'unitKerja': unitKerja,
      'nomorKtp': nomorKtp,
      'instansi': instansi,
      'telepon': telepon,
      'checkInTime': checkInTime,
    };
  }

  factory VisitorModel.fromJson(Map<String, dynamic> json) {
    return VisitorModel(
      hasCheckedIn: json['hasCheckedIn'] ?? false,
      type: json['type'] ?? 'Eksternal',
      name: json['name'] ?? '',
      email: json['email'] ?? '',
      nip: json['nip'],
      unitKerja: json['unitKerja'],
      nomorKtp: json['nomorKtp'],
      instansi: json['instansi'],
      telepon: json['telepon'],
      checkInTime: json['checkInTime'],
    );
  }

  static VisitorModel empty() {
    return VisitorModel(
      hasCheckedIn: false,
      type: '',
      name: '',
      email: '',
    );
  }
}
