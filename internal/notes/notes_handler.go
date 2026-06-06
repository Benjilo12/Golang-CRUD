package notes

import (
	"time"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

//? Handler is the struct that will handle the HTTP requests for the notes API, it has a reference to the Repo which will be used to interact with the database

type Handler struct {
	repo *Repo
}

func NewHandler(repo *Repo) *Handler {
	return &Handler{
		repo: repo,
	}
}

//shouldBindJSON => binds the JSON request body to the createNoteRequest struct, it validates the request body based on the binding tags defined in the struct, if the validation fails, it returns an error and we respond with a 400 Bad Request status code and an error message


//? CreateNote is the handler function for creating a new note, it takes the JSON request body, validates it, creates a new Note struct, and calls the Repo's Create method to insert it into the database, if the creation is successful, it responds with the created note, otherwise it responds with an error message and a 500 Internal Server Error status code
//?like Post method in REST API, it creates a new resource (note) in the database
//*the handler func talks the repo and the repo talks to the database
func (h *Handler) CreateNote(c *gin.Context) {
	
	var req CreateNoteRequest

	// Bind the JSON request body to the CreateNoteRequest struct, if there is an error during binding (e.g., invalid JSON or missing required fields), respond with a 400 Bad Request status code and an error message
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"error": "Invalid request"})
		return
	}

	now := time.Now()

	//
	note := Note{
		ID: primitive.NewObjectID(),
		Title: req.Title,
		Content: req.Content,
		Pinned: req.Pinned,
		CreatedAt: now,
		UpdatedAt: now,
	}

	created, err := h.repo.Create(c.Request.Context(), note)
	if err != nil {
		c.JSON(500, gin.H{"error": "Failed to create note"})
		return
	}
	c.JSON(201, created)
}


//? ListNotes is the handler function for listing all notes, it calls the Repo's List method to retrieve all notes from the database, if the retrieval is successful, it responds with the list of notes, otherwise it responds with an error message and a 500 Internal Server Error status code
//* like Get method in REST API, it retrieves a list of resources (notes) from the database
func (h *Handler) ListNotes(c *gin.Context) {
	// Implementation for listing all notes
	notes, err := h.repo.List(c.Request.Context())
	if err != nil {
		c.JSON(500, gin.H{"error": "Failed to list notes"})
		return
	}
	c.JSON(200, notes)
}


//? GetNoteByID is the handler function for retrieving a note by its ID, it takes the note ID from the URL parameter, converts it to a MongoDB ObjectID, and calls the Repo's GetByID method to retrieve the note from the database, if the retrieval is successful, it responds with the note, otherwise it responds with an error message and a 500 Internal Server Error status code
func (h *Handler) GetNoteByID(c *gin.Context) { 
	// Implementation for retrieving a note by its ID
	idStr := c.Param("id")


	// Convert the string ID to a MongoDB ObjectID
	objID, err := primitive.ObjectIDFromHex(idStr)
	if err != nil {
		c.JSON(400, gin.H{"error": "Invalid note ID"})
		return
	}

	// Call the Repo's GetByID method to retrieve the note from the database
	note, err := h.repo.GetByID(c.Request.Context(), objID)
	if err != nil {
		c.JSON(500, gin.H{"error": "Failed to get note"})
		return
	}
	c.JSON(200, note)
}


//? UpdateNoteByID is the handler function for updating a note by its ID, it takes the note ID from the URL parameter, converts it to a MongoDB ObjectID, binds the JSON request body to an UpdateNoteRequest struct, and calls the Repo's UpdateByID method to update the note in the database, if the update is successful, it responds with the updated note, otherwise it responds with an error message and a 500 Internal Server Error status code
//* like Put method in REST API, it updates an existing resource (note) in the database based on its ID
func (h *Handler) UpdateNoteByID(c *gin.Context) {
	// Implementation for updating a note by its ID
	idStr := c.Param("id")

	// Convert the string ID to a MongoDB ObjectID
	objID, err := primitive.ObjectIDFromHex(idStr)
	if err != nil {
		c.JSON(400, gin.H{"error": "Invalid note ID"})
		return
	}

	var req UpdateNoteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"error": "Invalid request"})
		return
	}

	updated, err := h.repo.UpdateByID(c.Request.Context(), objID, req)
	if err != nil {
		c.JSON(500, gin.H{"error": "Failed to update note"})
		return
	}
	c.JSON(200, updated)
}



//? DeleteNoteByID is the handler function for deleting a note by its ID, it takes the note ID from the URL parameter, converts it to a MongoDB ObjectID, and calls the Repo's DeleteByID method to delete the note from the database, if the deletion is successful, it responds with a success message, otherwise it responds with an error message and a 500 Internal Server Error status code
//* like Delete method in REST API, it deletes an existing resource (note) from the database based on its ID
func (h *Handler) DeleteNoteByID(c *gin.Context) {
	// Implementation for deleting a note by its ID
	idStr := c.Param("id")

	// Convert the string ID to a MongoDB ObjectID
	objID, err := primitive.ObjectIDFromHex(idStr)
	if err != nil {
		c.JSON(400, gin.H{"error": "Invalid note ID"})
		return
	}

	// Call the Repo's DeleteByID method to delete the note from the database
	deleted, err := h.repo.DeleteByID(c.Request.Context(), objID)
	if err != nil {
		c.JSON(500, gin.H{"error": "Failed to delete note"})
		return
	}
	if !deleted {
		c.JSON(404, gin.H{"error": "Note not found"})
		return
	}
	c.JSON(200, gin.H{"message": "Note deleted successfully"})
}