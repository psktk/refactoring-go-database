package skill

import (
	"net/http"

	"gitlab.com/passakorn.t1/refactoring-go-database/app"

	"github.com/gin-gonic/gin"
)

type handler struct {
	storage storage
}

func NewHandler(st storage) handler {
	return handler{storage: st}
}

func (h handler) getSkillByKey(c app.Context) {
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
