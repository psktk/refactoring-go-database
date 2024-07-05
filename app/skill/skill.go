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

type handler struct {
	storage storage
}

type appContext interface {
	Param(key string) string
	JSON(code int, obj any)
}

func NewHandler(s storage) handler {
	return handler{storage: s}
}

func (h handler) getSkillByKey(c appContext) {
	key := c.Param("key")

	skill, err := h.storage.findSkillByKey(key)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
	}

	c.JSON(http.StatusOK, gin.H{"data": skill})
}

func (h handler) GetSkillByKey(c *gin.Context) {
	h.getSkillByKey(c)
}
