package handler

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"math"
	"net/http"
	"strconv"
	"strings"
	"time"

	"CMS/config"
	"CMS/internal/model"

	"github.com/gin-gonic/gin"
	"github.com/xuri/excelize/v2"
	"gorm.io/gorm"
)

type SurveyHandler struct{}

func NewSurveyHandler() *SurveyHandler {
	return &SurveyHandler{}
}

type CreateSurveyRequest struct {
	VisitorName  string `json:"visitor_name" binding:"required"`
	VisitorType  string `json:"visitor_type"` // 'internal', 'external'
	RatingEmoji  int    `json:"rating_emoji" binding:"min=0,max=5"`
	FeedbackText string `json:"feedback_text"`
}

// GetStatsAndList mengambil rekapitulasi penilaian 5-emoji dan daftar masukan pemustaka
func (h *SurveyHandler) GetStatsAndList(c *gin.Context) {
	db := config.DB

	var surveys []model.Survey
	if err := db.Order("created_at DESC").Find(&surveys).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"status": "error", "message": "Gagal membaca survei"})
		return
	}

	var ratedTotal int64 = 0
	counts := map[int]int64{1: 0, 2: 0, 3: 0, 4: 0, 5: 0}
	var totalScore int64 = 0

	for _, s := range surveys {
		if s.RatingEmoji >= 1 && s.RatingEmoji <= 5 {
			counts[s.RatingEmoji]++
			totalScore += int64(s.RatingEmoji)
			ratedTotal++
		}
	}

	var avgScore float64 = 0.0
	if ratedTotal > 0 {
		avgScore = float64(totalScore) / float64(ratedTotal)
		avgScore = math.Round(avgScore*10) / 10
	}

	// Hitung persentase tiap emoji
	percentages := map[int]int{1: 0, 2: 0, 3: 0, 4: 0, 5: 0}
	if ratedTotal > 0 {
		for i := 1; i <= 5; i++ {
			percentages[i] = int(math.Round(float64(counts[i]) / float64(ratedTotal) * 100))
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"status": "success",
		"data":   surveys,
		"stats": gin.H{
			"total":       ratedTotal,
			"avg_score":   avgScore,
			"counts":      counts,
			"percentages": percentages,
		},
	})
}

// Create menyimpan ulasan kepuasan pemustaka baru
func (h *SurveyHandler) Create(c *gin.Context) {
	var req CreateSurveyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"status":  "error",
			"message": "Validasi gagal: Nama pemustaka wajib diisi dan rating emoji harus 0-5",
		})
		return
	}

	if req.RatingEmoji == 0 && strings.TrimSpace(req.FeedbackText) == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"status":  "error",
			"message": "Validasi gagal: Rating emoji (1-5) atau saran feedback wajib diisi",
		})
		return
	}

	vType := req.VisitorType
	if vType == "" {
		vType = "internal"
	}

	survey := model.Survey{
		VisitorName:  req.VisitorName,
		VisitorType:  vType,
		RatingEmoji:  req.RatingEmoji,
		FeedbackText: req.FeedbackText,
		CreatedAt:    time.Now(),
	}

	if err := config.DB.Create(&survey).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"status": "error", "message": "Gagal menyimpan ulasan: " + err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"status":  "success",
		"message": "Terima kasih atas penilaian kepuasan Anda",
		"data":    survey,
	})
}

// Delete menghapus satu data survei
func (h *SurveyHandler) Delete(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.ParseUint(idParam, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "ID tidak valid"})
		return
	}

	if err := config.DB.Delete(&model.Survey{}, id).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"status": "error", "message": "Gagal menghapus survei"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "success", "message": "Satu data penilaian pengunjung telah dihapus."})
}

// DeleteAll menghapus seluruh riwayat ulasan rating
func (h *SurveyHandler) DeleteAll(c *gin.Context) {
	if err := config.DB.Session(&gorm.Session{AllowGlobalUpdate: true}).Delete(&model.Survey{}).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"status": "error", "message": "Gagal membersihkan survei"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "success", "message": "Seluruh riwayat rating kepuasan berhasil dibersihkan."})
}

// Export mengunduh rekap survei dalam format CSV atau Excel (.xlsx)
func (h *SurveyHandler) Export(c *gin.Context) {
	var surveys []model.Survey
	err := config.DB.Order("created_at DESC").Find(&surveys).Error
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"status": "error", "message": "Gagal membaca data survei"})
		return
	}

	format := c.DefaultQuery("format", "csv")

	if format == "csv" {
		var buf bytes.Buffer
		writer := csv.NewWriter(&buf)

		// Header CSV
		_ = writer.Write([]string{"NO", "NAMA PENGUNJUNG", "KATEGORI", "SKOR EMOJI", "KETERANGAN SKOR", "SARAN / MASUKAN", "WAKTU PENILAIAN"})

		emojiLabels := map[int]string{
			1: "1 / 5 (Sangat Buruk)",
			2: "2 / 5 (Buruk)",
			3: "3 / 5 (Cukup)",
			4: "4 / 5 (Baik)",
			5: "5 / 5 (Sangat Baik)",
		}

		for idx, s := range surveys {
			tipe := "Internal"
			if s.VisitorType == "external" {
				tipe = "Eksternal"
			}
			saran := s.FeedbackText
			if saran == "" {
				saran = "-"
			}
			skorDesc := emojiLabels[s.RatingEmoji]

			_ = writer.Write([]string{
				strconv.Itoa(idx + 1),
				s.VisitorName,
				tipe,
				strconv.Itoa(s.RatingEmoji),
				skorDesc,
				saran,
				s.CreatedAt.Format("02 Jan 2006, 15:04 WIB"),
			})
		}

		writer.Flush()

		filename := fmt.Sprintf("Riwayat_Rating_Kepuasan_%s.csv", time.Now().Format("20060102_150405"))
		c.Header("Content-Type", "text/csv; charset=UTF-8")
		c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=%s", filename))
		c.Data(http.StatusOK, "text/csv; charset=UTF-8", buf.Bytes())
		return
	}

	// Format Excel (.xlsx)
	f := excelize.NewFile()
	defer f.Close()

	sheet := "Survey Kepuasan"
	f.SetSheetName("Sheet1", sheet)

	titleStyle, _ := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Bold: true, Size: 13, Color: "800000"},
		Alignment: &excelize.Alignment{Horizontal: "center"},
	})
	headerTableStyle, _ := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Bold: true, Color: "FFFFFF", Size: 10},
		Fill:      excelize.Fill{Type: "pattern", Color: []string{"800000"}, Pattern: 1},
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center"},
	})
	leftStyle, _ := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Size: 9},
		Alignment: &excelize.Alignment{Vertical: "center"},
	})
	centerStyle, _ := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Size: 9},
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center"},
	})

	_ = f.MergeCell(sheet, "A1", "F1")
	_ = f.SetCellValue(sheet, "A1", "REKAPITULASI HASIL SURVEI KEPUASAN (IKP) • BPK RI PERWAKILAN PROVINSI LAMPUNG")
	_ = f.SetCellStyle(sheet, "A1", "F1", titleStyle)

	headers := []string{"NO", "NAMA PENGUNJUNG", "KATEGORI", "SKOR EMOJI (1-5)", "SARAN / MASUKAN", "WAKTU PENILAIAN"}
	cols := []string{"A", "B", "C", "D", "E", "F"}
	for i, h := range headers {
		cell := fmt.Sprintf("%s3", cols[i])
		_ = f.SetCellValue(sheet, cell, h)
		_ = f.SetCellStyle(sheet, cell, cell, headerTableStyle)
	}

	for idx, s := range surveys {
		rowNum := 4 + idx
		tipe := "Internal"
		if s.VisitorType == "external" {
			tipe = "Eksternal"
		}
		saran := s.FeedbackText
		if saran == "" {
			saran = "-"
		}

		_ = f.SetCellValue(sheet, fmt.Sprintf("A%d", rowNum), idx+1)
		_ = f.SetCellValue(sheet, fmt.Sprintf("B%d", rowNum), s.VisitorName)
		_ = f.SetCellValue(sheet, fmt.Sprintf("C%d", rowNum), tipe)
		_ = f.SetCellValue(sheet, fmt.Sprintf("D%d", rowNum), s.RatingEmoji)
		_ = f.SetCellValue(sheet, fmt.Sprintf("E%d", rowNum), saran)
		_ = f.SetCellValue(sheet, fmt.Sprintf("F%d", rowNum), s.CreatedAt.Format("02/01/2006 15:04 WIB"))

		_ = f.SetCellStyle(sheet, fmt.Sprintf("A%d", rowNum), fmt.Sprintf("A%d", rowNum), centerStyle)
		_ = f.SetCellStyle(sheet, fmt.Sprintf("B%d", rowNum), fmt.Sprintf("B%d", rowNum), leftStyle)
		_ = f.SetCellStyle(sheet, fmt.Sprintf("C%d", rowNum), fmt.Sprintf("C%d", rowNum), centerStyle)
		_ = f.SetCellStyle(sheet, fmt.Sprintf("D%d", rowNum), fmt.Sprintf("D%d", rowNum), centerStyle)
		_ = f.SetCellStyle(sheet, fmt.Sprintf("E%d", rowNum), fmt.Sprintf("E%d", rowNum), leftStyle)
		_ = f.SetCellStyle(sheet, fmt.Sprintf("F%d", rowNum), fmt.Sprintf("F%d", rowNum), centerStyle)
	}

	_ = f.SetColWidth(sheet, "A", "A", 6)
	_ = f.SetColWidth(sheet, "B", "B", 26)
	_ = f.SetColWidth(sheet, "C", "C", 14)
	_ = f.SetColWidth(sheet, "D", "D", 18)
	_ = f.SetColWidth(sheet, "E", "E", 40)
	_ = f.SetColWidth(sheet, "F", "F", 24)

	filename := fmt.Sprintf("Laporan_Survey_Kepuasan_IKP_%s.xlsx", time.Now().Format("20060102_150405"))
	c.Header("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=%s", filename))
	c.Header("Content-Transfer-Encoding", "binary")

	_ = f.Write(c.Writer)
}

