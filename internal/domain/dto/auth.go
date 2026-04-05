package dto

import (
	"time"

	"github.com/google/uuid"
)

type DummyLoginRequest struct {
	Role string `json:"role" binding:"required"`
}

type RegisterRequest struct {
	Email 		string `json:"email" binding:"required,email"`
	Password 	string `json:"password" binding:"required,min=8,max=72"`
	Role 		string `json:"role" binding:"required,oneof=admin user guest"`
}

type LoginRequest struct {
	Email 		string `json:"email" binding:"required,email"`
	Password 	string `json:"password" binding:"required,min=8,max=72"`
}

type User struct {
	ID 			uuid.UUID	`json:"id"`
	Email 		string		`json:"email"`
	Role		string		`json:"role"`
	CreatedAt 	time.Time	`json:"createdAt"`
}