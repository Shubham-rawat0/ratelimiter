package queries

import (
	"context"

	models "github.com/Shubham-rawat0/ratelimiter/Models"
	"github.com/Shubham-rawat0/ratelimiter/database"
)

const Adduser = `INSERT INTO users (id, name, token ,email) VALUES ($1, $2, $3, $4) RETURNING id, name, token ,email, created_at, updated_at;`

func CreateUser(ctx context.Context, user models.User) (models.User, error) {
	err := database.DB.QueryRow(
		ctx,
		Adduser,
		user.UserID,
		user.Name,
		user.Token,
		user.Email,
	).Scan(
		&user.UserID,
		&user.Name,
		&user.Token,
		&user.Email,
		&user.CreatedAt,
		&user.UpdatedAt,
	)

	return user, err
}