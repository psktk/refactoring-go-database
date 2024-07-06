package skill

import (
	"database/sql"
)

type Level struct {
	Key          string   `json:"key"`
	Name         string   `json:"name"`
	Brief        string   `json:"brief"`
	Descriptions []string `json:"descriptions"`
	Level        int      `json:"level"`
}

type Skill struct {
	Key         string   `json:"key"`
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Logo        string   `json:"logo"`
	Levels      []Level  `json:"levels"`
	Tags        []string `json:"tags"`
}

type appContext interface {
	Param(key string) string
	JSON(code int, obj any)
}

type handler struct {
	db      *sql.DB // for compatibility reason
	storage storage
}

func NewHandler(s storage) handler {
	return handler{db: s.db, storage: s}
}
