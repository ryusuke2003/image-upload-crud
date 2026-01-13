package model

import (
	"time"
)

type Image struct {
	ID           uint      `gorm:"primaryKey"`
	S3Bucket     *string
	S3Key        *string    `gorm:"uniqueIndex"`
	OriginalName string    `gorm:"not null"`
	ContentType  string    `gorm:"not null"`
	FileSize     int64     `gorm:"not null"`
	CreatedAt    time.Time
	UpdatedAt    time.Time
}