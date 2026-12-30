package accounts

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/raressamo/VulnBoard/internal/contracts"
	"github.com/raressamo/VulnBoard/internal/httpx"
	"golang.org/x/crypto/bcrypt"
)

const testSecret = "secret-de-test-cu-peste-32-de-octeti"

type memoryStore struct {
	users []User
	err   error
}

func (m *memoryStore) create(ctx context.Context, user *User) error {
	if _, err := m.findByEmail(ctx, user.Email); err == nil {
		return errEmailTaken
	}
	if m.err != nil {
		return m.err
	}
	user.ID = int64(len(m.users) + 1)
	m.users = append(m.users, *user)
	return nil
}

func (m *memoryStore) findByEmail(_ context.Context, email string) (User, error) {
	return m.find(func(user User) bool { return user.Email == email })
}

func (m *memoryStore) findByID(_ context.Context, id int64) (User, error) {
	return m.find(func(user User) bool { return user.ID == id })
}

func (m *memoryStore) find(matches func(User) bool) (User, error) {
	if m.err != nil {
		return User{}, m.err
	}
	for _, user := range m.users {
		if matches(user) {
			return user, nil
		}
	}
	return User{}, contracts.ErrNotFound
}

func (m *memoryStore) updateRole(ctx context.Context, id int64, role string) (User, error) {
	if _, err := m.findByID(ctx, id); err != nil {
		return User{}, err
	}
	m.users[id-1].Role = role
	return m.users[id-1], nil
}

func newTestService() (*service, *memoryStore) {
	store := &memoryStore{}
	return &service{users: store, tokens: &tokenIssuer{secret: []byte(testSecret), ttl: time.Hour}}, store
}

func requireStatus(t *testing.T, err error, status int) *httpx.Error {
	t.Helper()
	var failure *httpx.Error
	if !errors.As(err, &failure) || failure.Status != status {
		t.Fatalf("got error %v, want status %d", err, status)
	}
	return failure
}

func TestRegisterSavesNormalizedMember(t *testing.T) {
	s, store := newTestService()
	request := registerRequest{Name: "  Ana Pop ", Email: " ANA@Example.com ", Password: "parola-buna"}
	if _, err := s.register(t.Context(), request); err != nil {
		t.Fatal(err)
	}
	user := store.users[0]
	if user.Name != "Ana Pop" || user.Email != "ana@example.com" || user.Role != contracts.RoleMember {
		t.Errorf("unexpected user: %+v", user)
	}
	if user.PasswordHash == request.Password || !passwordMatches(user.PasswordHash, request.Password) {
		t.Error("the password was not hashed correctly")
	}
}

func TestRegisterRefusesDuplicateEmail(t *testing.T) {
	s, store := newTestService()
	request := registerRequest{Name: "Ana Pop", Email: "ana@example.com", Password: "parola-buna"}
	if _, err := s.register(t.Context(), request); err != nil {
		t.Fatal(err)
	}
	request.Email = "Ana@Example.com"
	_, err := s.register(t.Context(), request)
	if failure := requireStatus(t, err, http.StatusConflict); failure.Code != "EMAIL_TAKEN" {
		t.Errorf("got code %q", failure.Code)
	}
	if len(store.users) != 1 {
		t.Errorf("got %d users, want 1", len(store.users))
	}
}

func TestValidateRegisterLimits(t *testing.T) {
	valid := registerRequest{Name: "Ana Pop", Email: "ana@example.com", Password: "parola-buna"}
	tests := []struct {
		field, value string
		accepted     bool
	}{
		{"name", "Al", true},
		{"name", "A", false},
		{"name", strings.Repeat("ă", 100), true},
		{"name", strings.Repeat("ă", 101), false},
		{"name", "Ana\nPop", false},
		{"name", "Mihai\u202eStan", false},
		{"email", "ana+test@sub.example.com", true},
		{"email", "ana@localhost", false},
		{"email", "ana example@example.com", false},
		{"email", strings.Repeat("a", 242) + "@example.com", true},
		{"email", strings.Repeat("a", 243) + "@example.com", false},
		{"password", "12345678", true},
		{"password", "1234567", false},
		{"password", strings.Repeat("ă", 7), false},
		{"password", strings.Repeat("ă", 36), true},
		{"password", strings.Repeat("ă", 36) + "a", false},
		{"password", "parola\x00buna", false},
	}
	for _, test := range tests {
		request := valid
		switch test.field {
		case "name":
			request.Name = test.value
		case "email":
			request.Email = test.value
		case "password":
			request.Password = test.value
		}
		fields := validateRegister(request)
		if _, refused := fields[test.field]; refused == test.accepted || len(fields) > 1 {
			t.Errorf("%s %q: got %v", test.field, test.value, fields)
		}
	}
}

func TestLoginRefusals(t *testing.T) {
	s, _ := newTestService()
	longPassword := strings.Repeat("a", 72)
	if _, err := s.register(t.Context(), registerRequest{Name: "Ana Pop", Email: "ana@example.com", Password: longPassword}); err != nil {
		t.Fatal(err)
	}
	if _, token, err := s.login(t.Context(), loginRequest{Email: "ana@example.com", Password: longPassword}); err != nil || token == "" {
		t.Fatalf("a password of 72 bytes was refused: %v", err)
	}
	tests := []struct {
		request loginRequest
		status  int
	}{
		{loginRequest{}, http.StatusBadRequest},
		{loginRequest{Email: "ana@example.com"}, http.StatusBadRequest},
		{loginRequest{Email: "ana@example.com", Password: "alta-parola"}, http.StatusUnauthorized},
		{loginRequest{Email: "ana@example.com", Password: longPassword + "b"}, http.StatusUnauthorized},
		{loginRequest{Email: "dan@example.com", Password: longPassword}, http.StatusUnauthorized},
	}
	for _, test := range tests {
		_, token, err := s.login(t.Context(), test.request)
		requireStatus(t, err, test.status)
		if token != "" {
			t.Errorf("%+v: a token was issued", test.request)
		}
	}
}

func TestUnknownEmailCostsAsMuchAsKnownEmail(t *testing.T) {
	cost, err := bcrypt.Cost([]byte(unknownUserHash))
	if err != nil || cost != bcrypt.DefaultCost {
		t.Errorf("got cost %d, error %v", cost, err)
	}
}

func TestDatabaseErrorIsNotHidden(t *testing.T) {
	s, store := newTestService()
	store.err = errors.New("database is down")
	_, _, err := s.login(t.Context(), loginRequest{Email: "ana@example.com", Password: "parola-buna"})
	if !errors.Is(err, store.err) {
		t.Errorf("login: got %v", err)
	}
	_, err = s.register(t.Context(), registerRequest{Name: "Ana Pop", Email: "ana@example.com", Password: "parola-buna"})
	if !errors.Is(err, store.err) {
		t.Errorf("register: got %v", err)
	}
}

func TestLoginLimiter(t *testing.T) {
	now := time.Now()
	limiter := newLoginLimiter()
	limiter.now = func() time.Time { return now }

	for range maxAttemptsPerAccount {
		if limiter.attempt("10.0.0.1", "ana@example.com") > 0 {
			t.Fatal("blocked too early")
		}
	}
	if wait := limiter.attempt("10.0.0.1", "ana@example.com"); wait != loginWindow {
		t.Errorf("got wait %v, want %v", wait, loginWindow)
	}
	if limiter.attempt("10.0.0.2", "ana@example.com") > 0 {
		t.Error("the owner is blocked from another address")
	}
	limiter.reset("10.0.0.1", "ana@example.com")
	if limiter.attempt("10.0.0.1", "ana@example.com") > 0 {
		t.Error("still blocked after reset")
	}

	for i := range maxAttemptsPerIP {
		limiter.attempt("10.0.0.3", strconv.Itoa(i))
	}
	if limiter.attempt("10.0.0.3", "dan@example.com") == 0 {
		t.Error("the address limit does not work")
	}
	now = now.Add(loginWindow)
	if limiter.attempt("10.0.0.3", "dan@example.com") > 0 || len(limiter.windows) != 2 {
		t.Errorf("expired windows were kept: %d", len(limiter.windows))
	}
}
