package reports

import (
	"github.com/gin-gonic/gin"
	"github.com/raressamo/VulnBoard/internal/contracts"
	"gorm.io/gorm"
)

func RegisterRoutes(pages, api *gin.RouterGroup, db *gorm.DB, projects contracts.ProjectReader) {
}
