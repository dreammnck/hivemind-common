package wrapper

import (
	"github.com/dreammnck/hivemind-common/app"

	"github.com/gin-gonic/gin"
)

const CtxResponseMeta = "response_meta"

type ResponseMeta struct {
	HTTPStatus int
	Code       app.Code
	TraceID    string
	Err        error
}

type ResponseOption[T any] struct {
	HTTPStatus int
	Code       app.Code
	Message    app.Message
	Data       *T

	TraceID string
	Err     error
}

func Respond[T any](c *gin.Context, opt ResponseOption[T]) {
	c.Set(CtxResponseMeta, ResponseMeta{
		HTTPStatus: opt.HTTPStatus,
		Code:       opt.Code,
		TraceID:    opt.TraceID,
		Err:        opt.Err,
	})

	c.JSON(opt.HTTPStatus, app.Response[T]{
		Code:    opt.Code,
		Message: opt.Message,
		Data:    opt.Data, // nil → omitted
	})
}
