package main

import (
	"api_go/database"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
)

type Instance struct {
	Id       string `json:"id"`
	ServerId string `json:"server_id"`
	Name     string `json:"name"`
	Token    string `json:"token"`
}

func healthHandler(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status": "healthy",
	})
}

func listInstancesHandler(c *gin.Context) {
	log.Default().Println("📋 Listing instances...")
	rows, err := database.DB.Query("SELECT id, server_id, name, token FROM public.instances LIMIT 15")

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
	}

	defer rows.Close()

	instances := []Instance{}

	for rows.Next() {
		var i Instance
		if err := rows.Scan(&i.Id, &i.ServerId, &i.Name, &i.Token); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		instances = append(instances, i)
	}

	c.JSON(http.StatusOK, instances)
}

func main() {
	router := gin.Default()

	gin.SetMode(gin.ReleaseMode)

	if err := database.Connect(); err != nil {
		panic(err)
	}

	router.GET("/health", healthHandler)

	router.GET("/list/instances", listInstancesHandler)

	log.Printf("Servidor iniciado na porta 8080")
	if err := router.Run(":8080"); err != nil {
		log.Fatal(err)
	}
}
