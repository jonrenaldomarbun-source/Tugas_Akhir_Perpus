package service

import (
	"testing"

	"CMS/config"
	"CMS/internal/dto"
	"CMS/internal/model"
	"CMS/internal/repository"
	"CMS/internal/utils"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

type mockFaceSidecar struct {
	res *FaceExtractResult
	err error
}

func (m *mockFaceSidecar) Extract(images []string, mode, challenge string) (*FaceExtractResult, error) {
	return m.res, m.err
}

func setupFaceTestEnv(t *testing.T) (*gorm.DB, *AuthService, *repository.AuthRepository, *repository.FaceRepository) {
	t.Helper()
	config.AppConfig = config.Config{
		InternalEmailDomain:    "@bpk.go.id",
		JWTSecret:              "test-jwt-secret",
		JWTAccessSecret:        "test-access-secret",
		JWTRefreshSecret:       "test-refresh-secret",
		JWTAccessTTL:           15 * 60 * 1e9,
		JWTRefreshTTL:          7 * 24 * 3600 * 1e9,
		BiometricEncryptionKey: "test-biometric-aes-key-32-bytes",
		FaceMatchThreshold:     0.45,
		FaceMaxFailedAttempts:  3,
		FaceLockoutDuration:    15 * 60 * 1e9,
		FaceChallengeTTL:       120 * 1e9,
	}

	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("gagal membuka sqlite memory: %v", err)
	}
	if err := db.AutoMigrate(&model.User{}, &model.RefreshToken{}, &model.UserFaceBiometric{}, &model.BiometricAuthLog{}); err != nil {
		t.Fatalf("gagal automigrate: %v", err)
	}
	authRepo := repository.NewAuthRepository(db)
	faceRepo := repository.NewFaceRepository(db)
	authSvc := NewAuthService(authRepo)
	return db, authSvc, authRepo, faceRepo
}

func TestBiometricEncryptDecryptAndCosine(t *testing.T) {
	emb := []float64{0.5, 0.5, 0.5, 0.5}
	enc, err := utils.EncryptEmbedding(emb, "secret-key")
	if err != nil {
		t.Fatalf("EncryptEmbedding gagal: %v", err)
	}
	dec, err := utils.DecryptEmbedding(enc, "secret-key")
	if err != nil {
		t.Fatalf("DecryptEmbedding gagal: %v", err)
	}
	sim, err := utils.CosineSimilarity(emb, dec)
	if err != nil || sim < 0.999 {
		t.Fatalf("CosineSimilarity tidak sesuai: sim=%v err=%v", sim, err)
	}
}

func TestFaceEnrollLoginLockoutAndDelete(t *testing.T) {
	_, authSvc, authRepo, faceRepo := setupFaceTestEnv(t)

	hashed, _ := utils.HashPassword("Password123")
	user := &model.User{
		Name:            "Pegawai Uji",
		Email:           "pegawai.uji@bpk.go.id",
		NipKtp:          "199001012020011001",
		Password:        hashed,
		Role:            model.UserTypeInternal,
		UserType:        model.UserTypeInternal,
		IsEmailVerified: true,
		IsActive:        true,
	}
	if err := authRepo.CreateUser(user); err != nil {
		t.Fatalf("gagal membuat user uji: %v", err)
	}

	embA := []float64{0.8, 0.6, 0.0, 0.0}
	embB := []float64{-0.8, 0.6, 0.0, 0.0} // Berbeda jauh

	sidecar := &mockFaceSidecar{
		res: &FaceExtractResult{
			Ok:             true,
			Embedding:      embA,
			LivenessPassed: true,
			QualityScore:   0.95,
			SampleCount:    3,
			Message:        "OK",
		},
	}
	faceSvc := NewFaceAuthService(authRepo, faceRepo, authSvc, sidecar)

	// 1. Enroll wajib consent
	_, svcErr := faceSvc.EnrollFace(user.ID, dto.FaceEnrollRequest{
		Images:          []string{"img1", "img2", "img3"},
		ConsentAccepted: false,
	}, "127.0.0.1", "test")
	if svcErr == nil {
		t.Fatal("seharusnya gagal jika consent belum disetujui")
	}

	// 2. Enroll berhasil
	status, svcErr := faceSvc.EnrollFace(user.ID, dto.FaceEnrollRequest{
		Images:          []string{"img1", "img2", "img3"},
		ConsentAccepted: true,
		ConsentVersion:  "1.0",
	}, "127.0.0.1", "test")
	if svcErr != nil || !status.Enrolled {
		t.Fatalf("EnrollFace gagal: %+v", svcErr)
	}

	// 3. Login wajah cocok -> berhasil (mode 1:1 dengan email)
	ch, _ := faceSvc.GenerateChallenge()
	loginRes, svcErr := faceSvc.LoginInternalWithFace(dto.FaceLoginRequest{
		Email:          user.Email,
		Images:         []string{"img1", "img2"},
		ChallengeToken: ch.ChallengeToken,
	}, "127.0.0.1", "test")
	if svcErr != nil || loginRes.AccessToken == "" {
		t.Fatalf("LoginInternalWithFace (1:1) seharusnya berhasil: %+v", svcErr)
	}

	// 3b. Login wajah tanpa email (mode 1:N) dengan user ke-2 -> berhasil membedakan user
	user2 := &model.User{
		Name:            "Pegawai Dua",
		Email:           "pegawai.dua@bpk.go.id",
		NipKtp:          "199101012020011002",
		Password:        hashed,
		Role:            model.UserTypeInternal,
		UserType:        model.UserTypeInternal,
		IsEmailVerified: true,
		IsActive:        true,
	}
	if err := authRepo.CreateUser(user2); err != nil {
		t.Fatalf("gagal membuat user2: %v", err)
	}
	sidecar.res.Embedding = []float64{0.0, 0.0, 0.8, 0.6}
	if _, svcErr := faceSvc.EnrollFace(user2.ID, dto.FaceEnrollRequest{
		Images:          []string{"img1", "img2", "img3"},
		ConsentAccepted: true,
	}, "127.0.0.1", "test"); svcErr != nil {
		t.Fatalf("EnrollFace user2 gagal: %+v", svcErr)
	}
	ch2, _ := faceSvc.GenerateChallenge()
	login1N, svcErr := faceSvc.LoginInternalWithFace(dto.FaceLoginRequest{
		Email:          "",
		Images:         []string{"img1", "img2"},
		ChallengeToken: ch2.ChallengeToken,
	}, "127.0.0.1", "test")
	if svcErr != nil || login1N.AccessToken == "" || login1N.User.Email != user2.Email {
		t.Fatalf("LoginInternalWithFace (1:N) seharusnya login sebagai user2: %+v", svcErr)
	}
	sidecar.res.Embedding = embA

	// 4. Login wajah tidak cocok 3x -> terkunci (429)
	sidecar.res.Embedding = embB
	for i := 0; i < 3; i++ {
		_, svcErr = faceSvc.LoginInternalWithFace(dto.FaceLoginRequest{
			Email:  user.Email,
			Images: []string{"img1", "img2"},
		}, "127.0.0.1", "test")
		if svcErr == nil {
			t.Fatalf("percobaan ke-%d seharusnya gagal", i+1)
		}
	}
	if svcErr.StatusCode != 429 {
		t.Fatalf("setelah 3x gagal seharusnya terkunci (429), dapat %d", svcErr.StatusCode)
	}

	// 5. Hapus data wajah (UU PDP)
	if svcErr := faceSvc.DeleteFace(user.ID, "127.0.0.1", "test"); svcErr != nil {
		t.Fatalf("DeleteFace gagal: %+v", svcErr)
	}
	statusAfter, _ := faceSvc.GetStatus(user.ID)
	if statusAfter.Enrolled {
		t.Fatal("data wajah seharusnya sudah terhapus")
	}
}

