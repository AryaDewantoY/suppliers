package utils

import (
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// type JWTClaims struct {
// 	UserID   string `json:"id,omitempty"`
// 	Username string `json:"username,omitempty"`
// 	Password string `json:"password,omitempty"`
// 	Role     string `json:"role,omitempty"`
// 	jwt.RegisteredClaims
// }

type JWTClaims struct {
	UserID uint   `json:"user_id"`
	Role   string `json:"role"`
	jwt.RegisteredClaims
}

type JWTToken struct {
	TokenString string    `json:"tokenString,omitempty"`
	ExpiredAt   time.Time `json:"expiredAt,omitempty"`
}

func (d JWTToken) GetBearer() string {
	return fmt.Sprintf("Bearer %s", d.TokenString)
}
