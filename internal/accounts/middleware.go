package accounts

import (
	"errors"

	"github.com/gin-gonic/gin"
	"github.com/raressamo/VulnBoard/internal/config"
	"github.com/raressamo/VulnBoard/internal/contracts"
	"github.com/raressamo/VulnBoard/internal/httpx"
	"gorm.io/gorm"
)

func Identify(db *gorm.DB, cfg config.Config) gin.HandlerFunc {
	return identify(newService(db, cfg))
}

func identify(s *service) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Cache-Control", "no-store")
		requireCSRF(c)
		token, err := c.Cookie(sessionCookie)
		if c.IsAborted() || err != nil {
			return
		}
		user, err := s.authenticate(c.Request.Context(), token)
		if errors.Is(err, errInvalidSession) {
			return
		}
		if err != nil {
			httpx.Fail(c, err)
			return
		}
		contracts.SetActor(c, contracts.Actor{UserID: user.ID, Role: user.Role})
	}
}

func RequireMember(c *gin.Context) {
	if _, ok := contracts.CurrentActor(c); !ok {
		httpx.Fail(c, httpx.Unauthorized("Trebuie să te autentifici."))
	}
}

func RequireAdmin(c *gin.Context) {
	RequireMember(c)
	if actor, ok := contracts.CurrentActor(c); ok && actor.Role != contracts.RoleAdmin {
		httpx.Fail(c, httpx.Forbidden("Nu ai acces la această resursă."))
	}
}
