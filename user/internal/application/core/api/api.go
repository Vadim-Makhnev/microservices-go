package api

import (
	"context"
	"errors"
	"fmt"

	"github.com/Vadim-Makhnev/microservices-go/internal/application/core/domain"
	"github.com/Vadim-Makhnev/microservices-go/internal/ports"
	"golang.org/x/crypto/bcrypt"
)

type Application struct {
	db ports.DBPort
}

func NewApplication(db ports.DBPort) *Application {
	return &Application{
		db: db,
	}
}

func (a *Application) RegisterUser(ctx context.Context, user *domain.User) error {
	hashed, err := bcrypt.GenerateFromPassword([]byte(user.Password), 12)
	if err != nil {
		return fmt.Errorf("hash password for user %s: %w", user.Email, err)
	}

	user.Password = string(hashed)

	err = a.db.Save(ctx, user)
	if err != nil {
		switch {
		case errors.Is(err, domain.ErrUserAlreadyExists):
			return err
		default:
			return err
		}
	}

	return nil
}
