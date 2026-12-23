package service_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/naeimjr/daily-expense-tracker/internal/repository"
	"github.com/naeimjr/daily-expense-tracker/internal/service"
)

func TestAuthRegisterLoginAndToken(t *testing.T) {
	ctx := context.Background()
	store, err := repository.Open(ctx, ":memory:")
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	defer store.Close()

	auth, err := service.NewAuth(store, strings.Repeat("s", 32))
	if err != nil {
		t.Fatalf("create auth service: %v", err)
	}

	registered, err := auth.Register(ctx, "  Amina  ", "AMINA@example.com", "correct-horse")
	if err != nil {
		t.Fatalf("register user: %v", err)
	}
	if registered.User.Name != "Amina" || registered.User.Email != "amina@example.com" {
		t.Fatalf("unexpected normalized user: %#v", registered.User)
	}
	if registered.Token == "" {
		t.Fatal("registration returned an empty token")
	}

	userID, err := auth.ParseToken(registered.Token)
	if err != nil {
		t.Fatalf("parse issued token: %v", err)
	}
	if userID != registered.User.ID {
		t.Fatalf("token user ID = %d, want %d", userID, registered.User.ID)
	}

	loggedIn, err := auth.Login(ctx, "amina@example.com", "correct-horse")
	if err != nil {
		t.Fatalf("login: %v", err)
	}
	if loggedIn.User.ID != registered.User.ID {
		t.Fatalf("login user ID = %d, want %d", loggedIn.User.ID, registered.User.ID)
	}

	if _, err := auth.Login(ctx, "amina@example.com", "wrong-password"); !errors.Is(err, service.ErrInvalidCredentials) {
		t.Fatalf("wrong password error = %v, want ErrInvalidCredentials", err)
	}
	if _, err := auth.Register(ctx, "Amina", "amina@example.com", "another-password"); !errors.Is(err, service.ErrEmailTaken) {
		t.Fatalf("duplicate email error = %v, want ErrEmailTaken", err)
	}
}

func TestAuthRejectsWeakConfigurationAndInvalidRegistration(t *testing.T) {
	ctx := context.Background()
	store, err := repository.Open(ctx, ":memory:")
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	defer store.Close()

	if _, err := service.NewAuth(store, "too-short"); err == nil {
		t.Fatal("NewAuth accepted a short JWT secret")
	}
	auth, err := service.NewAuth(store, strings.Repeat("s", 32))
	if err != nil {
		t.Fatalf("create auth service: %v", err)
	}

	cases := []struct {
		name, email, password string
	}{
		{"Amina", "not-an-email", "long-enough-password"},
		{"Amina", "amina@example.com", "short"},
		{"", "amina@example.com", "long-enough-password"},
	}
	for _, test := range cases {
		t.Run(test.email+"/"+test.password, func(t *testing.T) {
			if _, err := auth.Register(ctx, test.name, test.email, test.password); !errors.Is(err, service.ErrInvalidInput) {
				t.Fatalf("Register error = %v, want ErrInvalidInput", err)
			}
		})
	}
}
