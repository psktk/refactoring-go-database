package skill

type handler struct {
	storage storage
}

type appContext interface {
	Param(key string) string
	JSON(code int, obj any)
}

func NewHandler(s storage) handler {
	return handler{storage: s}
}
