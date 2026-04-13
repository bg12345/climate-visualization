package handlers

import (
	"climate-visualization/database"
	"climate-visualization/models"
	"climate-visualization/utils"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

func GetCurrentData(c *gin.Context) {

	location := strings.ToLower(c.Query("location"))

	if location == "" {
		log.Printf("location is empty")
		c.JSON(http.StatusNotFound, gin.H{"message": "Invalid Location"})
		return
	}

	ctx := c.Request.Context()
	key := fmt.Sprintf("geo:%s", location)


	var location_obj models.LocationData

	if data,err:=database.RedisClient.HGetAll(ctx, key).Result();err != nil || len(data)==0{

		log.Printf("error fetching geolocation data from redis : %v", err)

		if err := database.DB.First(&location_obj, "name = ?", location).Error; err != nil {

			log.Printf("error fetching geolocation data from database : %v", err)

			url := fmt.Sprintf("https://geocoding-api.open-meteo.com/v1/search?name=%s&count=1&language=en&format=json", location)

			var geo_obj utils.GeoCodingResponse

			if err := utils.JSONRequestHandler(url, "GET", nil, nil, &geo_obj); err != nil {
				log.Printf("error fetching geolocation data : %v", err)
				c.JSON(http.StatusBadRequest, gin.H{"message": "Invalid Location"})
				return
			}

			location_obj = geo_obj.ToLocationModel()

			database.DB.Create(&location_obj)

		}

		database.RedisClient.HSet(ctx, key, location_obj)
		database.RedisClient.Expire(ctx,key,10*time.Minute)

	} else {
		database.RedisClient.HGetAll(ctx, key).Scan(&location_obj)
	}

	c.JSON(http.StatusOK, gin.H{"message": "Data Fetched Successfully", "data": location_obj})

}
