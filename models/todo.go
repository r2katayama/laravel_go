package models

import "time"

type Todo struct {
	ID          int64      `json:"id"`
	Title       string     `json:"title"`
	CompletedAt *time.Time `json:"completed_at"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}
