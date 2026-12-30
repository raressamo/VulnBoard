package projects

import (
	"github.com/gin-gonic/gin"
	"github.com/raressamo/VulnBoard/internal/accounts"
	"gorm.io/gorm"
)

func RegisterRoutes(pages, api *gin.RouterGroup, db *gorm.DB) {
	registerCategories(api, &categoryHandler{service: &categoryService{categories: &categoryRepository{db: db}}})
	pages.StaticFile("/", "web/projects/home.html")
}

func registerCategories(api *gin.RouterGroup, h *categoryHandler) {
	api.GET("/categories", h.listPublic)

	admin := api.Group("/admin/categories", accounts.RequireAdmin)
	admin.GET("", h.listAdmin)
	admin.POST("", h.create)
	admin.GET("/:id", h.find)
	admin.PATCH("/:id", h.rename)
	admin.DELETE("/:id", h.remove)
}
