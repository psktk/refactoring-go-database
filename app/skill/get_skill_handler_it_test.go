package skill

import (
	"database/sql"
	"reflect"
	"testing"

	"github.com/gin-gonic/gin"
	_ "modernc.org/sqlite"
)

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

func TestGetSkillByKeyHandlerIT(t *testing.T) {
	t.Run("should return a skill by key", func(t *testing.T) {
		// arrange
		db, _ := sql.Open("sqlite", "file:TestGetSkillByKeyHandlerIT?mode=memory&cache=shared")
		defer db.Close()

		gosql := `INSERT INTO skill (key, name, description, logo) VALUES ('go', 'Go', 'Go is a statically typed, compiled programming language designed at Google by Robert Griesemer, Rob Pike, and Ken Thompson.', 'https://golang.org/doc/gopher/frontpage.png');`

		db.Exec(skillTable)
		db.Exec(gosql)

		st := storage{db: db}
		h := handler{
			storage: st,
		}
		c := &mockContext{
			ok: make(map[string]any),
		}
		// act
		h.getSkillByKey(c)

		// assert
		if c.status != 200 {
			t.Errorf("Expected status to be 200, but got %d", c.status)
		}

		want := Skill{
			Key:         "go",
			Name:        "Go",
			Description: "Go is a statically typed, compiled programming language designed at Google by Robert Griesemer, Rob Pike, and Ken Thompson.",
			Logo:        "https://golang.org/doc/gopher/frontpage.png",
			Levels:      []Level{},
			Tags:        []string{},
		}
		got := c.ok["data"].(Skill)
		if !reflect.DeepEqual(got, want) { // assert.Equal(t, want, got)
			t.Errorf("Expected data to be %v, but got %v", want, c.ok["data"])
		}
	})
}
