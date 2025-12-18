package db

import (
	"context"
	"errors"

	"github.com/Vadim-Makhnev/microservices-go/internal/application/core/domain"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	_ "github.com/lib/pq"
)

type Adapter struct {
	db *pgx.Conn
}

func (a *Adapter) Save(ctx context.Context, user *domain.User) error {
	query := `
		INSERT INTO users (name, email, password_hash)
		VALUES ($1, $2, $3)
		RETURNING id, created_at`

	args := []any{user.Name, user.Email, user.Password}

	err := a.db.QueryRow(ctx, query, args...).Scan(
		&user.ID,
		&user.CreatedAt,
	)

	if err != nil {
		var pgErr *pgconn.PgError
		switch {
		case errors.As(err, &pgErr) && pgErr.Code == "23505":
			return domain.ErrUserAlreadyExists
		default:
			return err
		}
	}

	return nil
}

func NewAdapter(dataSourceUrl string) (*Adapter, error) {
	db, err := pgx.Connect(context.Background(), dataSourceUrl)
	if err != nil {
		return nil, err
	}

	err = db.Ping(context.Background())
	if err != nil {
		return nil, err
	}

	return &Adapter{db: db}, nil
}
