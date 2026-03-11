package middleware

import (
	"context"
	"net/http"
	"strings"

	"github.com/dreammnck/hivemind-common/app"
	"github.com/dreammnck/hivemind-common/token"
	"github.com/dreammnck/hivemind-common/wrapper"

	"github.com/gin-gonic/gin"
)

const (
	CtxAuthClaims string = "auth_claims"
	Code          string = "code"
	Message       string = "message"
	Scheme        string = "Bearer "
)

type authHeader struct {
	Authorization string `header:"Authorization" binding:"required"`
}

func Jwt(jwtManager token.JWTParser, jwtVerifier token.JWTVerifier) gin.HandlerFunc {
	return func(c *gin.Context) {

		header := new(authHeader)
		if err := c.BindHeader(header); err != nil {
			wrapper.Respond(c, wrapper.ResponseOption[any]{
				HTTPStatus: http.StatusUnauthorized,
				Code:       app.CodeUnauthorized,
				Message:    app.MessageUnauthorized,
			})

			c.Abort()
			return
		}

		token := strings.TrimPrefix(header.Authorization, Scheme)
		token = strings.TrimSpace(token)

		err := jwtVerifier.VerifySignatureES256(token)
		if err != nil {
			wrapper.Respond(c, wrapper.ResponseOption[any]{
				HTTPStatus: http.StatusUnauthorized,
				Code:       app.CodeUnauthorized,
				Message:    app.MessageUnauthorized,
			})

			c.Abort()
			return
		}

		claim, err := jwtManager.ParseToken(token)
		if err != nil {
			wrapper.Respond(c, wrapper.ResponseOption[any]{
				HTTPStatus: http.StatusUnauthorized,
				Code:       app.CodeUnauthorized,
				Message:    app.MessageUnauthorized,
			})

			c.Abort()
			return
		}

		if err := jwtManager.ValidateClaims(claim); err != nil {
			wrapper.Respond(c, wrapper.ResponseOption[any]{
				HTTPStatus: http.StatusUnauthorized,
				Code:       app.CodeUnauthorized,
				Message:    app.MessageUnauthorized,
			})

			c.Abort()
			return
		}

		c.Set(CtxAuthClaims, claim)

		ctx := context.WithValue(c.Request.Context(), CtxAuthClaims, claim)
		c.Request = c.Request.WithContext(ctx)
		c.Next()
	}
}
