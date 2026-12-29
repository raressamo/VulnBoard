package app

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/raressamo/VulnBoard/internal/accounts"
	"github.com/raressamo/VulnBoard/internal/config"
	"github.com/raressamo/VulnBoard/internal/httpx"
	"github.com/raressamo/VulnBoard/internal/projects"
	"github.com/raressamo/VulnBoard/internal/reports"
	"gorm.io/gorm"
)

func NewHandler(db *gorm.DB, cfg config.Config) (http.Handler, error) {
	router := gin.Default()
	if err := router.SetTrustedProxies(nil); err != nil {
		return nil, fmt.Errorf("set trusted proxies: %w", err)
	}
	router.Static("/static", "web")
	router.NoRoute(handleNotFound)

	pages := router.Group("/")
	api := router.Group("/api", accounts.Identify(db, cfg))

	api.GET("/health", handleHealth(db))
	accounts.RegisterRoutes(pages, api, db, cfg)
	projects.RegisterRoutes(pages, api, db)
	reports.RegisterRoutes(pages, api, db, projects.NewReader(db))

	return http.NewCrossOriginProtection().Handler(router), nil
}

func handleHealth(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		if err := db.WithContext(c.Request.Context()).Exec("SELECT 1").Error; err != nil {
			httpx.Fail(c, err)
			return
		}
		httpx.Data(c, http.StatusOK, gin.H{"status": "ok"})
	}
}

func handleNotFound(c *gin.Context) {
	if strings.HasPrefix(c.Request.URL.Path, "/api/") {
		httpx.Fail(c, httpx.NotFound("Ruta nu există."))
		return
	}
	c.String(http.StatusNotFound, "Pagina nu există.")
}
