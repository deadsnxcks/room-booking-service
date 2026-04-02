package domain

import "errors"

var (
	ErrInvalidRole = errors.New("invalid role")

	ErrRoomNotFound = errors.New("room not found")
	ErrScheduleAlreadyExists = errors.New("schedule already exists")
)