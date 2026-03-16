package model

import "context"

type JWTClaim struct {
	UserID string `json:"user_id"`
	Role   string `json:"role"`
}

func GetJWTClaimFromContext(ctx context.Context) (JWTClaim, bool) {
	val := ctx.Value("VAR_AUTH")
	if val == nil {
		return JWTClaim{}, false
	}

	switch v := val.(type) {
	case JWTClaim:
		return v, true
	case *JWTClaim:
		if v != nil {
			return *v, true
		}
	}
	return JWTClaim{}, false
}
