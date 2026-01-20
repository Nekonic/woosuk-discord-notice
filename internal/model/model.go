package model

import "time"

// Notice represents a notice from the university website.
type Notice struct {
	ID        string   `gorm:"primaryKey"`
	Title     string
	Link      string
	Category  string
	Content   string
	Summary   string
	Tags      []string `gorm:"serializer:json"`
	CreatedAt time.Time
}
