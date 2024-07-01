package main

import "database/sql"

type storage struct {
	db *sql.DB
}

func (st storage) findSkillByKey(key string) (Skill, error) {
	row := st.db.QueryRow("SELECT key, name, description, logo, levels, tags FROM skill WHERE key = $1", key)

	var s SkillStore

	return s.scanRow(row)
}
