package accounts

import (
	"github.com/gin-gonic/gin"
	"github.com/raressamo/VulnBoard/internal/config"
	"gorm.io/gorm"
)

func RegisterRoutes(pages, api *gin.RouterGroup, db *gorm.DB, cfg config.Config) {
	registerAPI(pages, api, newHandler(newService(db, cfg), cfg))
	pages.StaticFile("/register", "web/accounts/register.html")
	pages.StaticFile("/login", "web/accounts/login.html")
}

func registerAPI(pages, api *gin.RouterGroup, h *handler) {
	api.GET("/csrf", h.csrfToken)
	api.POST("/auth/register", h.register)
	api.POST("/auth/login", h.login)
	pages.POST("/api/auth/logout", requireCSRF, h.logout)

	api.GET("/me", RequireMember, h.me)
	admin := api.Group("/admin", RequireAdmin)
	admin.PATCH("/users/:id", h.changeRole)
}
