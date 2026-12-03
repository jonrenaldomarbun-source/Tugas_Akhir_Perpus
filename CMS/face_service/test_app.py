"""Unit tests for face_service endpoints (mocking InsightFace analyzer)."""

import base64
from types import SimpleNamespace

import cv2
import numpy as np
from fastapi.testclient import TestClient

import app as face_app


def _make_dummy_b64(seed: int = 0) -> str:
    rng = np.random.default_rng(seed)
    img = rng.integers(40, 210, size=(240, 240, 3), dtype=np.uint8)
    # Add sharp edges so Laplacian variance passes
    cv2.rectangle(img, (40, 40), (200, 200), (255, 255, 255), 3)
    cv2.line(img, (40, 120), (200, 120), (10, 10, 10), 2)
    ok, buf = cv2.imencode(".jpg", img)
    assert ok
    return base64.b64encode(buf.tobytes()).decode("ascii")


class FakeAnalyzer:
    def get(self, img):
        emb = np.ones(512, dtype=np.float32)
        emb = emb / np.linalg.norm(emb)
        face = SimpleNamespace(
            bbox=np.array([30, 30, 200, 200], dtype=np.float32),
            normed_embedding=emb,
            kps=np.array([[80, 90], [150, 90], [115, 130]], dtype=np.float32),
        )
        return [face]


def test_health():
    client = TestClient(face_app.app)
    res = client.get("/health")
    assert res.status_code == 200
    assert res.json()["status"] == "ok"


def test_extract_requires_api_key():
    client = TestClient(face_app.app)
    res = client.post("/extract", json={"images": [_make_dummy_b64(1)], "mode": "verify"})
    assert res.status_code == 401


def test_extract_success_and_static_replay_blocked(monkeypatch):
    monkeypatch.setattr(face_app, "get_face_analyzer", lambda: FakeAnalyzer())
    client = TestClient(face_app.app)
    headers = {"X-API-Key": face_app.API_KEY}

    # Two different live-like frames -> should pass
    res_ok = client.post(
        "/extract",
        headers=headers,
        json={"images": [_make_dummy_b64(1), _make_dummy_b64(2)], "mode": "verify"},
    )
    assert res_ok.status_code == 200
    body = res_ok.json()
    assert body["ok"] is True
    assert body["liveness_passed"] is True
    assert len(body["embedding"]) == 512

    # Two identical static frames -> should fail anti-replay liveness
    same = _make_dummy_b64(7)
    res_replay = client.post(
        "/extract",
        headers=headers,
        json={"images": [same, same], "mode": "verify"},
    )
    assert res_replay.status_code == 200
    assert res_replay.json()["ok"] is False
    assert res_replay.json()["liveness_passed"] is False

