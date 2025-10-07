package model

import "github.com/golang-jwt/jwt/v5"

type JitsiClaims struct {
	Context map[string]interface{} `json:"context"`
	jwt.RegisteredClaims
}
