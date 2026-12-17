package handler

import (
	"fmt"
	"net/http"
	"os"
	"strings"
	"sync"

	"CMS/config"
	"CMS/database"
	"CMS/database/seeder"
	"CMS/internal/router"

	"github.com/gin-gonic/gin"
)

var (
	initOnce sync.Once
	app      *gin.Engine
	initErr  error
)

func initApp() {
	config.LoadConfig()

	db, err := config.InitDatabase()
	if err != nil {
		initErr = fmt.Errorf("gagal menginisialisasi database: %w", err)
		return
	}

	if strings.ToLower(os.Getenv("SKIP_DB_MIGRATE")) != "true" {
		if err := database.AutoMigrate(db); err != nil {
			initErr = fmt.Errorf("gagal migrasi database: %w", err)
			return
		}
	}

	if strings.ToLower(os.Getenv("SKIP_DB_SEED")) != "true" {
		if err := seeder.SeedAll(db); err != nil {
			initErr = fmt.Errorf("gagal menjalankan seeder: %w", err)
			return
		}
	}

	app = router.SetupRouter()
}

// Handler adalah entrypoint Vercel Go Serverless Function untuk Portal LION CMS.
func Handler(w http.ResponseWriter, r *http.Request) {
	initOnce.Do(initApp)
	if initErr != nil {
		http.Error(w, "Internal Server Error: "+initErr.Error(), http.StatusInternalServerError)
		return
	}
	app.ServeHTTP(w, r)
}

