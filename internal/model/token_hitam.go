package model

import "time"

type TokenHitam struct {
	ID              uint      `gorm:"primaryKey"`
	Jti             string    `gorm:"size:64;uniqueIndex"`
	KedaluwarsaPada time.Time
}