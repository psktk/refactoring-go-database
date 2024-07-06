package main

import (
	"database/sql"
	"os"

	"gitlab.com/passakorn.t1/refactoring-go-database/app/skill"

	"github.com/gin-gonic/gin"
)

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

	s := skill.NewStorage(db)
	h := skill.NewHandler(s)

	r.GET("/skills/:key", h.GetSkillByKey)

	r.GET("/skills", h.GetSkills)

	r.POST("/skills", h.CreateSkill)

	r.Run(":8080")
}
