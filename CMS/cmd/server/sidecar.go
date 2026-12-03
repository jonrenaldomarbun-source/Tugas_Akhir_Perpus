package main

import (
	"log"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"time"

	"CMS/config"
)

// startFaceSidecarIfNeeded menyalakan service Python face_service secara otomatis di background
// jika FACE_AUTO_START=true dan port sidecar belum aktif.
func startFaceSidecarIfNeeded(cfg config.Config) func() {
	noop := func() {}
	if !cfg.FaceAutoStart {
		return noop
	}

	// Jika sudah aktif (misalnya dijalankan manual), jangan nyalakan duplikat
	healthClient := &http.Client{Timeout: 1500 * time.Millisecond}
	if resp, err := healthClient.Get(cfg.FaceServiceURL + "/health"); err == nil {
		_ = resp.Body.Close()
		if resp.StatusCode == http.StatusOK {
			log.Printf("[FaceService] Sudah aktif di %s.", cfg.FaceServiceURL)
			return noop
		}
	}

	serviceDir := resolveFaceServiceDir()
	if serviceDir == "" {
		log.Println("[FaceService] Folder face_service tidak ditemukan; login wajah dinonaktifkan sementara.")
		return noop
	}
	if absDir, err := filepath.Abs(serviceDir); err == nil {
		serviceDir = absDir
	}

	pythonBin := resolvePythonBinary(serviceDir)
	if absPy, err := filepath.Abs(pythonBin); err == nil && filepath.IsAbs(absPy) && pythonBin != "python" {
		pythonBin = absPy
	}
	port := "8001"
	if parsed, err := url.Parse(cfg.FaceServiceURL); err == nil && parsed.Port() != "" {
		port = parsed.Port()
	}

	cmd := exec.Command(pythonBin, "-m", "uvicorn", "app:app", "--host", "0.0.0.0", "--port", port)
	cmd.Dir = serviceDir
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Env = append(os.Environ(), "FACE_SERVICE_API_KEY="+cfg.FaceServiceAPIKey)

	if err := cmd.Start(); err != nil {
		log.Printf("[FaceService] Gagal auto-start (%v). Login email + password tetap berjalan normal.", err)
		return noop
	}

	log.Printf("[FaceService] Auto-start berjalan (PID %d) di %s ...", cmd.Process.Pid, cfg.FaceServiceURL)

	// Pantau proses di background jika keluar lebih awal
	done := make(chan struct{})
	go func() {
		_ = cmd.Wait()
		close(done)
	}()

	return func() {
		if cmd.Process == nil {
			return
		}
		select {
		case <-done:
			return
		default:
			log.Println("[FaceService] Menghentikan sidecar face_service...")
			_ = cmd.Process.Kill()
		}
	}
}

func resolveFaceServiceDir() string {
	candidates := []string{
		"face_service",
		filepath.Join("cms", "face_service"),
	}
	for _, dir := range candidates {
		if info, err := os.Stat(filepath.Join(dir, "app.py")); err == nil && !info.IsDir() {
			return dir
		}
	}
	return ""
}

func resolvePythonBinary(serviceDir string) string {
	var venvPython string
	if runtime.GOOS == "windows" {
		venvPython = filepath.Join(serviceDir, ".venv", "Scripts", "python.exe")
	} else {
		venvPython = filepath.Join(serviceDir, ".venv", "bin", "python")
	}
	if _, err := os.Stat(venvPython); err == nil {
		return venvPython
	}
	return "python"
}

