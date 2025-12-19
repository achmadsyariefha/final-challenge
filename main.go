package main

import (
	"final-challenge/databases"
	"final-challenge/routers"
	"os"
)

func main() {
	var port string = ":8080"
	envPort := os.Getenv("PORT")
	if envPort != "" {
		port = ":" + envPort
	}	
	
	databases.InitDB()
	routers.InitRoute().Run(port)
}