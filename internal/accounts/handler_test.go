package accounts

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/raressamo/VulnBoard/internal/config"
)

const anaAccount = `{"name":"Ana Pop","email":"ana@example.com","password":"parola-buna"}`
const anaLogin = `{"email":"ana@example.com","password":"parola-buna"}`

func newTestRouter() http.Handler {
	gin.SetMode(gin.TestMode)
	s, _ := newTestService()
	return newRouterFor(s)
}

func newRouterFor(s *service) http.Handler {
	router := gin.New()
	h := newHandler(s, config.Config{JWTTTL: time.Hour, CookieSecure: true})
	registerAPI(router.Group("/"), router.Group("/api", identify(s)), h)
	return router
}

func requireSessionCookie(t *testing.T, response *httptest.ResponseRecorder, maxAge int) *http.Cookie {
	t.Helper()
	cookies := response.Result().Cookies()
	if len(cookies) != 1 {
		t.Fatalf("got cookies %v, want one", cookies)
	}
	cookie := cookies[0]
	if cookie.Name != sessionCookie || cookie.Path != "/" || cookie.MaxAge != maxAge {
		t.Errorf("unexpected cookie: %v", cookie)
	}
	if !cookie.HttpOnly || !cookie.Secure || cookie.SameSite != http.SameSiteLaxMode {
		t.Errorf("the cookie is not protected: %v", cookie)
	}
	return cookie
}

func post(router http.Handler, path, body string) *httptest.ResponseRecorder {
	request := httptest.NewRequest(http.MethodPost, path, strings.NewReader(body))
	request.AddCookie(&http.Cookie{Name: csrfCookie, Value: "token-de-test"})
	request.Header.Set(csrfHeader, "token-de-test")
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)
	return response
}

func requireResponse(t *testing.T, response *httptest.ResponseRecorder, status int, content string) {
	t.Helper()
	if response.Code != status || !strings.Contains(response.Body.String(), content) {
		t.Fatalf("got %d %s, want %d with %s", response.Code, response.Body, status, content)
	}
}

func TestRegisterResponse(t *testing.T) {
	router := newTestRouter()
	response := post(router, "/api/auth/register", `{"name":"Ana Pop","email":"ana@example.com","password":"parola-buna","role":"admin","id":7}`)
	requireResponse(t, response, http.StatusCreated, `{"data":{"id":1,"name":"Ana Pop","email":"ana@example.com","role":"member"}}`)
	if cookies := response.Result().Cookies(); len(cookies) != 0 {
		t.Errorf("unexpected cookies: %v", cookies)
	}
	requireResponse(t, post(router, "/api/auth/register", anaAccount), http.StatusConflict, "EMAIL_TAKEN")
	requireResponse(t, post(router, "/api/auth/register", `{}`), http.StatusBadRequest, `"password":`)
	requireResponse(t, post(router, "/api/auth/register", `{"name":`), http.StatusBadRequest, "INVALID_DATA")
	large := post(router, "/api/auth/register", `{"name":"`+strings.Repeat("a", 20000)+`"}`)
	requireResponse(t, large, http.StatusBadRequest, "INVALID_DATA")
	if strings.Contains(large.Body.String(), "fields") {
		t.Error("a request over the size limit was read")
	}
}

func TestLoginSetsSessionCookie(t *testing.T) {
	router := newTestRouter()
	post(router, "/api/auth/register", anaAccount)
	response := post(router, "/api/auth/login", anaLogin)
	requireResponse(t, response, http.StatusOK, `"email":"ana@example.com"`)

	cookie := requireSessionCookie(t, response, 3600)
	var claims jwt.RegisteredClaims
	key := func(*jwt.Token) (any, error) { return []byte(testSecret), nil }
	token, err := jwt.ParseWithClaims(cookie.Value, &claims, key, jwt.WithExpirationRequired())
	if err != nil || token.Method != jwt.SigningMethodHS256 || claims.Subject != "1" {
		t.Fatalf("unexpected token: %v %v", token, err)
	}
	if ttl := time.Until(claims.ExpiresAt.Time); ttl > time.Hour || ttl < 59*time.Minute {
		t.Errorf("unexpected lifetime: %v", ttl)
	}
}

func TestLoginDoesNotRevealAccounts(t *testing.T) {
	router := newTestRouter()
	post(router, "/api/auth/register", anaAccount)
	wrongPassword := post(router, "/api/auth/login", `{"email":"ana@example.com","password":"parola-rea"}`)
	unknownEmail := post(router, "/api/auth/login", `{"email":"dan@example.com","password":"parola-buna"}`)
	requireResponse(t, wrongPassword, http.StatusUnauthorized, "UNAUTHORIZED")
	requireResponse(t, unknownEmail, http.StatusUnauthorized, wrongPassword.Body.String())
	if len(wrongPassword.Result().Cookies()) != 0 {
		t.Error("a refused login set a cookie")
	}
}

func TestLoginBlocksRepeatedAttempts(t *testing.T) {
	router := newTestRouter()
	post(router, "/api/auth/register", anaAccount)
	for range maxAttemptsPerAccount {
		requireResponse(t, post(router, "/api/auth/login", `{"email":"ana@example.com","password":"parola-rea"}`), http.StatusUnauthorized, "")
	}
	response := post(router, "/api/auth/login", anaLogin)
	requireResponse(t, response, http.StatusTooManyRequests, "TOO_MANY_ATTEMPTS")
	if response.Header().Get("Retry-After") == "" {
		t.Error("Retry-After is missing")
	}
}

func TestSuccessfulLoginResetsAttempts(t *testing.T) {
	router := newTestRouter()
	post(router, "/api/auth/register", anaAccount)
	for range maxAttemptsPerAccount + 1 {
		requireResponse(t, post(router, "/api/auth/login", anaLogin), http.StatusOK, "")
	}
}

func TestLogoutClearsCookie(t *testing.T) {
	response := post(newTestRouter(), "/api/auth/logout", "")
	requireResponse(t, response, http.StatusNoContent, "")
	requireSessionCookie(t, response, -1)
}

func TestCSRFToken(t *testing.T) {
	router := newTestRouter()
	issued := httptest.NewRecorder()
	router.ServeHTTP(issued, httptest.NewRequest(http.MethodGet, "/api/csrf", nil))
	cookie := issued.Result().Cookies()[0]
	requireResponse(t, issued, http.StatusOK, cookie.Value)

	repeated := httptest.NewRequest(http.MethodGet, "/api/csrf", nil)
	repeated.AddCookie(cookie)
	kept := httptest.NewRecorder()
	router.ServeHTTP(kept, repeated)
	requireResponse(t, kept, http.StatusOK, cookie.Value)

	for header, status := range map[string]int{"": http.StatusForbidden, "alt-token": http.StatusForbidden, cookie.Value: http.StatusNoContent} {
		request := httptest.NewRequest(http.MethodPost, "/api/auth/logout", nil)
		request.AddCookie(cookie)
		request.Header.Set(csrfHeader, header)
		response := httptest.NewRecorder()
		router.ServeHTTP(response, request)
		if response.Code != status {
			t.Errorf("header %q: got %d, want %d", header, response.Code, status)
		}
	}

	withoutCookie := httptest.NewRecorder()
	router.ServeHTTP(withoutCookie, httptest.NewRequest(http.MethodPost, "/api/auth/logout", nil))
	requireResponse(t, withoutCookie, http.StatusForbidden, "CSRF_INVALID")
}
