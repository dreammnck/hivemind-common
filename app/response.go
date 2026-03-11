package app

type Code string

const (
	CodeSuccess        Code = "0000"
	CodeBadRequest     Code = "HM400"
	CodeUnauthorized   Code = "HM401"
	CodeForbidden      Code = "HM403"
	CodeNotFound       Code = "HM404"
	CodeInternalError  Code = "HM500"
	CodeServiceUnavail Code = "HM503"
	CodeTimeout        Code = "HM504"
)

type Message string

const (
	MessageSuccess        Message = "Success"
	MessageBadRequest     Message = "Bad Request"
	MessageUnauthorized   Message = "Unauthorized"
	MessageForbidden      Message = "Forbidden"
	MessageNotFound       Message = "Not Found"
	MessageInternalError  Message = "Internal Server Error"
	MessageServiceUnavail Message = "Service Unavailable"
	MessageTimeout        Message = "Gateway Timeout"
)

type Response[T any] struct {
	Code    Code    `json:"code"`
	Message Message `json:"message"`
	Data    *T      `json:"data,omitempty"`
}
