package router

import (
	"html/template"
	"io/fs"
	"net/http"
	"strings"
	"time"

	"CMS/config"
	"CMS/internal/handler"
	"CMS/internal/middleware"
	"CMS/internal/model"
	"CMS/internal/repository"
	"CMS/internal/service"
	"CMS/web"

	"github.com/gin-gonic/gin"
)

func loadHTMLTemplates(fsys fs.FS, root string) (*template.Template, error) {
	var files []string
	err := fs.WalkDir(fsys, root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() && strings.HasSuffix(d.Name(), ".html") {
			files = append(files, path)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return template.ParseFS(fsys, files...)
}

func SetupRouter() *gin.Engine {
	if config.AppConfig.AppEnv == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	r := gin.Default()

	// Pasang Middleware CORS yang dikonfigurasi via .env (menggantikan corsMiddleware() inline)
	r.Use(middleware.CORSMiddleware())

	// Serve Static Assets & HTML Templates dari embedded FS (kompatibel lokal & Vercel Serverless)
	staticSubFS, err := fs.Sub(web.StaticFS, "static")
	if err != nil {
		panic("gagal memuat aset statis: " + err.Error())
	}
	r.StaticFS("/static", http.FS(staticSubFS))
	r.StaticFS("/assets", http.FS(staticSubFS))

	tmpl, err := loadHTMLTemplates(web.TemplatesFS, "templates")
	if err != nil {
		panic("gagal memuat template HTML: " + err.Error())
	}
	r.SetHTMLTemplate(tmpl)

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

		// =============================================
		// AUTENTIKASI ADMIN CMS (sesi cookie / JWT)
		// =============================================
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

		// =============================================
		// AUTENTIKASI PENGGUNA (Internal & Eksternal)
		// =============================================
		rateLimiter := middleware.NewRateLimiter()
		authRepo := repository.NewAuthRepository(config.DB)
		authSvc := service.NewAuthService(authRepo)
		oauthSvc := service.NewOAuthService(authRepo, authSvc)
		userAuthHandler := handler.NewUserAuthHandler(authSvc, oauthSvc)

		faceRepo := repository.NewFaceRepository(config.DB)
		faceClient := service.NewHTTPFaceSidecarClient()
		faceSvc := service.NewFaceAuthService(authRepo, faceRepo, authSvc, faceClient)
		faceAuthHandler := handler.NewFaceAuthHandler(faceSvc)

		// Endpoint publik registrasi & login internal BPK (rate-limited)
		internal := api.Group("/internal")
		internal.Use(rateLimiter.Limit())
		{
			internal.POST("/register", userAuthHandler.RegisterInternal)
			internal.POST("/login", userAuthHandler.LoginInternal)
			internal.GET("/verify-email", userAuthHandler.VerifyInternalEmail)
			internal.GET("/face/challenge", faceAuthHandler.GetChallenge)
			internal.POST("/face/login", faceAuthHandler.LoginInternalWithFace)
		}

		// Endpoint publik registrasi & login eksternal / umum (rate-limited + OAuth)
		external := api.Group("/external")
		{
			externalLimited := external.Group("")
			externalLimited.Use(rateLimiter.Limit())
			{
				externalLimited.POST("/register", userAuthHandler.RegisterExternal)
				externalLimited.POST("/login", userAuthHandler.LoginExternal)
				externalLimited.GET("/verify-email", userAuthHandler.VerifyExternalEmail)
			}

			// OAuth 2.0 Google & Facebook (khusus pengguna eksternal)
			external.GET("/auth/providers", userAuthHandler.OAuthProvidersStatus)
			external.GET("/auth/google/init", userAuthHandler.GoogleAuthInit)
			external.GET("/auth/poll", userAuthHandler.OAuthPoll)
			external.GET("/auth/google", userAuthHandler.GoogleAuthRedirect)
			external.GET("/auth/google/callback", userAuthHandler.GoogleAuthCallback)
			external.GET("/auth/facebook", userAuthHandler.FacebookAuthRedirect)
			external.GET("/auth/facebook/callback", userAuthHandler.FacebookAuthCallback)
		}

		// Endpoint umum autentikasi (refresh, logout, forgot/reset password) — rate-limited
		userAuth := api.Group("/auth")
		userAuth.Use(rateLimiter.Limit())
		{
			userAuth.POST("/refresh", userAuthHandler.RefreshToken)
			userAuth.POST("/user-logout", userAuthHandler.Logout)
			userAuth.POST("/forgot-password", userAuthHandler.ForgotPassword)
			userAuth.POST("/reset-password", userAuthHandler.ResetPassword)
			userAuth.POST("/resend-verification", userAuthHandler.ResendVerification)
		}

		bookingHandler := handler.NewBookingHandler()
		visitHandler := handler.NewVisitHandler()
		notificationHandler := handler.NewNotificationHandler()
		attendanceHandler := handler.NewAttendanceHandler()

		// Endpoint terproteksi untuk profil pengguna aktif (JWT access token)
		userProtected := api.Group("")
		userProtected.Use(middleware.UserAuthMiddleware())
		{
			userProtected.GET("/me", userAuthHandler.Me)
			userProtected.GET("/attendances/today", attendanceHandler.MyTodayStatus)
			userProtected.GET("/bookings/my", bookingHandler.MyBookings)
			userProtected.POST("/bookings/:id/cancel", bookingHandler.CancelMyBooking)
			userProtected.GET("/visits/my", visitHandler.MyVisits)
			userProtected.POST("/visits/:id/cancel", visitHandler.CancelMyVisit)
			userProtected.GET("/notifications", notificationHandler.ListMyNotifications)
			userProtected.POST("/notifications/:id/read", notificationHandler.MarkAsRead)
			userProtected.POST("/notifications/read-all", notificationHandler.MarkAllAsRead)

			// Manajemen biometrik wajah khusus pengguna internal (perlu sesi login valid)
			faceProtected := userProtected.Group("/me/face")
			faceProtected.Use(middleware.RequireUserType(model.UserTypeInternal))
			{
				faceProtected.GET("/status", faceAuthHandler.GetStatus)
				faceProtected.POST("/enroll", faceAuthHandler.EnrollFace)
				faceProtected.DELETE("", faceAuthHandler.DeleteFace)
			}
		}

		// Inisialisasi Handlers Modul Operasional CMS & Public
		dashboardHandler := handler.NewDashboardHandler()
		bookHandler := handler.NewBookHandler()
		digitalHandler := handler.NewDigitalHandler()
		surveyHandler := handler.NewSurveyHandler()
		reportHandler := handler.NewReportHandler()

		// -------------------------------------------------------------
		// PUBLIC ENDPOINTS UNTUK APLIKASI USER FLUTTER & KIOSK UMUM
		// -------------------------------------------------------------

		// Katalog Buku Fisik & Kategori
		api.GET("/books", bookHandler.List)
		api.GET("/categories", bookHandler.ListCategories)

		// Repositori Dokumen Digital PDF Publikasi SIKD
		api.GET("/collections", digitalHandler.List)

		// Presensi Kehadiran Pengunjung Mandiri (Internal / Eksternal)
		api.POST("/attendances", rateLimiter.Limit(), attendanceHandler.Create)

		// Booking Peminjaman Buku Mandiri (Aturan 21 Hari & Validasi Stok)
		api.POST("/bookings", rateLimiter.Limit(), bookingHandler.Create)

		// Pengajuan Rencana Jadwal Kunjungan Kedinasan
		api.POST("/visits", rateLimiter.Limit(), visitHandler.Create)

		// Survei Kepuasan & Rating Pemustaka 5-Emoji (IKP)
		api.POST("/surveys", rateLimiter.Limit(), surveyHandler.Create)

		// Pelacakan Statistik Klik Kartu Informasi Eksternal
		api.POST("/track-click", func(c *gin.Context) {
			var req struct {
				CardKey string `json:"card_key"`
			}
			if err := c.ShouldBindJSON(&req); err != nil || req.CardKey == "" {
				c.JSON(http.StatusBadRequest, gin.H{
					"status":  "error",
					"message": "Parameter card_key wajib diisi",
				})
				return
			}

			monthStr := time.Now().Format("2006-01")
			var click model.CardClick
			err := config.DB.Where("card_name = ? AND click_month = ?", req.CardKey, monthStr).First(&click).Error
			if err != nil {
				click = model.CardClick{
					CardName:   req.CardKey,
					ClickMonth: monthStr,
					ClickCount: 1,
				}
				config.DB.Create(&click)
			} else {
				config.DB.Model(&click).Update("click_count", click.ClickCount+1)
			}

			c.JSON(http.StatusOK, gin.H{
				"status":  "success",
				"message": "Klik kartu berhasil dicatat",
				"data":    click,
			})
		})

		// Endpoint Cron Otomatis (Vercel Cron Jobs harian untuk pengingat H-3, H-1, & Terlambat)
		api.GET("/cron/reminders", notificationHandler.RunAutoReminders)
		api.POST("/cron/reminders", notificationHandler.RunAutoReminders)

		// -------------------------------------------------------------
		// PROTECTED OPERASIONAL CMS (JWT ADMIN PUSTAKAWAN REQUIRED)
		// -------------------------------------------------------------
		protected := api.Group("")
		protected.Use(middleware.JWTMiddleware(), middleware.AdminOnlyMiddleware())
		{
			// Modul 1: Dashboard Analytics
			protected.GET("/dashboard/metrics", dashboardHandler.GetMetrics)

			// Modul 2: Manajemen Riwayat Presensi Kehadiran
			attendances := protected.Group("/attendances")
			{
				attendances.GET("", attendanceHandler.List)
				attendances.DELETE("/:id", attendanceHandler.Delete)
				attendances.GET("/export", attendanceHandler.Export)
			}

			// Modul 3: Sirkulasi & Booking Buku Fisik (Aturan 21 Hari, Row-Locking, Return 1-Klik)
			bookings := protected.Group("/bookings")
			{
				bookings.GET("", bookingHandler.List)
				bookings.PATCH("/:id/toggle-return", bookingHandler.ToggleReturn)
				bookings.POST("/:id/remind", bookingHandler.SendReminder)
				bookings.GET("/:id/receipt", bookingHandler.GetReceipt)
				bookings.DELETE("/:id", bookingHandler.Delete)
				bookings.DELETE("", bookingHandler.DeleteAll)
				bookings.GET("/export", bookingHandler.Export)
			}

			// Modul 4: Manajemen Jadwal Kunjungan Kedinasan (Validasi Surat Kunjungan)
			visits := protected.Group("/visits")
			{
				visits.GET("", visitHandler.List)
				visits.PATCH("/:id/confirm", visitHandler.Confirm)
				visits.PATCH("/:id/reject", visitHandler.Reject)
				visits.GET("/:id/letter", visitHandler.GetLetter)
				visits.DELETE("/:id", visitHandler.Delete)
				visits.GET("/export", visitHandler.Export)
			}

			// Modul 5: Manajemen Master Koleksi & Katalog Buku Fisik
			books := protected.Group("/books")
			{
				books.POST("", bookHandler.Create)
				books.PUT("/:id", bookHandler.Update)
				books.DELETE("/:id", bookHandler.Delete)
				books.POST("/upload-cover", bookHandler.UploadCover)
				books.POST("/sync-default", bookHandler.SyncDefaultCatalog)
			}

			// Modul 6: Manajemen Repositori PDF Digital & Publikasi SIKD
			collections := protected.Group("/collections")
			{
				collections.POST("", digitalHandler.Create)
				collections.PUT("/:id", digitalHandler.Update)
				collections.DELETE("/:id", digitalHandler.Delete)
				collections.GET("/:id/view", digitalHandler.View)
			}

			// Modul 7: Manajemen Survey Kepuasan Pemustaka (Sistem 5-Emoji IKP)
			surveys := protected.Group("/surveys")
			{
				surveys.GET("", surveyHandler.GetStatsAndList)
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
