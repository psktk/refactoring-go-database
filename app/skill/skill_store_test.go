package skill

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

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

		assert.Equal(t, s.Key, "java_script")
		assert.Equal(t, s.Name, "JavaScript")
		assert.Equal(t, s.Description, "description")
		assert.Equal(t, s.Logo, "http://logo.com/logo.png")
		assert.Len(t, s.Levels, 1)
		assert.Len(t, s.Tags, 2)
	})
}
