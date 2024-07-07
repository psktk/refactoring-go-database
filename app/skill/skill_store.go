package skill

import "github.com/lib/pq"

type SkillStore struct {
	Key         string
	Name        string
	Description string
	Logo        string
	Levels      []byte
	Tags        pq.StringArray
}
