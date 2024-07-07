package skill

import "github.com/gin-gonic/gin"

type mockContext struct {
	status int
	ok     gin.H
}

func (m *mockContext) Param(key string) string {
	return "go"
}

func (m *mockContext) JSON(code int, obj interface{}) {
	m.status = code
	m.ok = obj.(gin.H)
}

const skillTable = `CREATE TABLE skill (
	key TEXT PRIMARY KEY,
	name TEXT NOT NULL DEFAULT '',
	description TEXT NOT NULL DEFAULT '',
	logo TEXT NOT NULL DEFAULT '',
	levels JSONB NOT NULL DEFAULT '[]',
	tags TEXT[] NOT NULL DEFAULT '{}'
);`
