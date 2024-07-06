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

		assert.Equal(t, "java_script", s.Key)
		assert.Equal(t, "JavaScript", s.Name)
		assert.Equal(t, "description", s.Description)
		assert.Equal(t, "http://logo.com/logo.png", s.Logo)
		assert.Equal(t, levels, s.Levels)
		assert.Equal(t, []string{"tag1", "tag2"}, s.Tags)
	})
}
