package middlewares

import (
	"fmt"
	"strings"
	"suplier/enums"
	"suplier/utils"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
)

type CustomClaims struct {
	Role string `json:"role"`
	jwt.RegisteredClaims
}

type RBACMiddleware struct {
	Secret   string
	Duration time.Duration
}

func NewRBACMiddleware(secret string, duration time.Duration) *RBACMiddleware {
	return &RBACMiddleware{
		Secret:   secret,
		Duration: duration,
	}
}

func (m RBACMiddleware) allowRole(allowed []string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		authorization := c.Get(fiber.HeaderAuthorization)
		fmt.Println("DEBUG Authorization Header:", authorization)

		authFields := strings.Fields(authorization)
		if len(authFields) < 2 {
			fmt.Println("DEBUG Token missing or incomplete")
			return c.Status(fiber.StatusUnauthorized).JSON(utils.APIResponse{
				Status: enums.StatusTokenInvalid,
			})
		}

		if authFields[0] != "Bearer" {
			fmt.Println("DEBUG Token type is not Bearer")
			return c.Status(fiber.StatusUnauthorized).JSON(utils.APIResponse{
				Status: enums.StatusTokenInvalid,
			})
		}

		claims := &utils.JWTClaims{}
		token, err := jwt.ParseWithClaims(authFields[1], claims, func(t *jwt.Token) (interface{}, error) {
			return []byte(m.Secret), nil
		})

		if err != nil || !token.Valid {
			fmt.Println("DEBUG Token parsing failed:", err)
			return c.Status(fiber.StatusUnauthorized).JSON(utils.APIResponse{
				Status: enums.StatusUnauthorized,
			})
		}

		if time.Until(claims.ExpiresAt.Time) <= 5*time.Minute {
			claims.ExpiresAt = jwt.NewNumericDate(time.Now().Add(m.Duration))
			newToken := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
			signedToken, err := newToken.SignedString([]byte(m.Secret))
			if err != nil {
				return c.Status(fiber.StatusUnauthorized).JSON(utils.APIResponse{
					Status: enums.StatusUnauthorized,
				})
			}
			fmt.Println("tes 2")
			authorization = "Bearer " + signedToken
		}
		c.Set(fiber.HeaderAuthorization, authorization)
		c.Locals("user_id", claims.UserID)
		c.Locals("role", claims.Role)
		c.Locals("claims", claims)

		for _, allow := range allowed {
			if claims.Role == allow {
				fmt.Println("DEBUG Role matched, proceeding")
				return c.Next()
			}
		}

		fmt.Println("DEBUG Role does not match")
		return c.Status(fiber.StatusForbidden).JSON(utils.APIResponse{
			Status: enums.StatusAccessForbidden,
		})
	}
}

func (m RBACMiddleware) AllowAdmin() fiber.Handler {
	return m.allowRole([]string{enums.RoleAdmin})
}

func (m RBACMiddleware) AllowUser() fiber.Handler {
	return m.allowRole([]string{enums.RoleUser})
}
