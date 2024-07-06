package skill

import (
	"database/sql"
	"encoding/json"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/lib/pq"
)

type Level struct {
	Key          string   `json:"key"`
	Name         string   `json:"name"`
	Brief        string   `json:"brief"`
	Descriptions []string `json:"descriptions"`
	Level        int      `json:"level"`
}

type Skill struct {
	Key         string   `json:"key"`
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Logo        string   `json:"logo"`
	Levels      []Level  `json:"levels"`
	Tags        []string `json:"tags"`
}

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

func (s SkillStore) unmarshalLevel() (levels []Level, err error) {
	err = json.Unmarshal(s.Levels, &levels)
	return
}

type rower interface {
	Scan(dest ...any) error
}

func (s SkillStore) scan(row rower) (Skill, error) {
	if err := row.Scan(&s.Key, &s.Name, &s.Description, &s.Logo, &s.Levels, &s.Tags); err != nil {
		return Skill{}, err
	}

	levels, err := s.unmarshalLevel()
	if err != nil {
		return Skill{}, err
	}

	return s.toSkill(levels), nil
}

type storage struct {
	db *sql.DB
}

func NewStorage(db *sql.DB) storage {
	return storage{db: db}
}

func (s storage) findSkillByKey(key string) (Skill, error) {
	row := s.db.QueryRow("SELECT key, name, description, logo, levels, tags FROM skill WHERE key = $1", key)
	return SkillStore{}.scan(row)
}

type appContext interface {
	Param(key string) string
	JSON(code int, obj any)
}

type handler struct {
	db      *sql.DB // for compatibility reason
	storage storage
}

func NewHandler(s storage) handler {
	return handler{db: s.db, storage: s}
}

func (h handler) GetSkillByKey(c *gin.Context) {
	h.getSkillByKey(c)
}

func (h handler) getSkillByKey(c appContext) {
	key := c.Param("key")

	skill, err := h.storage.findSkillByKey(key)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
	}

	c.JSON(http.StatusOK, gin.H{"data": skill})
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

func (h handler) CreateSkill(c *gin.Context) {
	var skill Skill
	if err := c.ShouldBindJSON(&skill); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	stmt, err := h.db.Prepare("INSERT INTO skills (key, name, description, logo, levels, tags) VALUES ($1, $2, $3, $4, $5, $6)")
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
}
