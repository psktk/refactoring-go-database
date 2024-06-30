package main

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/lib/pq"
)

type handler struct {
	storage storage
}

type appContext interface {
	Param(key string) string
	JSON(code int, obj any)
}

func (h handler) getSkillByKey(c appContext) {
	key := c.Param("key")

	skill, err := h.storage.findSkillByKey(key)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": skill})
}

func (h handler) GetSkillByKey(c *gin.Context) {
	h.getSkillByKey(c)
}

func main() {
	r := gin.Default()
	r.Use(gin.Logger())
	r.Use(gin.Recovery())

	uri := os.Getenv("POSTGRES_URI")
	db, err := sql.Open("postgres", uri)
	if err != nil {
		panic(err)
	}
	defer db.Close()

	st := storage{db: db}
	h := handler{storage: st}

	r.GET("/skills/:key", h.GetSkillByKey)

	r.GET("/skills", func(c *gin.Context) {
		rows, err := db.Query("SELECT key, name, description, logo, levels, tags FROM skill")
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
	})

	r.POST("/skills", func(c *gin.Context) {
		var skill Skill
		if err := c.ShouldBindJSON(&skill); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		stmt, err := db.Prepare("INSERT INTO skills (key, name, description, logo, levels, tags) VALUES ($1, $2, $3, $4, $5, $6)")
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		levels, err := json.Marshal(skill.Levels)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		tags := pq.StringArray(skill.Tags)
		_, err = stmt.Exec(skill.Key, skill.Name, skill.Description, skill.Logo, levels, tags)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, gin.H{"data": skill})
	})
	r.Run(":8080")
}
