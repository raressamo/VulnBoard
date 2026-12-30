package accounts

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/raressamo/VulnBoard/internal/config"
	"github.com/raressamo/VulnBoard/internal/contracts"
	"github.com/raressamo/VulnBoard/internal/httpx"
)

const sessionCookie = "vulnboard_session"
const maxBodyBytes = 16 << 10

type handler struct {
	service      *service
	limiter      *loginLimiter
	sessionTTL   time.Duration
	cookieSecure bool
}

func newHandler(s *service, cfg config.Config) *handler {
	return &handler{service: s, limiter: newLoginLimiter(), sessionTTL: cfg.JWTTTL, cookieSecure: cfg.CookieSecure}
}

func (h *handler) register(c *gin.Context) {
	var request registerRequest
	if !bindJSON(c, &request) {
		return
	}
	user, err := h.service.register(c.Request.Context(), request)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.Data(c, http.StatusCreated, newAccountResponse(user))
}

func (h *handler) login(c *gin.Context) {
	var request loginRequest
	if !bindJSON(c, &request) {
		return
	}
	email := normalizeEmail(request.Email)
	if retryAfter := h.limiter.attempt(c.ClientIP(), email); retryAfter > 0 {
		refuseLogin(c, retryAfter)
		return
	}
	user, token, err := h.service.login(c.Request.Context(), request)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	h.limiter.reset(c.ClientIP(), email)
	h.setCookie(c, sessionCookie, token, int(h.sessionTTL/time.Second))
	httpx.Data(c, http.StatusOK, newAccountResponse(user))
}

func (h *handler) logout(c *gin.Context) {
	h.setCookie(c, sessionCookie, "", -1)
	c.Status(http.StatusNoContent)
}

func (h *handler) me(c *gin.Context) {
	actor, _ := contracts.CurrentActor(c)
	user, err := h.service.account(c.Request.Context(), actor.UserID)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.Data(c, http.StatusOK, newAccountResponse(user))
}

func (h *handler) changeRole(c *gin.Context) {
	id, err := httpx.ID(c)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	var request roleRequest
	if !bindJSON(c, &request) {
		return
	}
	user, err := h.service.changeRole(c.Request.Context(), id, request.Role)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.Data(c, http.StatusOK, newAccountResponse(user))
}

func (h *handler) setCookie(c *gin.Context, name, value string, maxAge int) {
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie(name, value, maxAge, "/", "", h.cookieSecure, true)
}

func bindJSON(c *gin.Context, request any) bool {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxBodyBytes)
	if err := c.ShouldBindJSON(request); err != nil {
		httpx.Fail(c, httpx.InvalidFields(nil))
		return false
	}
	return true
}

func refuseLogin(c *gin.Context, retryAfter time.Duration) {
	seconds := int(retryAfter/time.Second) + 1
	c.Header("Retry-After", strconv.Itoa(seconds))
	httpx.Fail(c, &httpx.Error{Status: http.StatusTooManyRequests, Code: "TOO_MANY_ATTEMPTS", Message: "Prea multe încercări. Încearcă din nou peste câteva minute."})
}
