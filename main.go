package main

import (
	"log"

	"github.com/gin-gonic/gin"

	"whalebone-case-study/api-server/internal/user"
)

func main() {
	cfg, err := LoadConfig()
	if err != nil {
		log.Fatal(err)
	}

	db, err := OpenDB(cfg)
	if err != nil {
		log.Fatal(err)
	}

	users := user.NewController(user.NewRepository(db))

	r := gin.Default()
	r.POST("/save", users.Save)
	r.GET("/:id", users.Get)

	if err := r.Run(cfg.HTTPAddr); err != nil {
		log.Fatal(err)
	}
}
