package repository

import "errors"

var (
	ErrScheduleAlreadyExists = errors.New("schedule already exists")
	ErrRoomNotFound = errors.New("room not found")
)