package handler

import (
	"net/http"

	"CMS/internal/dto"
	"CMS/internal/service"

	"github.com/gin-gonic/gin"
)

// FaceAuthHandler menangani endpoint autentikasi & manajemen biometrik wajah
type FaceAuthHandler struct {
	faceService *service.FaceAuthService
}

func NewFaceAuthHandler(faceService *service.FaceAuthService) *FaceAuthHandler {
	return &FaceAuthHandler{faceService: faceService}
}

// GetChallenge menangani GET /api/v1/internal/face/challenge
func (h *FaceAuthHandler) GetChallenge(c *gin.Context) {
	resp, svcErr := h.faceService.GenerateChallenge()
	if svcErr != nil {
		dto.Error(c, svcErr.StatusCode, svcErr.Message, svcErr.Errors)
		return
	}
	dto.Success(c, http.StatusOK, "Tantangan liveness berhasil dibuat", resp)
}

// LoginInternalWithFace menangani POST /api/v1/internal/face/login
func (h *FaceAuthHandler) LoginInternalWithFace(c *gin.Context) {
	var req dto.FaceLoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		dto.Error(c, http.StatusBadRequest, "Email dan minimal 2 sampel gambar wajah wajib dikirimkan", err.Error())
		return
	}

	resp, svcErr := h.faceService.LoginInternalWithFace(req, c.ClientIP(), c.Request.UserAgent())
	if svcErr != nil {
		dto.Error(c, svcErr.StatusCode, svcErr.Message, svcErr.Errors)
		return
	}
	dto.Success(c, http.StatusOK, "Login wajah berhasil", resp)
}

// GetStatus menangani GET /api/v1/me/face/status
func (h *FaceAuthHandler) GetStatus(c *gin.Context) {
	userID := c.GetUint("user_id")
	resp, svcErr := h.faceService.GetStatus(userID)
	if svcErr != nil {
		dto.Error(c, svcErr.StatusCode, svcErr.Message, svcErr.Errors)
		return
	}
	dto.Success(c, http.StatusOK, "Status biometrik wajah", resp)
}

// EnrollFace menangani POST /api/v1/me/face/enroll
func (h *FaceAuthHandler) EnrollFace(c *gin.Context) {
	var req dto.FaceEnrollRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		dto.Error(c, http.StatusBadRequest, "Kirimkan 3 hingga 5 sampel gambar wajah yang valid", err.Error())
		return
	}

	userID := c.GetUint("user_id")
	resp, svcErr := h.faceService.EnrollFace(userID, req, c.ClientIP(), c.Request.UserAgent())
	if svcErr != nil {
		dto.Error(c, svcErr.StatusCode, svcErr.Message, svcErr.Errors)
		return
	}
	dto.Success(c, http.StatusOK, "Wajah berhasil didaftarkan untuk login", resp)
}

// DeleteFace menangani DELETE /api/v1/me/face
func (h *FaceAuthHandler) DeleteFace(c *gin.Context) {
	userID := c.GetUint("user_id")
	if svcErr := h.faceService.DeleteFace(userID, c.ClientIP(), c.Request.UserAgent()); svcErr != nil {
		dto.Error(c, svcErr.StatusCode, svcErr.Message, svcErr.Errors)
		return
	}
	dto.Success(c, http.StatusOK, "Data biometrik wajah berhasil dihapus permanen", nil)
}

