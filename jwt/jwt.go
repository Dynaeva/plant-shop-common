package jwt

import (
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// секретный ключ
var JwtKey = []byte("super-secret-key")

// GenerateToken создание JWT
func GenerateToken(
	email string,
) (string, error) {

	// payload токена
	claims := jwt.MapClaims{
		"email": email,

		// срок жизни токена
		"exp": time.Now().
			Add(time.Hour * 24).
			Unix(),
	}

	// создаем token
	token := jwt.NewWithClaims(
		jwt.SigningMethodHS256,
		claims,
	)

	// подписываем token
	return token.SignedString(JwtKey)
}
