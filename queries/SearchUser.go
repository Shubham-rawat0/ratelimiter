package queries

import (
	"context"

	models "github.com/Shubham-rawat0/ratelimiter/Models"
	"github.com/Shubham-rawat0/ratelimiter/database"
)

const getUserByEmail = `SELECT email FROM users WHERE email = $1;`

func GetUserByEmail(ctx context.Context, user models.User)(string,error){
	var existingUser string
	err := database.DB.QueryRow(
		ctx,
		getUserByEmail,
		user.Email,
	).Scan(
		&existingUser,
	)
	return existingUser , err
}
