package notes

import (
	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/mongo"
)

//? RegisterRoutes is a function that registers the routes for the notes API, it takes a gin.Engine and a mongo.Database as parameters, it creates a new Repo and Handler, and then defines the routes for the notes API, in this case, it defines a POST route for creating a new note at the path "/notes/"
func RegisterRoutes(r *gin.Engine, db *mongo.Database) {
	//create a repo and handler once at startup
	repo := NewRepo(db)
	h := NewHandler(repo)

	//Route group for notes API
	notesGroup := r.Group("/notes")
	{
		notesGroup.POST("/", h.CreateNote)
		notesGroup.GET("/", h.ListNotes)
		notesGroup.GET("/:id", h.GetNoteByID)
		notesGroup.PUT("/:id", h.UpdateNoteByID)
		notesGroup.DELETE("/:id", h.DeleteNoteByID)
	}
}