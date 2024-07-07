package app

type Context interface {
	Param(key string) string
	JSON(code int, obj any)
}
