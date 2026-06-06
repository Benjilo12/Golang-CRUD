package notes

import (
	"context"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// Repo => data access layer, it abstracts the database operations and provides a clean interface for the service layer to interact with the database

type Repo struct {
	coll *mongo.Collection
}

//?context is used to manage timeouts and cancellations for database operations, it allows us to set a timeout for the Create operation to prevent it from hanging indefinitely if the database is unresponsive


//* NewRepo creates a new instance of the Repo struct, it takes a MongoDB database instance and returns a Repo with the notes collection initialized
// like Post method in REST API, it creates a new resource (note) in the database, it takes a context and a Note struct as parameters, it sets a timeout for the operation to prevent it from hanging indefinitely if the database is unresponsive, it inserts the note into the database and returns the created note or an error if any occurs during the insertion process
func NewRepo(coll *mongo.Database) *Repo {
	return &Repo{
		coll: coll.Collection("notes"),
	}
}

func (r *Repo) Create(ctx context.Context, note Note)  (Note, error) {

	opCtx, cancel := context.WithTimeout(ctx, 5 *time.Second)

	defer cancel()

	_, err := r.coll.InsertOne(opCtx, note)
	if err != nil {
		return Note{}, fmt.Errorf("failed to insert note: %v", err)
	}
	return note, nil
}



//? List is a method of the Repo struct that retrieves all notes from the database, it takes a context as a parameter to manage timeouts and cancellations for the database operation, it returns a slice of Note and an error if any occurs during the retrieval process
//*like Get method in REST API, it retrieves a list of resources (notes) from the database, it uses an empty filter to retrieve all documents from the notes collection, it returns the list of notes or an error if any occurs during the retrieval process
func (r *Repo) List(ctx context.Context) ([]Note, error) {
	opCtx, cancel := context.WithTimeout(ctx, 5 *time.Second)// prevent freezing if the database is unresponsive

	defer cancel()// defer cancel to ensure that the context is cancelled after the operation is complete, this helps to free up resources and prevent memory leaks


	filter := bson.M{} // empty filter to retrieve all documents


	// Find returns a cursor that allows us to iterate over the results of the query, we check for errors when executing the query and defer the closing of the cursor to ensure that it is properly closed after we are done with it, we then use the All method to decode all the documents into a slice of Note, if there is an error during decoding, we return it, otherwise we return the slice of notes
	cursor, err := r.coll.Find(opCtx, filter)
	if err != nil {
		return nil, fmt.Errorf("failed to find notes: %v", err)
	}
	defer cursor.Close(opCtx)

	var notes []Note
	if err := cursor.All(opCtx, &notes); err != nil {
		return nil, fmt.Errorf("failed to decode notes: %v", err)
	}

	return notes, nil
}


//? GetByID is a method of the Repo struct that retrieves a note by its ID from the database, it takes a context and a primitive.ObjectID as parameters, it returns a Note and an error if any occurs during the retrieval process
//*like Get method in REST API, it retrieves a single resource (note) from the database based on its ID, it creates a filter using the provided ID and uses the FindOne method to retrieve the document that matches the filter, it decodes the result into a Note struct and returns it, if there is an error during the retrieval process, it returns an error
func (r *Repo) GetByID(ctx context.Context, id primitive.ObjectID) (Note, error) {
	// Implementation for retrieving a note by its ID
	opCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	filter := bson.M{"_id": id}
	var note Note
	err := r.coll.FindOne(opCtx, filter).Decode(&note)
	if err != nil {
		return Note{}, fmt.Errorf("failed to find note: %v", err)
	}
	return note, nil
}



//? UpdateByID is a method of the Repo struct that updates a note by its ID in the database, it takes a context, a primitive.ObjectID, and an UpdateNoteRequest struct as parameters, it returns the updated Note and an error if any occurs during the update process
//*like Put method in REST API, it updates an existing resource (note) in the database based on its ID, it creates a filter using the provided ID and an update document using the fields from the UpdateNoteRequest struct, it uses the UpdateOne method to update the document that matches the filter with the update document, if the update is successful, it retrieves the updated note using the GetByID method and returns it, if there is an error during the update process, it returns an error
func (r *Repo) UpdateByID(ctx context.Context, id primitive.ObjectID, req UpdateNoteRequest) (Note, error) {
	// Implementation for updating a note by its ID
	opCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()


	filter := bson.M{"_id": id}

	update := bson.M{
		"$set": bson.M{
			"title": req.Title,
			"content": req.Content,
			"pinned": req.Pinned,
			"updatedAt": time.Now().UTC(),
		},
	}

    after := options.After

		opts := options.FindOneAndUpdateOptions{
			ReturnDocument: &after, 
		}

		var updated Note

	 err := r.coll.FindOneAndUpdate(opCtx, filter, update, &opts).Decode(&updated)
	if err != nil {
		return Note{}, fmt.Errorf("failed to update note: %v", err)
	}

	return updated, nil
}



//? DeleteByID is a method of the Repo struct that deletes a note by its ID from the database, it takes a context and a primitive.ObjectID as parameters, it returns a boolean indicating whether the deletion was successful and an error if any occurs during the deletion process
//*like Delete method in REST API, it deletes a resource (note) from the database based on its ID, it creates a filter using the provided ID and uses the DeleteOne method to delete the document that matches the filter, it returns true if a document was deleted and false if no document was deleted, if there is an error during the deletion process, it returns an error
func (r *Repo) DeleteByID(ctx context.Context, id primitive.ObjectID) (bool,error) {
	opCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	filter := bson.M{"_id": id}
	result, err := r.coll.DeleteOne(opCtx, filter)
	if err != nil {
		return false, fmt.Errorf("failed to delete note: %v", err)
	}
	return result.DeletedCount > 0, nil
}