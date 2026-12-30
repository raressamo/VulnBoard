package accounts

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/raressamo/VulnBoard/internal/contracts"
)

type lastAdminStore struct {
	memoryStore
}

func (*lastAdminStore) updateRole(context.Context, int64, string) (User, error) {
	return User{}, errLastAdmin
}

func sendAs(router http.Handler, method, path, body, token string) *httptest.ResponseRecorder {
	request := httptest.NewRequest(method, path, strings.NewReader(body))
	request.AddCookie(&http.Cookie{Name: csrfCookie, Value: "token-de-test"})
	request.Header.Set(csrfHeader, "token-de-test")
	if token != "" {
		request.AddCookie(&http.Cookie{Name: sessionCookie, Value: token})
	}
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)
	return response
}

func newRouterWithUsers(t *testing.T) (router http.Handler, store *memoryStore, memberToken, adminToken string) {
	t.Helper()
	s, store := newTestService()
	store.users = []User{
		{ID: 1, Name: "Ana Pop", Email: "ana@example.com", Role: contracts.RoleMember},
		{ID: 2, Name: "Dan Stan", Email: "dan@example.com", Role: contracts.RoleAdmin},
	}
	memberToken, memberErr := s.tokens.issue(1)
	adminToken, adminErr := s.tokens.issue(2)
	if err := errors.Join(memberErr, adminErr); err != nil {
		t.Fatal(err)
	}
	return newRouterFor(s), store, memberToken, adminToken
}

func signToken(t *testing.T, method jwt.SigningMethod, claims jwt.MapClaims, key any) string {
	t.Helper()
	token, err := jwt.NewWithClaims(method, claims).SignedString(key)
	if err != nil {
		t.Fatal(err)
	}
	return token
}

func TestMeReturnsOwnAccount(t *testing.T) {
	router, _, memberToken, _ := newRouterWithUsers(t)
	response := sendAs(router, http.MethodGet, "/api/me", "", memberToken)
	requireResponse(t, response, http.StatusOK, `{"data":{"id":1,"name":"Ana Pop","email":"ana@example.com","role":"member"}}`)
	if response.Header().Get("Cache-Control") != "no-store" {
		t.Error("the browser may keep the account data")
	}
}

func TestInvalidSessionsAreGuests(t *testing.T) {
	router, store, memberToken, _ := newRouterWithUsers(t)
	secret := []byte(testSecret)
	future := time.Now().Add(time.Hour).Unix()
	past := time.Now().Add(-time.Minute).Unix()
	tokens := map[string]string{
		"no cookie":       "",
		"garbage":         "abc",
		"expired":         signToken(t, jwt.SigningMethodHS256, jwt.MapClaims{"sub": "1", "exp": past}, secret),
		"without expiry":  signToken(t, jwt.SigningMethodHS256, jwt.MapClaims{"sub": "1"}, secret),
		"other secret":    signToken(t, jwt.SigningMethodHS256, jwt.MapClaims{"sub": "1", "exp": future}, []byte("alt-secret")),
		"other algorithm": signToken(t, jwt.SigningMethodHS512, jwt.MapClaims{"sub": "1", "exp": future}, secret),
		"unsigned":        signToken(t, jwt.SigningMethodNone, jwt.MapClaims{"sub": "1", "exp": future}, jwt.UnsafeAllowNoneSignatureType),
		"unknown user":    signToken(t, jwt.SigningMethodHS256, jwt.MapClaims{"sub": "99", "exp": future}, secret),
	}
	for name, token := range tokens {
		if response := sendAs(router, http.MethodGet, "/api/me", "", token); response.Code != http.StatusUnauthorized {
			t.Errorf("%s: got %d", name, response.Code)
		}
	}

	store.users = store.users[1:]
	if response := sendAs(router, http.MethodGet, "/api/me", "", memberToken); response.Code != http.StatusUnauthorized {
		t.Errorf("deleted user: got %d", response.Code)
	}
}

func TestOnlyAdminsChangeRoles(t *testing.T) {
	router, _, memberToken, adminToken := newRouterWithUsers(t)
	path, promote := "/api/admin/users/1", `{"role":"admin"}`
	requireResponse(t, sendAs(router, http.MethodPatch, path, promote, ""), http.StatusUnauthorized, "UNAUTHORIZED")
	requireResponse(t, sendAs(router, http.MethodPatch, path, promote, memberToken), http.StatusForbidden, "FORBIDDEN")
	requireResponse(t, sendAs(router, http.MethodPatch, path, `{"role":"guest"}`, adminToken), http.StatusBadRequest, `"role":`)
	requireResponse(t, sendAs(router, http.MethodPatch, "/api/admin/users/99", promote, adminToken), http.StatusNotFound, "NOT_FOUND")
	requireResponse(t, sendAs(router, http.MethodPatch, "/api/admin/users/abc", promote, adminToken), http.StatusBadRequest, `"id":`)
	requireResponse(t, sendAs(router, http.MethodPatch, path, promote, adminToken), http.StatusOK, `"role":"admin"`)
}

func TestRoleChangeAppliesToNextRequest(t *testing.T) {
	router, _, memberToken, adminToken := newRouterWithUsers(t)
	requireResponse(t, sendAs(router, http.MethodPatch, "/api/admin/users/1", `{"role":"admin"}`, adminToken), http.StatusOK, "")
	requireResponse(t, sendAs(router, http.MethodPatch, "/api/admin/users/2", `{"role":"member"}`, memberToken), http.StatusOK, "")
	requireResponse(t, sendAs(router, http.MethodPatch, "/api/admin/users/1", `{"role":"member"}`, adminToken), http.StatusForbidden, "FORBIDDEN")
}

func TestDatabaseFailure(t *testing.T) {
	router, store, memberToken, _ := newRouterWithUsers(t)
	store.err = errors.New("database is down")
	requireResponse(t, sendAs(router, http.MethodGet, "/api/me", "", memberToken), http.StatusInternalServerError, "INTERNAL_ERROR")
	requireResponse(t, sendAs(router, http.MethodPost, "/api/auth/logout", "", memberToken), http.StatusNoContent, "")
}

func TestLastAdminConflict(t *testing.T) {
	s, _ := newTestService()
	s.users = &lastAdminStore{}
	_, err := s.changeRole(t.Context(), 1, contracts.RoleMember)
	if failure := requireStatus(t, err, http.StatusConflict); failure.Code != "LAST_ADMIN" {
		t.Errorf("got code %q", failure.Code)
	}
}

func TestChangesNeedCSRFToken(t *testing.T) {
	router, store, _, adminToken := newRouterWithUsers(t)
	request := httptest.NewRequest(http.MethodPatch, "/api/admin/users/1", strings.NewReader(`{"role":"admin"}`))
	request.AddCookie(&http.Cookie{Name: sessionCookie, Value: adminToken})
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)
	requireResponse(t, response, http.StatusForbidden, "CSRF_INVALID")
	if store.users[0].Role != contracts.RoleMember {
		t.Error("the role was changed")
	}
}
