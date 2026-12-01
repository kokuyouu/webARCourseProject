package usecase

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"

	"golang.org/x/crypto/bcrypt"

	"webar.local/backend/auth/domain"
)

var (
	ErrInvalidUsername    = errors.New("username must contain 3 to 32 letters, numbers or underscores")
	ErrInvalidPassword    = errors.New("password must contain 8 to 72 bytes")
	ErrInvalidCredentials = errors.New("invalid username or password")
	ErrSignInRequired     = errors.New("account created, sign in to continue")
	validUsername         = regexp.MustCompile(`^[A-Za-z0-9_]{3,32}$`)
)

type Users interface {
	Create(ctx context.Context, username, passwordHash string) (domain.Identity, error)
	ByUsername(ctx context.Context, username string) (domain.User, error)
}

type Sessions interface {
	Issue(ctx context.Context, user domain.Identity) (string, error)
	Rotate(ctx context.Context, refresh string) (domain.Identity, string, error)
	Revoke(ctx context.Context, refresh string) error
}

type AccessTokens interface {
	Issue(user domain.Identity) (string, error)
}

type Session struct {
	AccessToken  string
	RefreshToken string
	Username     string
}

type Auth struct {
	users     Users
	sessions  Sessions
	access    AccessTokens
	dummyHash []byte
}

func NewAuth(users Users, sessions Sessions, access AccessTokens) (*Auth, error) {
	dummyHash, err := bcrypt.GenerateFromPassword([]byte("unused password"), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}
	return &Auth{users: users, sessions: sessions, access: access, dummyHash: dummyHash}, nil
}

func (a *Auth) Register(ctx context.Context, username, password string) (Session, error) {
	if err := validate(username, password); err != nil {
		return Session{}, err
	}
	username = strings.ToLower(username)
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return Session{}, err
	}
	user, err := a.users.Create(ctx, username, string(hash))
	if err != nil {
		return Session{}, err
	}
	session, err := a.startSession(ctx, user)
	if err != nil {
		return Session{}, fmt.Errorf("%w: %v", ErrSignInRequired, err)
	}
	return session, nil
}

func (a *Auth) Login(ctx context.Context, username, password string) (Session, error) {
	if err := validate(username, password); err != nil {
		return Session{}, err
	}
	username = strings.ToLower(username)
	user, err := a.users.ByUsername(ctx, username)
	if errors.Is(err, domain.ErrUserNotFound) {
		_ = bcrypt.CompareHashAndPassword(a.dummyHash, []byte(password))
		return Session{}, ErrInvalidCredentials
	}
	if err != nil {
		return Session{}, err
	}
	if bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)) != nil {
		return Session{}, ErrInvalidCredentials
	}
	return a.startSession(ctx, user.Identity)
}

func (a *Auth) Refresh(ctx context.Context, refresh string) (Session, error) {
	user, replacement, err := a.sessions.Rotate(ctx, refresh)
	if err != nil {
		return Session{}, err
	}
	access, err := a.access.Issue(user)
	if err != nil {
		return Session{}, err
	}
	return Session{AccessToken: access, RefreshToken: replacement, Username: user.Username}, nil
}

func (a *Auth) Logout(ctx context.Context, refresh string) error {
	return a.sessions.Revoke(ctx, refresh)
}

func (a *Auth) startSession(ctx context.Context, user domain.Identity) (Session, error) {
	access, err := a.access.Issue(user)
	if err != nil {
		return Session{}, err
	}
	refresh, err := a.sessions.Issue(ctx, user)
	if err != nil {
		return Session{}, err
	}
	return Session{AccessToken: access, RefreshToken: refresh, Username: user.Username}, nil
}

func validate(username, password string) error {
	if !validUsername.MatchString(username) {
		return ErrInvalidUsername
	}
	if len(password) < 8 || len(password) > 72 {
		return ErrInvalidPassword
	}
	return nil
}
