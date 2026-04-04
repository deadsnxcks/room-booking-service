package repository

import "errors"

var (
	ErrScheduleAlreadyExists = errors.New("schedule already exists")
	ErrRoomNotFound = errors.New("room not found")

	ErrSlotAlreadyBooked = errors.New("slot is already booked")
    ErrInvalidSlotOrUser = errors.New("slot or user does not exist")
	ErrSlotNotFound      = errors.New("slot not found")
	
	ErrBookingNotFound = errors.New("booking not found")
)