# LION Face Biometric Sidecar

Service Python stateless berbasis **FastAPI + InsightFace** untuk ekstraksi embedding wajah, validasi kualitas gambar, dan pemeriksaan liveness/anti-spoofing.

## Cara Menjalankan
```bash
cd cms/face_service
python -m venv .venv
.venv\Scripts\activate
pip install -r requirements.txt
uvicorn app:app --host 0.0.0.0 --port 8001
```

## Endpoint
- `GET /health` — Cek status service.
- `POST /extract` — Memerlukan header `X-API-Key`. Menerima array base64 gambar, memvalidasi kualitas + liveness, dan mengembalikan vektor embedding 512 dimensi (tanpa menyimpan gambar ke disk).

