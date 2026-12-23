package service

import (
	"context"
	"errors"
	"fmt"
	"net/mail"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"

	"github.com/naeimjr/daily-expense-tracker/internal/model"
	"github.com/naeimjr/daily-expense-tracker/internal/repository"
)

const tokenIssuer = "daily-expense-tracker"

var (
	ErrInvalidInput       = errors.New("invalid input")
	ErrInvalidCredentials = errors.New("invalid email or password")
	ErrEmailTaken         = errors.New("email is already registered")
)

type tokenClaims struct {
	UserID int64 `json:"uid"`
	jwt.RegisteredClaims
}

type Auth struct {
	users     repository.UserStore
	jwtSecret []byte
	tokenTTL  time.Duration
}

func NewAuth(users repository.UserStore, jwtSecret string) (*Auth, error) {
	if users == nil {
		return nil, errors.New("user store is required")
	}
	if len([]byte(jwtSecret)) < 32 {
		return nil, errors.New("JWT secret must be at least 32 bytes")
	}
	return &Auth{
		users:     users,
		jwtSecret: []byte(jwtSecret),
		tokenTTL:  24 * time.Hour,
	}, nil
}

type Session struct {
	User  model.User `json:"user"`
	Token string     `json:"token"`
}

func (a *Auth) Register(ctx context.Context, name, email, password string) (Session, error) {
	name = strings.TrimSpace(name)
	if name == "" || utf8.RuneCountInString(name) > 80 {
		return Session{}, fmt.Errorf("%w: name must be 1 to 80 characters", ErrInvalidInput)
	}

	email, err := normalizeEmail(email)
	if err != nil {
		return Session{}, err
	}
	if len(password) < 8 || len(password) > 72 {
		return Session{}, fmt.Errorf("%w: password must be 8 to 72 bytes", ErrInvalidInput)
	}

	passwordHash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return Session{}, fmt.Errorf("hash password: %w", err)
	}
	user, err := a.users.CreateUser(ctx, name, email, string(passwordHash))
	if errors.Is(err, repository.ErrEmailExists) {
		return Session{}, ErrEmailTaken
	}
	if err != nil {
		return Session{}, fmt.Errorf("create user: %w", err)
	}

	token, err := a.issueToken(user.ID)
	if err != nil {
		return Session{}, err
	}
	return Session{User: user, Token: token}, nil
}

func (a *Auth) Login(ctx context.Context, email, password string) (Session, error) {
	email, err := normalizeEmail(email)
	if err != nil {
		return Session{}, ErrInvalidCredentials
	}
	if password == "" || len(password) > 72 {
		return Session{}, ErrInvalidCredentials
	}

	user, err := a.users.GetUserByEmail(ctx, email)
	if errors.Is(err, repository.ErrNotFound) {
		// Keep the response the same for unknown email and wrong password.
		return Session{}, ErrInvalidCredentials
	}
	if err != nil {
		return Session{}, fmt.Errorf("find user for login: %w", err)
	}
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); err != nil {
		return Session{}, ErrInvalidCredentials
	}

	token, err := a.issueToken(user.ID)
	if err != nil {
		return Session{}, err
	}
	return Session{User: user, Token: token}, nil
}

func (a *Auth) ParseToken(rawToken string) (int64, error) {
	claims := &tokenClaims{}
	token, err := jwt.ParseWithClaims(
		rawToken,
		claims,
		func(token *jwt.Token) (any, error) {
			if token.Method.Alg() != jwt.SigningMethodHS256.Alg() {
				return nil, errors.New("unexpected signing method")
			}
			return a.jwtSecret, nil
		},
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithIssuer(tokenIssuer),
		jwt.WithExpirationRequired(),
	)
	if err != nil || token == nil || !token.Valid || claims.UserID <= 0 {
		return 0, errors.New("invalid token")
	}
	return claims.UserID, nil
}

func (a *Auth) issueToken(userID int64) (string, error) {
	now := time.Now().UTC()
	claims := tokenClaims{
		UserID: userID,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    tokenIssuer,
			Subject:   strconv.FormatInt(userID, 10),
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(a.tokenTTL)),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := token.SignedString(a.jwtSecret)
	if err != nil {
		return "", fmt.Errorf("sign access token: %w", err)
	}
	return signed, nil
}

func normalizeEmail(email string) (string, error) {
	email = strings.TrimSpace(email)
	if len(email) == 0 || len(email) > 254 || strings.ContainsAny(email, " \t\r\n") {
		return "", fmt.Errorf("%w: enter a valid email address", ErrInvalidInput)
	}
	address, err := mail.ParseAddress(email)
	if err != nil || address.Address != email || !strings.Contains(email, "@") {
		return "", fmt.Errorf("%w: enter a valid email address", ErrInvalidInput)
	}
	return strings.ToLower(email), nil
}
