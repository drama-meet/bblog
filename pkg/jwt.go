package pkg

import (
	"errors"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

var ErrInvalidJWTConfig = errors.New("JWT secret must be at least 32 bytes and ttl must be positive")

// 这个会塞进token中
type Claims struct {
	UserId               uint `json:"user_id"`
	jwt.RegisteredClaims      //jwt包中自带的结构体
}

// 负责签发和验收token
type JWTManager struct {
	secret []byte        //密钥
	ttl    time.Duration //有效期
}

func NewJWTManager(secret string, ttl time.Duration) (*JWTManager, error) {
	if strings.TrimSpace(secret) == "" || ttl <= 0 {
		return nil, ErrInvalidJWTConfig
	}
	return &JWTManager{secret: []byte(secret), ttl: ttl}, nil
}

// 给用户签发token
func (m *JWTManager) GiveToken(userId uint) (string, error) {

	now := time.Now()
	claims := Claims{
		UserId: userId,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(now.Add(m.ttl)),
			IssuedAt:  jwt.NewNumericDate(now),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims) //选择jwt的算法进行盖章
	return token.SignedString(m.secret)
}

// 验证token的合法性并取出数据
func (m *JWTManager) IsTokenRight(tokenStr string) (*Claims, error) {
	if strings.TrimSpace(tokenStr) == "" {
		return nil, errors.New("token cannot be empty")
	}

	claims := &Claims{}
	token, err := jwt.ParseWithClaims(tokenStr, claims,
		func(t *jwt.Token) (interface{}, error) {
			return m.secret, nil
		},
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithExpirationRequired(),
		jwt.WithIssuedAt())
	if err != nil {
		return nil, err
	}
	if !token.Valid || claims.UserId == 0 {
		return nil, errors.New("无效token") //jwt自带的判定方式
	}
	return claims, nil
}
