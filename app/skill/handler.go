package skill

type handler struct {
	storage storage
}

func NewHandler(s storage) handler {
	return handler{storage: s}
}

type appContext interface {
	Param(key string) string
	JSON(code int, obj any)
}
