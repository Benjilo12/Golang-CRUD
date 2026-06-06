//!config => db => router => run server
//!this connects everything together, it loads the configuration, connects to the database, sets up the router, and starts the server

package main

import (
	"fmt"
	"log"
	"notes-api/internal/config"
	"notes-api/internal/db"
	"notes-api/server"
)

//* main is the entry point of the application, it loads the configuration, connects to the database, sets up the router, and starts the server
func main(){
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Config error")
	}

	client, database, err := db.Connect(cfg)
	if err != nil {
		log.Fatalf("db error")
	}

	defer func() {
		if err := db.Disconnect(client); err != nil {
			log.Printf("Error disconnecting from MongoDB: %v", err)
		}
}()


router := server.NewRouter(database)
addr := fmt.Sprintf(":%s", cfg.Port)

if err := router.Run(addr); err != nil {
	log.Fatalf("Failed to run server: %v", err)
}
}