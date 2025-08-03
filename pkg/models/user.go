package models

import (
	"encoding/json"
	"time"
)

type UserCreatedEvent struct {
	UserID    string    `json:"user_id"`
	Email     string    `json:"email"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
}

func (u *UserCreatedEvent) ToJSON() ([]byte, error) {
	return json.Marshal(u)
}

func FromJSON(data []byte) (*UserCreatedEvent, error) {
	var event UserCreatedEvent
	err := json.Unmarshal(data, &event)
	if err != nil {
		return nil, err
	}
	return &event, nil
}

type CreateUserRequest struct {
	Email string `json:"email" binding:"required,email"`
	Name  string `json:"name" binding:"required,min=2"`
}

type CreateUserResponse struct {
	UserID  string `json:"user_id"`
	Message string `json:"message"`
}
