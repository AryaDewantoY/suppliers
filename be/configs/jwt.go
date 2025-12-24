package configs

import (
	"suplier/utils"

	"github.com/golang-jwt/jwt/v5"
)

func UnmarshalClaims(secret, tokenString string) (*utils.JWTClaims, error) {

	var claims utils.JWTClaims

	token, err := jwt.ParseWithClaims(tokenString, &claims, func(t *jwt.Token) (interface{}, error) {

		return []byte(secret), nil
	})

	if err != nil {
		return nil, err
	}

	if !token.Valid {
		return nil, jwt.ErrTokenNotValidYet
	}

	return &claims, nil
}

func MarshalClaims(secret string, claims *utils.JWTClaims) (*utils.JWTToken, error) {
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	tokenString, err := token.SignedString([]byte(secret))
	if err != nil {
		return nil, err
	}

	output := &utils.JWTToken{
		TokenString: tokenString,
		ExpiredAt:   claims.ExpiresAt.Time,
	}

	return output, nil
}
