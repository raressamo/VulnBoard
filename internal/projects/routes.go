package projects

import (
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func RegisterRoutes(pages, api *gin.RouterGroup, db *gorm.DB) {
	pages.StaticFile("/", "web/projects/home.html")
}
