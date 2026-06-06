package server

import (
	"net/http"
	"notes-api/internal/notes"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/mongo"
)

//? NewRouter is a function that creates a new gin.Engine, it sets up the routes for the server, in this case, it defines a health check endpoint at the path "/health" that responds with a JSON object indicating that the server is healthy, it also registers the routes for the notes API by calling the RegisterRoutes function from the notes package, it takes a mongo.Database as a parameter which is passed to the RegisterRoutes function to set up the database connection for the notes API
func NewRouter(database *mongo.Database) *gin.Engine {
	r := gin.Default()

	// Health check endpoint to verify that the server is running and responsive
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"ok":  true,
			"status": "healthy"})
	})

	notes.RegisterRoutes(r, database)
	return r
}