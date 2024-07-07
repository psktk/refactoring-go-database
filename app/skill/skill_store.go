package skill

import (
	"encoding/json"

	"github.com/lib/pq"
)

type SkillStore struct {
	Key         string
	Name        string
	Description string
	Logo        string
	Levels      []byte
	Tags        pq.StringArray
}

func (s SkillStore) toSkill(levels []Level) Skill {
	return Skill{
		Key:         s.Key,
		Name:        s.Name,
		Description: s.Description,
		Logo:        s.Logo,
		Levels:      levels,
		Tags:        s.Tags,
	}
}

func unmarshalLevel(s SkillStore) ([]Level, error) {
	var Levels []Level
	if err := json.Unmarshal(s.Levels, &Levels); err != nil {
		return []Level{}, err
	}
	return Levels, nil
}
