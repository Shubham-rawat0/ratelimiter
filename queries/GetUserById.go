package queries

import (
	"context"
"github.com/google/uuid"
	models "github.com/Shubham-rawat0/ratelimiter/Models"
	"github.com/Shubham-rawat0/ratelimiter/database"
)

const getUserByID = `SELECT * FROM users WHERE id = $1;`

func GetUserByID(ctx context.Context, userID uuid.UUID)(models.User,error){
	user := models.User{}
	err := database.DB.QueryRow(
		ctx,
		getUserByID,
		userID,
	).Scan(
		&user.UserID,
		&user.Name,
		&user.Email,
		&user.Token,
		&user.CreatedAt,
		&user.UpdatedAt,
	)
	return user , err
}
