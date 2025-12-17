package ports

import (
	"context"

	"github.com/Vadim-Makhnev/microservices-go/internal/application/core/domain"
)

type DBPort interface {
	Save(ctx context.Context, user *domain.User) error
}
