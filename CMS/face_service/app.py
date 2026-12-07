"""Stateless Face Recognition & Liveness Sidecar for Portal LION BPK Lampung."""

from __future__ import annotations

import base64
import logging
import os
from contextlib import asynccontextmanager
from typing import List, Optional

import cv2
import numpy as np
from fastapi import Depends, FastAPI, Header, HTTPException, status
from pydantic import BaseModel, Field

logging.basicConfig(level=logging.INFO)
logger = logging.getLogger("lion-face-service")

API_KEY = os.getenv("FACE_SERVICE_API_KEY", "LION-FACE-INTERNAL-KEY-2026")
MODEL_NAME = os.getenv("FACE_MODEL_NAME", "buffalo_s")
DET_SIZE = int(os.getenv("FACE_DET_SIZE", "320"))
MIN_FACE_SIZE = int(os.getenv("FACE_MIN_SIZE_PX", "70"))
MIN_BLUR_VAR = float(os.getenv("FACE_MIN_BLUR_VAR", "35.0"))

_face_analyzer = None


def get_face_analyzer():
    """Lazy-load InsightFace FaceAnalysis model on CPU."""
    global _face_analyzer
    if _face_analyzer is None:
        from insightface.app import FaceAnalysis

        analyzer = FaceAnalysis(name=MODEL_NAME, providers=["CPUExecutionProvider"])
        analyzer.prepare(ctx_id=0, det_size=(DET_SIZE, DET_SIZE))
        _face_analyzer = analyzer
        logger.info("InsightFace model '%s' loaded.", MODEL_NAME)
    return _face_analyzer


@asynccontextmanager
async def lifespan(_app: FastAPI):
    # Preload model saat startup agar request pertama dari Go tidak timeout
    try:
        get_face_analyzer()
    except Exception as exc:
        logger.warning("Preload model ditunda (%s), akan dicoba lagi saat request.", exc)
    yield


app = FastAPI(title="LION Face Biometric Sidecar", version="1.0.0", lifespan=lifespan)


def verify_api_key(x_api_key: Optional[str] = Header(default=None)):
    """Require matching internal API key header."""
    if not API_KEY or x_api_key != API_KEY:
        raise HTTPException(
            status_code=status.HTTP_401_UNAUTHORIZED,
            detail="API key face service tidak valid",
        )


class ExtractRequest(BaseModel):
    images: List[str] = Field(..., min_length=1, max_length=7)
    mode: str = Field(default="verify", pattern="^(enroll|verify)$")
    challenge: str = Field(default="none")


class ExtractResponse(BaseModel):
    ok: bool
    embedding: List[float] = []
    liveness_passed: bool = False
    quality_score: float = 0.0
    sample_count: int = 0
    message: str


def decode_base64_image(b64_str: str) -> np.ndarray:
    """Decode base64 JPEG/PNG (with or without data URL prefix) into BGR ndarray."""
    payload = b64_str.split(",", 1)[1] if "," in b64_str else b64_str
    try:
        raw = base64.b64decode(payload, validate=True)
    except Exception as exc:
        raise ValueError("Format gambar base64 tidak valid") from exc

    arr = np.frombuffer(raw, dtype=np.uint8)
    img = cv2.imdecode(arr, cv2.IMREAD_COLOR)
    if img is None or img.size == 0:
        raise ValueError("Gambar tidak dapat didekode")

    # Perkecil resolusi jika terlalu besar agar pemrosesan CPU cepat
    h, w = img.shape[:2]
    max_dim = max(h, w)
    if max_dim > 640:
        scale = 640.0 / max_dim
        img = cv2.resize(img, (int(w * scale), int(h * scale)), interpolation=cv2.INTER_AREA)
    return img


def check_image_quality(img: np.ndarray, bbox: np.ndarray) -> tuple[bool, float, str]:
    """Validate face size, sharpness, and lighting."""
    x1, y1, x2, y2 = [int(max(0, v)) for v in bbox[:4]]
    w, h = x2 - x1, y2 - y1
    if w < MIN_FACE_SIZE or h < MIN_FACE_SIZE:
        return False, 0.0, "Wajah terlalu jauh dari kamera. Dekatkan posisi wajah Anda."

    crop = img[y1:y2, x1:x2]
    if crop.size == 0:
        return False, 0.0, "Area wajah tidak valid."

    gray = cv2.cvtColor(crop, cv2.COLOR_BGR2GRAY)
    brightness = float(np.mean(gray))
    if brightness < 40.0:
        return False, 0.2, "Pencahayaan terlalu gelap. Cari tempat yang lebih terang."
    if brightness > 235.0:
        return False, 0.2, "Pencahayaan terlalu silau. Hindari cahaya langsung di belakang/depan wajah."

    blur_var = float(cv2.Laplacian(gray, cv2.CV_64F).var())
    if blur_var < MIN_BLUR_VAR:
        return False, 0.3, "Gambar wajah buram. Tahan posisi kamera dengan stabil."

    score = min(1.0, (blur_var / 150.0) * 0.6 + (1.0 - abs(brightness - 130.0) / 130.0) * 0.4)
    return True, round(float(score), 3), "OK"


def check_liveness(
    frames: List[np.ndarray],
    faces_data: list,
    challenge: str,
) -> tuple[bool, str]:
    """Combine passive anti-spoofing and multi-frame / active challenge checks."""
    # 1. Anti-replay: if multiple frames provided, ensure they are not byte-identical static photos
    if len(frames) >= 2:
        diffs = []
        for i in range(1, len(frames)):
            f_prev = cv2.resize(frames[i - 1], (160, 160))
            f_curr = cv2.resize(frames[i], (160, 160))
            diff = float(np.mean(cv2.absdiff(f_prev, f_curr)))
            diffs.append(diff)
        if max(diffs) < 0.8:
            return False, "Terdeteksi gambar statis/foto diam. Pastikan Anda menggunakan kamera langsung."

    # 2. Passive screen-glare / flat-print heuristic on face crops
    for img, face in zip(frames, faces_data):
        x1, y1, x2, y2 = [int(max(0, v)) for v in face.bbox[:4]]
        crop = img[y1:y2, x1:x2]
        hsv = cv2.cvtColor(crop, cv2.COLOR_BGR2HSV)
        sat_std = float(np.std(hsv[:, :, 1]))
        if sat_std < 6.0:
            return False, "Kualitas tekstur wajah tidak alami (kemungkinan foto atau layar)."

    # 3. Active challenge verification using 5-point landmarks (left_eye, right_eye, nose, left_mouth, right_mouth)
    if challenge in ("turn_left", "turn_right") and len(faces_data) >= 2:
        ratios = []
        for face in faces_data:
            kps = getattr(face, "kps", None)
            if kps is not None and len(kps) >= 3:
                left_eye_x = float(kps[0][0])
                right_eye_x = float(kps[1][0])
                nose_x = float(kps[2][0])
                eye_span = max(1.0, right_eye_x - left_eye_x)
                ratios.append((nose_x - left_eye_x) / eye_span)
        if len(ratios) >= 2:
            shift = ratios[-1] - ratios[0]
            if challenge == "turn_left" and shift < 0.06 and min(ratios) > 0.38:
                return False, "Tantangan liveness gagal: silakan sedikit menoleh ke kiri."
            if challenge == "turn_right" and shift > -0.06 and max(ratios) < 0.62:
                return False, "Tantangan liveness gagal: silakan sedikit menoleh ke kanan."

    return True, "OK"


@app.get("/health")
def health():
    return {"status": "ok", "model": MODEL_NAME}


@app.post("/extract", response_model=ExtractResponse, dependencies=[Depends(verify_api_key)])
def extract_face(req: ExtractRequest):
    analyzer = get_face_analyzer()
    frames: List[np.ndarray] = []
    faces_data = []
    embeddings: List[np.ndarray] = []
    quality_scores: List[float] = []

    for idx, b64_img in enumerate(req.images):
        try:
            img = decode_base64_image(b64_img)
        except ValueError as exc:
            return ExtractResponse(ok=False, message=f"Frame ke-{idx + 1}: {exc}")

        faces = analyzer.get(img)
        if len(faces) == 0:
            return ExtractResponse(
                ok=False,
                message="Wajah tidak terdeteksi. Posisikan wajah Anda di tengah kamera.",
            )
        if len(faces) > 1:
            return ExtractResponse(
                ok=False,
                message="Terdeteksi lebih dari satu wajah. Pastikan hanya Anda di depan kamera.",
            )

        face = faces[0]
        ok_q, q_score, q_msg = check_image_quality(img, face.bbox)
        if not ok_q:
            return ExtractResponse(ok=False, message=q_msg)

        emb = np.asarray(face.normed_embedding, dtype=np.float64)
        frames.append(img)
        faces_data.append(face)
        embeddings.append(emb)
        quality_scores.append(q_score)

    # Ensure all frames in this submission belong to the same person
    if len(embeddings) >= 2:
        base_emb = embeddings[0]
        for other in embeddings[1:]:
            sim = float(np.dot(base_emb, other))
            if sim < 0.50:
                return ExtractResponse(
                    ok=False,
                    message="Wajah antar frame tidak konsisten. Ulangi pemindaian.",
                )

    liveness_ok, liveness_msg = check_liveness(frames, faces_data, req.challenge)
    if not liveness_ok:
        return ExtractResponse(ok=False, liveness_passed=False, message=liveness_msg)

    mean_emb = np.mean(embeddings, axis=0)
    norm = float(np.linalg.norm(mean_emb))
    if norm > 0:
        mean_emb = mean_emb / norm

    return ExtractResponse(
        ok=True,
        embedding=[float(x) for x in mean_emb.tolist()],
        liveness_passed=True,
        quality_score=round(float(np.mean(quality_scores)), 3),
        sample_count=len(embeddings),
        message="Wajah valid dan lolos pemeriksaan keaslian",
    )

