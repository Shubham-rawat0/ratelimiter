package models

import (
	"time"

	"github.com/google/uuid"
)


type User struct {
	UserID    uuid.UUID `json:"userId"`
	Name      string    `json:"name"`
	Email	  string	`json:"email"`
	Token	  string	`json:"token"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}
