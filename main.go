package main

import (
	"github.com/joho/godotenv"
	"github.com/zhulomo/go-blog/config"
	"github.com/zhulomo/go-blog/router"
	"github.com/zhulomo/go-blog/utils"
)

func main() {

	config.InitDB()
	godotenv.Load()
	utils.InitJwt()
	// err := godotenv.Load()
	// if err != nil {
	// 	log.Println(".env not found")
	// }
	r := router.SetRouter()
	r.Run(":8080")
}
