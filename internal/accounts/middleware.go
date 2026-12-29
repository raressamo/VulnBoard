package accounts

import (
	"github.com/gin-gonic/gin"
	"github.com/raressamo/VulnBoard/internal/config"
	"github.com/raressamo/VulnBoard/internal/contracts"
	"github.com/raressamo/VulnBoard/internal/httpx"
	"gorm.io/gorm"
)

// TODO: citește JWT-ul din cookie și apelează contracts.SetActor.
func Identify(db *gorm.DB, cfg config.Config) gin.HandlerFunc {
	return func(c *gin.Context) {}
}

func RequireMember(c *gin.Context) {
	if _, ok := contracts.CurrentActor(c); !ok {
		httpx.Fail(c, httpx.Unauthorized("Trebuie să te autentifici."))
	}
}

func RequireAdmin(c *gin.Context) {
	actor, ok := contracts.CurrentActor(c)
	switch {
	case !ok:
		httpx.Fail(c, httpx.Unauthorized("Trebuie să te autentifici."))
	case actor.Role != contracts.RoleAdmin:
		httpx.Fail(c, httpx.Forbidden("Nu ai acces la această resursă."))
	}
}
