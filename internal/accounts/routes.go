package accounts

import (
	"github.com/gin-gonic/gin"
	"github.com/raressamo/VulnBoard/internal/config"
	"gorm.io/gorm"
)

func RegisterRoutes(pages, api *gin.RouterGroup, db *gorm.DB, cfg config.Config) {
	registerAPI(api, newHandler(newService(db, cfg), cfg))
	pages.StaticFile("/register", "web/accounts/register.html")
	pages.StaticFile("/login", "web/accounts/login.html")
}

func registerAPI(api *gin.RouterGroup, h *handler) {
	api.GET("/csrf", h.csrfToken)
	auth := api.Group("/auth", requireCSRF)
	auth.POST("/register", h.register)
	auth.POST("/login", h.login)
	auth.POST("/logout", h.logout)
}
