package skill

import (
	"database/sql"
	"encoding/json"
	"net/http"

	"gitlab.com/passakorn.t1/refactoring-go-database/app"

	"github.com/gin-gonic/gin"
	"github.com/lib/pq"
)

func findSkillByKey(db *sql.DB, key string) (Skill, error) {
	row := db.QueryRow("SELECT key, name, description, logo, levels, tags FROM skill WHERE key = $1", key)

	var Key string
	var Name string
	var Description string
	var Logo string
	var levels []byte
	var tags pq.StringArray
	if err := row.Scan(&Key, &Name, &Description, &Logo, &levels, &tags); err != nil {
		return Skill{}, err
	}

	var Levels []Level
	if err := json.Unmarshal(levels, &Levels); err != nil {
		return Skill{}, err
	}

	skill := Skill{
		Key:         Key,
		Name:        Name,
		Description: Description,
		Logo:        Logo,
		Levels:      Levels,
		Tags:        tags,
	}

	return skill, nil
}

func (h handler) getSkillByKey(c app.Context) {
	key := c.Param("key")

	skill, err := findSkillByKey(h.db, key)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
	}

	c.JSON(http.StatusOK, gin.H{"data": skill})
}

func (h handler) GetSkillByKey(c *gin.Context) {
	h.getSkillByKey(c)
}

func (h handler) GetSkills(c *gin.Context) {
	rows, err := h.db.Query("SELECT key, name, description, logo, levels, tags FROM skill")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()

	skills := []Skill{}
	for rows.Next() {
		var skill Skill
		var levels []byte
		var tags pq.StringArray
		if err := rows.Scan(&skill.Key, &skill.Name, &skill.Description, &skill.Logo, &levels, &tags); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		if err := json.Unmarshal(levels, &skill.Levels); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		skill.Tags = tags
		skills = append(skills, skill)
	}

	c.JSON(http.StatusOK, gin.H{"data": skills})
}
