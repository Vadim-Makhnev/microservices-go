package ports

import (
	"context"

	"github.com/Vadim-Makhnev/microservices-go/internal/application/core/domain"
)

type APIPort interface {
	RegisterUser(ctx context.Context, user *domain.User) error
}
