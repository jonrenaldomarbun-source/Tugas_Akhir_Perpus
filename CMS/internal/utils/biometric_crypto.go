package utils

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"math"
)

// deriveAES256Key menghasilkan kunci tepat 32 byte dari secret di konfigurasi
func deriveAES256Key(rawKey string) []byte {
	sum := sha256.Sum256([]byte(rawKey))
	return sum[:]
}

// EncryptEmbedding mengenkripsi vektor embedding wajah menggunakan AES-256-GCM
func EncryptEmbedding(embedding []float64, rawKey string) (string, error) {
	if len(embedding) == 0 {
		return "", errors.New("embedding tidak boleh kosong")
	}
	if rawKey == "" {
		return "", errors.New("kunci enkripsi biometrik belum dikonfigurasi")
	}

	plaintext, err := json.Marshal(embedding)
	if err != nil {
		return "", err
	}

	block, err := aes.NewCipher(deriveAES256Key(rawKey))
	if err != nil {
		return "", err
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}

	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", err
	}

	ciphertext := gcm.Seal(nonce, nonce, plaintext, nil)
	return base64.StdEncoding.EncodeToString(ciphertext), nil
}

// DecryptEmbedding mendekripsi string base64 AES-256-GCM kembali menjadi vektor embedding
func DecryptEmbedding(encoded string, rawKey string) ([]float64, error) {
	if encoded == "" || rawKey == "" {
		return nil, errors.New("data terenkripsi atau kunci tidak valid")
	}

	raw, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		return nil, err
	}

	block, err := aes.NewCipher(deriveAES256Key(rawKey))
	if err != nil {
		return nil, err
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}

	nonceSize := gcm.NonceSize()
	if len(raw) < nonceSize {
		return nil, errors.New("ciphertext biometrik rusak")
	}

	nonce, ciphertext := raw[:nonceSize], raw[nonceSize:]
	plaintext, err := gcm.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return nil, errors.New("gagal mendekripsi data biometrik")
	}

	var embedding []float64
	if err := json.Unmarshal(plaintext, &embedding); err != nil {
		return nil, err
	}
	return embedding, nil
}

// CosineSimilarity menghitung kemiripan kosinus antara dua vektor embedding wajah (-1 s/d 1)
func CosineSimilarity(a, b []float64) (float64, error) {
	if len(a) == 0 || len(a) != len(b) {
		return 0, errors.New("dimensi vektor embedding tidak cocok")
	}

	var dot, normA, normB float64
	for i := range a {
		dot += a[i] * b[i]
		normA += a[i] * a[i]
		normB += b[i] * b[i]
	}

	if normA == 0 || normB == 0 {
		return 0, errors.New("vektor embedding bernilai nol")
	}

	return dot / (math.Sqrt(normA) * math.Sqrt(normB)), nil
}

