package main

import (
	"climate-visualization/config"
	"climate-visualization/database"
	"climate-visualization/routes"
	"fmt"
	"github.com/gin-gonic/gin"
)

func main() {

	config.InitConfig()

	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=%s",
		config.Instance.DB_Host,
		config.Instance.DB_User,
		config.Instance.DB_Password,
		config.Instance.DB_Name,
		config.Instance.DB_Port,
		config.Instance.DB_SSLMode,
	)

	database.InitDB(dsn)
	database.InitRedis(
		config.Instance.RedisAddr,
		config.Instance.RedisPassword,
		config.Instance.RedisDB,
	)

	r := gin.New()
	r.Use(gin.Recovery())
	routes.SetupRoutes(r)

	if err := r.Run(":8080"); err != nil {
		panic(err)
	}

}
