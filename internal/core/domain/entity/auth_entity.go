package entity

import "time"

type LoginRequest struct {
	Email    string
	Password string
}

type AccessToken struct {
	AccessToken string
	ExpiredAt   time.Time
}
