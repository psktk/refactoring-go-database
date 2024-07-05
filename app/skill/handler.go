package skill

type handler struct {
	storage storage
}

func NewHandler(s storage) handler {
	return handler{storage: s}
}
