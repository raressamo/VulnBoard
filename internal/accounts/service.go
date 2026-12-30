package accounts

import (
	"context"
	"errors"
	"strings"

	"github.com/raressamo/VulnBoard/internal/config"
	"github.com/raressamo/VulnBoard/internal/contracts"
	"github.com/raressamo/VulnBoard/internal/httpx"
	"gorm.io/gorm"
)

const unknownUserHash = "$2a$10$brgeGp6ptHO0WUxidWqvF.P1UnyETSz0zVDYeQdcaei8DFovqpgkq"

var errEmailTaken = errors.New("email taken")
var errInvalidSession = errors.New("invalid session")
var errLastAdmin = errors.New("last admin")

type userStore interface {
	create(ctx context.Context, user *User) error
	findByEmail(ctx context.Context, email string) (User, error)
	findByID(ctx context.Context, id int64) (User, error)
	updateRole(ctx context.Context, id int64, role string) (User, error)
}

type service struct {
	users  userStore
	tokens *tokenIssuer
}

func newService(db *gorm.DB, cfg config.Config) *service {
	return &service{users: &repository{db: db}, tokens: &tokenIssuer{secret: []byte(cfg.JWTSecret), ttl: cfg.JWTTTL}}
}

func (s *service) register(ctx context.Context, request registerRequest) (User, error) {
	request.Name = strings.TrimSpace(request.Name)
	request.Email = normalizeEmail(request.Email)
	if fields := validateRegister(request); len(fields) > 0 {
		return User{}, httpx.InvalidFields(fields)
	}

	hash, err := hashPassword(request.Password)
	if err != nil {
		return User{}, err
	}
	user := User{Name: request.Name, Email: request.Email, PasswordHash: hash, Role: contracts.RoleMember}
	err = s.users.create(ctx, &user)
	if errors.Is(err, errEmailTaken) {
		return User{}, httpx.Conflict("EMAIL_TAKEN", "Există deja un cont cu acest email.")
	}
	return user, err
}

func (s *service) login(ctx context.Context, request loginRequest) (User, string, error) {
	request.Email = normalizeEmail(request.Email)
	if fields := validateLogin(request); len(fields) > 0 {
		return User{}, "", httpx.InvalidFields(fields)
	}

	user, err := s.findForLogin(ctx, request.Email)
	if err != nil {
		return User{}, "", err
	}
	if !passwordMatches(user.PasswordHash, request.Password) || user.ID == 0 {
		return User{}, "", httpx.Unauthorized("Emailul sau parola nu sunt corecte.")
	}
	token, err := s.tokens.issue(user.ID)
	return user, token, err
}

func (s *service) findForLogin(ctx context.Context, email string) (User, error) {
	unknown := User{PasswordHash: unknownUserHash}
	if checkEmail(email) != "" {
		return unknown, nil
	}
	user, err := s.users.findByEmail(ctx, email)
	if errors.Is(err, contracts.ErrNotFound) {
		return unknown, nil
	}
	return user, err
}

func (s *service) authenticate(ctx context.Context, token string) (User, error) {
	userID, err := s.tokens.verify(token)
	if err != nil {
		return User{}, errInvalidSession
	}
	user, err := s.users.findByID(ctx, userID)
	if errors.Is(err, contracts.ErrNotFound) {
		return User{}, errInvalidSession
	}
	return user, err
}

func (s *service) account(ctx context.Context, id int64) (User, error) {
	return s.users.findByID(ctx, id)
}

func (s *service) changeRole(ctx context.Context, id int64, role string) (User, error) {
	if message := checkRole(role); message != "" {
		return User{}, httpx.InvalidFields(map[string]string{"role": message})
	}
	user, err := s.users.updateRole(ctx, id, role)
	if errors.Is(err, errLastAdmin) {
		return User{}, httpx.Conflict("LAST_ADMIN", "Trebuie să rămână cel puțin un administrator.")
	}
	return user, err
}
