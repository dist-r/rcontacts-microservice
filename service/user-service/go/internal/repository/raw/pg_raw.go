package raw

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/rcontacts-microservice/service/user-service/go/internal/module"
)

type PGRawUserRepository struct {
	db *pgxpool.Pool
}

func NewPGRawUserRepository(db *pgxpool.Pool) module.Repository {
	return &PGRawUserRepository{db: db}
}

func (r *PGRawUserRepository) Create(ctx context.Context, u *module.User) error {

	uuidUser := uuid.New()
	user := &module.User{
		Id:       uuidUser.String(),
		Username: u.Username,
		Name:     u.Name,
		Email:    u.Email,
		Password: u.Password,
	}
	_, err := r.db.Exec(ctx,
		`INSERT INTO users (id, username, name, email, password) 
         VALUES ($1, $2, $3, $4, $5)`,
		user.Id, user.Username, user.Name, user.Email, user.Password,
	)
	return err
}

func (r *PGRawUserRepository) GetById(ctx context.Context, id string) (*module.User, error) {
	u := &module.User{}

	err := r.db.QueryRow(ctx,
		`SELECT id, username, name, email, password 
         FROM users WHERE id=$1`,
		id,
	).Scan(&u.Id, &u.Username, &u.Name, &u.Email, &u.Password)

	if err != nil {
		return nil, err
	}

	return u, nil
}

func (r *PGRawUserRepository) GetByEmail(ctx context.Context, email string) (*module.User, error) {
	u := &module.User{}

	err := r.db.QueryRow(ctx,
		`SELECT id, username, name, email, password 
         FROM users WHERE email=$1`,
		email,
	).Scan(&u.Id, &u.Username, &u.Name, &u.Email, &u.Password)

	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}

	return u, nil
}
