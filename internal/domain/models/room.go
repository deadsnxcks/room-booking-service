package models

import (
	"time"

	"github.com/google/uuid"
)

type Room struct {
	ID 			uuid.UUID	`json:"id"`
	Name 		string      `json:"name"`
	Description *string 	`json:"description,omitempty"`
	Capacity    *int    	`json:"capacity,omitempty"`
	CreatedAt   time.Time  	`json:"created_at,omitempty"`
}