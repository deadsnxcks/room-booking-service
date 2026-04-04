package models

import (
	"time"

	"github.com/google/uuid"
)

type Booking struct {
	ID 				uuid.UUID	`json:"id"`
	SlotID			uuid.UUID	`json:"slotId"`
	UserID			uuid.UUID	`json:"userId"`
	Status			string		`json:"status"`
	ConferenceLink	string		`json:"conferenceLink"`
	CreatedAt		time.Time	`json:"createdAt"`
}