package skill

import (
	"bytes"
	"testing"

	"github.com/lib/pq"
	"github.com/stretchr/testify/assert"
)

type mockRow struct {
	data SkillStore
}

func (m *mockRow) Scan(dest ...any) error {
	*(dest[0].(*string)) = m.data.Key
	*(dest[1].(*string)) = m.data.Name
	*(dest[2].(*string)) = m.data.Description
	*(dest[3].(*string)) = m.data.Logo
	*(dest[4].(*[]byte)) = bytes.Clone(m.data.Levels)
	*(dest[5].(*pq.StringArray)) = m.data.Tags
	return nil
}

func TestSkillStore(t *testing.T) {
	t.Run("toSkill: should return skill", func(t *testing.T) {
		ss := SkillStore{
			Key:         "java_script",
			Name:        "JavaScript",
			Description: "description",
			Logo:        "http://logo.com/logo.png",
			Tags:        []string{"tag1", "tag2"},
		}
		levels := []Level{{Level: 1, Descriptions: []string{"level description"}}}

		s := ss.toSkill(levels)

		assert.Equal(t, "java_script", s.Key)
		assert.Equal(t, "JavaScript", s.Name)
		assert.Equal(t, "description", s.Description)
		assert.Equal(t, "http://logo.com/logo.png", s.Logo)
		assert.Equal(t, levels, s.Levels)
		assert.Equal(t, []string{"tag1", "tag2"}, s.Tags)
	})

	t.Run("unmarshalLevel: should unmarshal levels", func(t *testing.T) {
		ss := SkillStore{
			Levels: []byte(`[{"name":"Beginner","level":1},{"name":"Intermediate","level":2}]`),
		}

		levels, _ := ss.unmarshalLevel()

		if assert.Len(t, levels, 2) {
			assert.Equal(t, "Beginner", levels[0].Name)
			assert.Equal(t, 1, levels[0].Level)
			assert.Equal(t, "Intermediate", levels[1].Name)
			assert.Equal(t, 2, levels[1].Level)
		}
	})

	t.Run("unmarshalLevel: should return error", func(t *testing.T) {
		ss := SkillStore{
			Levels: []byte(`[{ bad json`),
		}

		_, err := ss.unmarshalLevel()

		if assert.NotNil(t, err) {
			assert.Equal(t, `invalid character 'b' looking for beginning of object key string`, err.Error())
		}
	})

	t.Run("scan: should scan data from SkillStore to Skill correctly", func(t *testing.T) {
		row := &mockRow{
			data: SkillStore{
				Key:         "go",
				Name:        "Go",
				Description: "description",
				Logo:        "http://logo.com/logo.png",
				Levels:      []byte(`[{"name":"Beginner","level":1},{"name":"Intermediate","level":2}]`),
				Tags:        []string{"tag1"},
			},
		}

		ss := SkillStore{}
		got, _ := ss.scan(row)

		want := Skill{Key: "go", Name: "Go", Description: "description",
			Logo:   "http://logo.com/logo.png",
			Levels: []Level{{Name: "Beginner", Level: 1}, {Name: "Intermediate", Level: 2}},
			Tags:   []string{"tag1"},
		}

		assert.Equal(t, want, got)
	})
}
