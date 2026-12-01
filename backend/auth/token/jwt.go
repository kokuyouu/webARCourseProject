package token

import (
	"time"

	"github.com/golang-jwt/jwt/v5"

	"webar.local/backend/auth/domain"
)

type JWT struct {
	Secret []byte
}

func (j JWT) Issue(user domain.Identity) (string, error) {
	now := time.Now()
	claims := jwt.RegisteredClaims{
		Issuer:    "webar-auth",
		Subject:   user.ID,
		Audience:  jwt.ClaimStrings{"webar-gateway"},
		ExpiresAt: jwt.NewNumericDate(now.Add(15 * time.Minute)),
		IssuedAt:  jwt.NewNumericDate(now),
	}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(j.Secret)
}
