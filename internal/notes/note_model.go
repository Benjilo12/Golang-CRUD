package notes

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

//? Define struct with both bson and json tags, bson is used for MongoDB and json is used for API responses

type Note struct {
	ID primitive.ObjectID `bson:"_id" json:"id"`

	Title string `bson:"title" json:"title"`

	Content string `bson:"content" json:"content"`

  Pinned bool `bson:"pinned"  json:"pinned"`

	CreatedAt time.Time `bson:"createdAt" json:"createdAt"`

	UpdatedAt time.Time `bson:"updatedAt" json:"updatedAt"`
}



//? CreateNoteRequest is the struct for creating a new note, it can be used to bind the JSON request body when creating a new note
//? It has validation tags to ensure that the required fields are provided in the request
//? The Title and Content fields are required, while the Pinned field is optional
type CreateNoteRequest struct {
	Title string `json:"title" binding:"required"`

	Content string `json:"content" binding:"required"`

	Pinned bool `json:"pinned"`


}


//? UpdateNoteRequest is the struct for updating an existing note, it can be used to bind the JSON request body when updating a note
//? It does not have validation tags because all fields are optional when updating a note, the client can choose to update any combination of the fields
type UpdateNoteRequest struct {
	Title string `json:"title"`
	Content string `json:"content"`
	Pinned bool `json:"pinned"`
}