package skill

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type handler struct {
	storage storage
}

func NewHandler(s storage) handler {
	return handler{storage: s}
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
	}

	c.JSON(http.StatusOK, gin.H{"data": skill})
}

func (h handler) GetSkillByKey(c *gin.Context) {
	h.getSkillByKey(c)
}
