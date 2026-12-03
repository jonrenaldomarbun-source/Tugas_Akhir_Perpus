package service

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"CMS/config"
)

// FaceExtractResult adalah respons dari Python InsightFace sidecar
type FaceExtractResult struct {
	Ok             bool      `json:"ok"`
	Embedding      []float64 `json:"embedding"`
	LivenessPassed bool      `json:"liveness_passed"`
	QualityScore   float64   `json:"quality_score"`
	SampleCount    int       `json:"sample_count"`
	Message        string    `json:"message"`
}

// FaceSidecarClient mengabstraksi panggilan ke service pengenalan wajah agar mudah di-test
type FaceSidecarClient interface {
	Extract(images []string, mode, challenge string) (*FaceExtractResult, error)
}

type HTTPFaceSidecarClient struct {
	httpClient *http.Client
}

func NewHTTPFaceSidecarClient() *HTTPFaceSidecarClient {
	return &HTTPFaceSidecarClient{
		httpClient: &http.Client{Timeout: 60 * time.Second},
	}
}

func (c *HTTPFaceSidecarClient) Extract(images []string, mode, challenge string) (*FaceExtractResult, error) {
	payload := map[string]interface{}{
		"images":    images,
		"mode":      mode,
		"challenge": challenge,
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}

	url := config.AppConfig.FaceServiceURL + "/extract"
	req, err := http.NewRequest(http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-API-Key", config.AppConfig.FaceServiceAPIKey)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("layanan pengenalan wajah tidak dapat dihubungi: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("layanan pengenalan wajah mengembalikan status %d", resp.StatusCode)
	}

	var result FaceExtractResult
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("respons layanan pengenalan wajah tidak valid: %w", err)
	}
	return &result, nil
}

