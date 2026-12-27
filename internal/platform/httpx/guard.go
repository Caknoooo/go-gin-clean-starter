package httpx

import (
	"net/http"
	"slices"
	"strings"

	"github.com/gin-gonic/gin"
)

const (
	principalKey = "principal"

	detailTokenNotFound = "token not found"
	detailTokenInvalid  = "token not valid"
	detailDenied        = "denied access"
)

type Principal struct {
	UserID string
	Role   string
}

type AccessTokenVerifier interface {
	VerifyAccessToken(token string) (Principal, error)
}

type Guard struct {
	verifier AccessTokenVerifier
}

func NewGuard(verifier AccessTokenVerifier) Guard {
	return Guard{verifier: verifier}
}

func (g Guard) Authenticated() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		header := ctx.GetHeader("Authorization")
		if header == "" {
			abort(ctx, http.StatusUnauthorized, messageRequestFailed, detailTokenNotFound)
			return
		}

		token, ok := strings.CutPrefix(header, "Bearer ")
		if !ok {
			abort(ctx, http.StatusUnauthorized, messageRequestFailed, detailTokenInvalid)
			return
		}

		principal, err := g.verifier.VerifyAccessToken(token)
		if err != nil {
			abort(ctx, http.StatusUnauthorized, messageRequestFailed, detailTokenInvalid)
			return
		}

		ctx.Set(principalKey, principal)
		ctx.Next()
	}
}

func (g Guard) HasRole(roles ...string) gin.HandlerFunc {
	return allow(func(_ *gin.Context, principal Principal) bool {
		return slices.Contains(roles, principal.Role)
	})
}

func (g Guard) SelfOrRole(param string, roles ...string) gin.HandlerFunc {
	return allow(func(ctx *gin.Context, principal Principal) bool {
		return principal.UserID == ctx.Param(param) || slices.Contains(roles, principal.Role)
	})
}

func CurrentPrincipal(ctx *gin.Context) Principal {
	return ctx.MustGet(principalKey).(Principal)
}

func allow(permitted func(*gin.Context, Principal) bool) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		if !permitted(ctx, CurrentPrincipal(ctx)) {
			abort(ctx, http.StatusForbidden, messageRequestFailed, detailDenied)
			return
		}
		ctx.Next()
	}
}
