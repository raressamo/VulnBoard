package accounts

import (
	"crypto/rand"
	"crypto/subtle"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/raressamo/VulnBoard/internal/httpx"
)

const csrfCookie = "vulnboard_csrf"
const csrfHeader = "X-CSRF-Token"

func (h *handler) csrfToken(c *gin.Context) {
	token, err := c.Cookie(csrfCookie)
	if err != nil || token == "" {
		token = rand.Text()
		h.setCookie(c, csrfCookie, token, 0)
	}
	httpx.Data(c, http.StatusOK, gin.H{"token": token})
}

func requireCSRF(c *gin.Context) {
	if c.Request.Method == http.MethodGet || c.Request.Method == http.MethodHead {
		return
	}
	expected, _ := c.Cookie(csrfCookie)
	received := c.GetHeader(csrfHeader)
	if expected == "" || subtle.ConstantTimeCompare([]byte(expected), []byte(received)) != 1 {
		httpx.Fail(c, &httpx.Error{Status: http.StatusForbidden, Code: "CSRF_INVALID", Message: "Cererea a expirat. Încearcă din nou."})
	}
}
