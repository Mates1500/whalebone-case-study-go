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

	router := gin.Default()
	router.POST("/save", users.Save)
	router.GET("/:id", users.Get)

	if err := router.Run(cfg.HTTPAddr); err != nil {
		log.Fatal(err)
	}
}
