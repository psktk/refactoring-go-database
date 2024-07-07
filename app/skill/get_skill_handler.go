package skill

import (
	"encoding/json"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/lib/pq"
)

type appContext interface {
	Param(key string) string
	JSON(code int, obj any)
}

func (h handler) getSkillByKey(c appContext) {
	key := c.Param("key")
	row := h.db.QueryRow("SELECT key, name, description, logo, levels, tags FROM skill WHERE key = $1", key)

	var skill Skill
	var levels []byte
	var tags pq.StringArray
	if err := row.Scan(&skill.Key, &skill.Name, &skill.Description, &skill.Logo, &levels, &tags); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if err := json.Unmarshal(levels, &skill.Levels); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	skill.Tags = tags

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
