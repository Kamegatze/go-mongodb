package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

type Document interface {
	bson() bson.M
}

type Version struct {
	Id     string `bson:"_id"`
	Entity []bson.M
}

func (version Version) bson() bson.M {
	return bson.M{"_id": version.Id, "entity": version.Entity}
}

type User struct {
	Id        string
	Version   string
	LastName  string
	FirstName string
	Created   time.Time
	Updated   time.Time
	Deleted   bool
}

func (user User) bson() bson.M {
	return bson.M{"id": user.Id, "version": user.Version, "lastName": user.LastName,
		"firstName": user.FirstName, "created": user.Created, "updated": user.Updated, "deleted": user.Deleted}
}

func main() {
	client, err := mongo.Connect(options.Client().ApplyURI("mongodb://root:example@localhost:27017"))

	if err != nil {
		log.Panic(err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)

	defer func() {
		if err = client.Disconnect(ctx); err != nil {
			log.Panic(err)
		}
	}()

	defer cancel()

	userCollection := client.Database("db").Collection("user")

	id, err := uuid.NewV7()

	if err != nil {
		log.Panic(err)
	}

	user := User{Id: id.String(), Version: "1", LastName: "Romanov", FirstName: "Ivan", Created: time.Now(), Updated: time.Now(), Deleted: false}

	version := Version{Id: id.String(), Entity: []bson.M{user.bson()}}

	result, err := userCollection.InsertOne(ctx, version.bson())

	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Document inserted with Id: %s\n", result.InsertedID)
}
