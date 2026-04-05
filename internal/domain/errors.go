package domain

import "errors"

var (
	ErrInvalidRole = errors.New("invalid role")

	ErrRoomNotFound = errors.New("room not found")
	ErrScheduleAlreadyExists = errors.New("schedule already exists")

	ErrSlotAlreadyBooked = errors.New("slot is already booked")
    ErrInvalidSlotOrUser = errors.New("slot or user does not exist")
	ErrConferenceServiceUnavailable = errors.New("failed to generate conference link")
	ErrSlotInPast = errors.New("slot in the past")
	ErrSlotNotFound = errors.New("slot not found")

	ErrBookingNotFound = errors.New("booking not found")
	ErrAnotherUser = errors.New("to cancel another user's booking")

	ErrUserAlreadyExists = errors.New("user already exists")
	ErrInvalidCredentials = errors.New("invalid email or password")
)