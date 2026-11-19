package handler

import (
	"fmt"
	"math"
	"net/http"
	"time"

	"CMS/config"
	"CMS/internal/model"

	"github.com/gin-gonic/gin"
)

type DashboardHandler struct{}

func NewDashboardHandler() *DashboardHandler {
	return &DashboardHandler{}
}

type DashboardMetricsResponse struct {
	ActiveBorrows        int64   `json:"active_borrows"`
	ActiveBorrowsGrowth  string  `json:"active_borrows_growth"`
	OverdueCount         int64   `json:"overdue_count"`
	FaceAttendanceCount  int64   `json:"face_attendance_count"`
	ManualAttendanceCount int64  `json:"manual_attendance_count"`
	TotalAttendanceCount int64   `json:"total_attendance_count"`
	IkpScore             float64 `json:"ikp_score"`
	IkpReviewsCount      int64   `json:"ikp_reviews_count"`
	CurrentMonth         string  `json:"current_month"`
	TotalBooks           int64   `json:"total_books"`
}

// GetMetrics mengembalikan seluruh agregasi data kartu ringkasan dashboard
func (h *DashboardHandler) GetMetrics(c *gin.Context) {
	db := config.DB

	var activeBorrows int64
	db.Model(&model.Booking{}).Where("status = ?", "borrowed").Count(&activeBorrows)

	var overdueCount int64
	db.Model(&model.Booking{}).Where("status = ?", "overdue").Count(&overdueCount)

	var faceCount int64
	db.Model(&model.Attendance{}).Where("verification_method = ?", "face_recognition").Count(&faceCount)

	var manualCount int64
	db.Model(&model.Attendance{}).Where("verification_method != ?", "face_recognition").Count(&manualCount)

	totalAttendance := faceCount + manualCount

	var ikpReviewsCount int64
	db.Model(&model.Survey{}).Count(&ikpReviewsCount)

	var avgRating float64
	if ikpReviewsCount > 0 {
		var sumRating int64
		db.Model(&model.Survey{}).Select("COALESCE(SUM(rating_emoji), 0)").Scan(&sumRating)
		avgRating = float64(sumRating) / float64(ikpReviewsCount)
		avgRating = math.Round(avgRating*10) / 10 // Pembulatan 1 desimal
	}

	var totalBooks int64
	db.Model(&model.Book{}).Count(&totalBooks)

	now := time.Now()
	monthNames := []string{"Jan", "Feb", "Mar", "Apr", "Mei", "Jun", "Jul", "Ags", "Sep", "Okt", "Nov", "Des"}
	currentMonthStr := fmt.Sprintf("%s %d", monthNames[now.Month()-1], now.Year())

	resp := DashboardMetricsResponse{
		ActiveBorrows:         activeBorrows,
		ActiveBorrowsGrowth:   "+12 minggu ini",
		OverdueCount:          overdueCount,
		FaceAttendanceCount:   faceCount,
		ManualAttendanceCount: manualCount,
		TotalAttendanceCount:  totalAttendance,
		IkpScore:              avgRating,
		IkpReviewsCount:       ikpReviewsCount,
		CurrentMonth:          currentMonthStr,
		TotalBooks:            totalBooks,
	}

	c.JSON(http.StatusOK, gin.H{
		"status": "success",
		"data":   resp,
	})
}

