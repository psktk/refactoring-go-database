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
		Tags:        []string(s.Tags),
	}
}

func (s SkillStore) unmarshalLevel() ([]Level, error) {
	var levels []Level
	err := json.Unmarshal(s.Levels, &levels)
	return levels, err
}

type rower interface {
	Scan(dest ...any) error
}

func (s *SkillStore) scanRow(row rower) (Skill, error) {
	if err := row.Scan(&s.Key, &s.Name, &s.Description, &s.Logo, &s.Levels, &s.Tags); err != nil {
		return Skill{}, err
	}

	Levels, err := s.unmarshalLevel()
	if err != nil {
		return Skill{}, err
	}

	return s.toSkill(Levels), nil
}
