package auth

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
)

var (
	ErrTokenExpired  = errors.New("token expired")
	ErrTokenInvalid  = errors.New("token invalid")
)

type JWTIssuer struct {
	secret []byte
	ttl    time.Duration
}

func NewJWTIssuer(secret []byte, ttl time.Duration) *JWTIssuer {
	return &JWTIssuer{secret: secret, ttl: ttl}
}

type jwtHeader struct {
	Alg string `json:"alg"`
	Typ string `json:"typ"`
}

type jwtClaims struct {
	Sub string `json:"sub"`
	Iat int64  `json:"iat"`
	Exp int64  `json:"exp"`
}

func (j *JWTIssuer) Issue(learnerID uuid.UUID) (string, error) {
	now := time.Now().UTC()
	hdr, _ := json.Marshal(jwtHeader{Alg: "HS256", Typ: "JWT"})
	claims, _ := json.Marshal(jwtClaims{
		Sub: learnerID.String(),
		Iat: now.Unix(),
		Exp: now.Add(j.ttl).Unix(),
	})
	h := b64(hdr) + "." + b64(claims)
	sig := sign([]byte(h), j.secret)
	return h + "." + b64(sig), nil
}

func (j *JWTIssuer) Verify(token string) (uuid.UUID, error) {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return uuid.Nil, ErrTokenInvalid
	}
	h := parts[0] + "." + parts[1]
	expectedSig := b64(sign([]byte(h), j.secret))
	if !hmac.Equal([]byte(parts[2]), []byte(expectedSig)) {
		return uuid.Nil, ErrTokenInvalid
	}

	claimsBytes, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return uuid.Nil, ErrTokenInvalid
	}
	var claims jwtClaims
	if err := json.Unmarshal(claimsBytes, &claims); err != nil {
		return uuid.Nil, ErrTokenInvalid
	}
	if time.Now().UTC().Unix() > claims.Exp {
		return uuid.Nil, ErrTokenExpired
	}
	id, err := uuid.Parse(claims.Sub)
	if err != nil {
		return uuid.Nil, ErrTokenInvalid
	}
	return id, nil
}

func b64(data []byte) string {
	return base64.RawURLEncoding.EncodeToString(data)
}

func sign(data, secret []byte) []byte {
	mac := hmac.New(sha256.New, secret)
	mac.Write(data)
	return mac.Sum(nil)
}
