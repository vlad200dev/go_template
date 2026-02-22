package dto

import "github.com/golang-jwt/jwt/v5"

type AuthResponse struct {
	Login       string `json:"login"`
	AccessToken string `json:"access_token"`
}

type Claims struct {
	UserID string `json:"sub"`
	jwt.RegisteredClaims
}
