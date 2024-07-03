package main

import "database/sql"

type storage struct {
	db *sql.DB
}

func (s storage) findSkillByKey(key string) (Skill, error) {
	row := s.db.QueryRow("SELECT key, name, description, logo, levels, tags FROM skill WHERE key = $1", key)

	return SkillStore{}.scanRow(row)
}
