package dto

type DummyLoginRequest struct {
	Role string `json:"role" binding:"required"`
}