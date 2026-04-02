package models

import "github.com/google/uuid"

type Schedule struct {
	ID 			string		`json:"id"`
	RoomID 		uuid.UUID  	`json:"roomId"`
	DaysOfWeek 	[]int   	`json:"daysOfWeek"`
	StartTime   string  	`json:"startTime"`
	EndTime     string  	`json:"endTime"`
}