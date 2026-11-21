package router

import (
	"net/http"

	"CMS/config"
	"CMS/internal/handler"
	"CMS/internal/middleware"

	"github.com/gin-gonic/gin"
)

func SetupRouter() *gin.Engine {
	if config.AppConfig.AppEnv == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	r := gin.Default()

	// Serve Static Assets & HTML Templates
	r.Static("/static", "./web/static")
	r.Static("/assets", "./web/static")
	r.LoadHTMLGlob("web/templates/*")

	// 1. Web View CMS Route
	r.GET("/", func(c *gin.Context) {
		c.HTML(http.StatusOK, "index.html", gin.H{
			"title": "Portal LION CMS • BPK RI Perwakilan Provinsi Lampung",
		})
	})
	r.GET("/login", func(c *gin.Context) {
		c.HTML(http.StatusOK, "index.html", gin.H{
			"title": "Login • Portal LION CMS BPK RI",
		})
	})

	// 2. REST API v1
	api := r.Group("/api/v1")
	{
		// Health Check
		api.GET("/health", func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{
				"status":  "online",
				"app":     "Portal LION CMS",
				"version": "2.4",
			})
		})

		// Public Auth Endpoints
		authHandler := handler.NewAuthHandler()
		auth := api.Group("/auth")
		{
			auth.POST("/login", authHandler.Login)
			auth.POST("/logout", authHandler.Logout)

			// Protected Auth Endpoints (JWT Required)
			protectedAuth := auth.Group("")
			protectedAuth.Use(middleware.JWTMiddleware())
			{
				protectedAuth.GET("/me", authHandler.Me)
				protectedAuth.POST("/change-password", authHandler.ChangePassword)
			}
		}

		// Handlers Modul Operasional CMS
		dashboardHandler := handler.NewDashboardHandler()
		attendanceHandler := handler.NewAttendanceHandler()
		bookingHandler := handler.NewBookingHandler()
		visitHandler := handler.NewVisitHandler()
		bookHandler := handler.NewBookHandler()
		digitalHandler := handler.NewDigitalHandler()
		surveyHandler := handler.NewSurveyHandler()
		reportHandler := handler.NewReportHandler()

		// Protected Operations (JWT Required)
		protected := api.Group("")
		protected.Use(middleware.JWTMiddleware())
		{
			// Modul 1: Dashboard Analytics
			protected.GET("/dashboard/metrics", dashboardHandler.GetMetrics)

			// Modul 2: Riwayat Presensi Kehadiran
			attendances := protected.Group("/attendances")
			{
				attendances.GET("", attendanceHandler.List)
				attendances.POST("", attendanceHandler.Create)
				attendances.DELETE("/:id", attendanceHandler.Delete)
				attendances.GET("/export", attendanceHandler.Export)
			}

			// Modul 3: Sirkulasi & Booking Buku Fisik (Aturan 21 Hari, Row-Locking, Return 1-Klik)
			bookings := protected.Group("/bookings")
			{
				bookings.GET("", bookingHandler.List)
				bookings.POST("", bookingHandler.Create)
				bookings.PATCH("/:id/toggle-return", bookingHandler.ToggleReturn)
				bookings.POST("/:id/remind", bookingHandler.SendReminder)
				bookings.GET("/:id/receipt", bookingHandler.GetReceipt)
				bookings.DELETE("/:id", bookingHandler.Delete)
				bookings.DELETE("", bookingHandler.DeleteAll)
				bookings.GET("/export", bookingHandler.Export)
			}

			// Modul 4: Rencana Jadwal Kunjungan Kedinasan (Validasi Surat Kunjungan)
			visits := protected.Group("/visits")
			{
				visits.GET("", visitHandler.List)
				visits.POST("", visitHandler.Create)
				visits.PATCH("/:id/confirm", visitHandler.Confirm)
				visits.PATCH("/:id/reject", visitHandler.Reject)
				visits.DELETE("/:id", visitHandler.Delete)
				visits.GET("/export", visitHandler.Export)
			}

			// Modul 5: Master Koleksi & Katalog Buku Fisik
			books := protected.Group("/books")
			{
				books.GET("", bookHandler.List)
				books.POST("", bookHandler.Create)
				books.PUT("/:id", bookHandler.Update)
				books.DELETE("/:id", bookHandler.Delete)
				books.POST("/upload-cover", bookHandler.UploadCover)
			}
			protected.GET("/categories", bookHandler.ListCategories)

			// Modul 6: Repositori PDF Digital & Publikasi SIKD
			collections := protected.Group("/collections")
			{
				collections.GET("", digitalHandler.List)
				collections.POST("", digitalHandler.Create)
				collections.DELETE("/:id", digitalHandler.Delete)
				collections.GET("/:id/view", digitalHandler.View)
			}

			// Modul 7: Survey Kepuasan Pemustaka (Sistem 5-Emoji IKP)
			surveys := protected.Group("/surveys")
			{
				surveys.GET("", surveyHandler.GetStatsAndList)
				surveys.POST("", surveyHandler.Create)
				surveys.DELETE("/:id", surveyHandler.Delete)
				surveys.DELETE("", surveyHandler.DeleteAll)
				surveys.GET("/export", surveyHandler.Export)
			}

			// Modul 8: Pusat Laporan & Riwayat Arsip Bulanan
			reports := protected.Group("/reports")
			{
				reports.GET("/bundle", reportHandler.ExportMultiSheet)
				reports.GET("/:module/print", reportHandler.PrintA4Report)
			}
			archives := protected.Group("/archives")
			{
				archives.GET("", reportHandler.ListArchives)
				archives.POST("/generate", reportHandler.GenerateArchive)
				archives.GET("/:id/export", reportHandler.ExportArchive)
				archives.DELETE("/:id", reportHandler.DeleteArchive)
			}
		}
	}

	return r
}
