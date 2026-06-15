package repository

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Prayas-35/AgeLens/db/sqlc"
	"github.com/Prayas-35/AgeLens/internal/models"
)

// UserRepository defines interface for user repository operations
type UserRepository interface {
	Create(ctx context.Context, name string, dob time.Time) (models.User, error)
	GetByID(ctx context.Context, id int32) (models.User, error)
	Update(ctx context.Context, id int32, name string, dob time.Time) (models.User, error)
	Delete(ctx context.Context, id int32) error
	List(ctx context.Context) ([]models.User, error)
	ListPaginated(ctx context.Context, limit, offset int32) ([]models.User, error)
}

type sqlcUserRepository struct {
	q    *db.Queries
	pool *pgxpool.Pool
}

// NewUserRepository creates an instance of UserRepository
func NewUserRepository(pool *pgxpool.Pool) UserRepository {
	return &sqlcUserRepository{
		q:    db.New(pool),
		pool: pool,
	}
}

func toPgDate(t time.Time) pgtype.Date {
	return pgtype.Date{
		Time:  t,
		Valid: true,
	}
}

func fromPgDate(d pgtype.Date) models.Date {
	if !d.Valid {
		return models.Date{}
	}
	return models.Date(d.Time)
}

func (r *sqlcUserRepository) Create(ctx context.Context, name string, dob time.Time) (models.User, error) {
	u, err := r.q.CreateUser(ctx, db.CreateUserParams{
		Name: name,
		Dob:  toPgDate(dob),
	})
	if err != nil {
		return models.User{}, err
	}
	return models.User{
		ID:   u.ID,
		Name: u.Name,
		Dob:  fromPgDate(u.Dob),
	}, nil
}

func (r *sqlcUserRepository) GetByID(ctx context.Context, id int32) (models.User, error) {
	u, err := r.q.GetUserByID(ctx, id)
	if err != nil {
		return models.User{}, err
	}
	return models.User{
		ID:   u.ID,
		Name: u.Name,
		Dob:  fromPgDate(u.Dob),
	}, nil
}

func (r *sqlcUserRepository) Update(ctx context.Context, id int32, name string, dob time.Time) (models.User, error) {
	u, err := r.q.UpdateUser(ctx, db.UpdateUserParams{
		ID:   id,
		Name: name,
		Dob:  toPgDate(dob),
	})
	if err != nil {
		return models.User{}, err
	}
	return models.User{
		ID:   u.ID,
		Name: u.Name,
		Dob:  fromPgDate(u.Dob),
	}, nil
}

func (r *sqlcUserRepository) Delete(ctx context.Context, id int32) error {
	return r.q.DeleteUser(ctx, id)
}

func (r *sqlcUserRepository) List(ctx context.Context) ([]models.User, error) {
	users, err := r.q.ListUsers(ctx)
	if err != nil {
		return nil, err
	}
	res := make([]models.User, len(users))
	for i, u := range users {
		res[i] = models.User{
			ID:   u.ID,
			Name: u.Name,
			Dob:  fromPgDate(u.Dob),
		}
	}
	return res, nil
}

func (r *sqlcUserRepository) ListPaginated(ctx context.Context, limit, offset int32) ([]models.User, error) {
	users, err := r.q.ListUsersPaginated(ctx, db.ListUsersPaginatedParams{
		Limit:  limit,
		Offset: offset,
	})
	if err != nil {
		return nil, err
	}
	res := make([]models.User, len(users))
	for i, u := range users {
		res[i] = models.User{
			ID:   u.ID,
			Name: u.Name,
			Dob:  fromPgDate(u.Dob),
		}
	}
	return res, nil
}
