package main

import (
    "context"
    "encoding/json"
    "fmt"
    "log"
    "net/http"
    "time"

    "github.com/rs/cors"
    "go.mongodb.org/mongo-driver/bson"
    "go.mongodb.org/mongo-driver/bson/primitive"
    "go.mongodb.org/mongo-driver/mongo"
    "go.mongodb.org/mongo-driver/mongo/options"
)

type Item struct {
    ID    primitive.ObjectID `bson:"_id,omitempty" json:"id"`
    Name  string             `bson:"name" json:"name"`
    Price float64            `bson:"price" json:"price"`
}

var collection *mongo.Collection

func connectDB() {
    client, err := mongo.NewClient(options.Client().ApplyURI("mongodb://localhost:27017"))
    if err != nil {
        log.Fatal(err)
    }
    ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
    defer cancel()

    err = client.Connect(ctx)
    if err != nil {
        log.Fatal(err)
    }

    collection = client.Database("testdb").Collection("items")
    fmt.Println("Connected to MongoDB")
}

// CREATE
func createItem(w http.ResponseWriter, r *http.Request) {
    var item Item
    json.NewDecoder(r.Body).Decode(&item)
    res, err := collection.InsertOne(context.Background(), item)
    if err != nil {
        http.Error(w, err.Error(), http.StatusInternalServerError)
        return
    }
    json.NewEncoder(w).Encode(res)
}

// READ
func getItems(w http.ResponseWriter, r *http.Request) {
    cursor, err := collection.Find(context.Background(), bson.M{})
    if err != nil {
        http.Error(w, err.Error(), http.StatusInternalServerError)
        return
    }
    defer cursor.Close(context.Background())

    var items []Item
    for cursor.Next(context.Background()) {
        var itemss Item
        cursor.Decode(&itemss)
        items = append(items, itemss)
    }
    json.NewEncoder(w).Encode(items)
}

// UPDATE
func updateItem(w http.ResponseWriter, r *http.Request) {
    var data struct {
        ID    string  `json:"id"`
        Name  string  `json:"name"`
        Price float64 `json:"price"`
    }
    json.NewDecoder(r.Body).Decode(&data)

    objID, _ := primitive.ObjectIDFromHex(data.ID)
    filter := bson.M{"_id": objID}
    update := bson.M{"$set": bson.M{"name": data.Name, "price": data.Price}}

    _, err := collection.UpdateOne(context.Background(), filter, update)
    if err != nil {
        http.Error(w, err.Error(), http.StatusInternalServerError)
        return
    }
    json.NewEncoder(w).Encode(map[string]string{"message": "Item updated"})
}

// DELETE
func deleteItem(w http.ResponseWriter, r *http.Request) {
    var data struct {
        ID string `json:"id"`
    }
    json.NewDecoder(r.Body).Decode(&data)

    objID, _ := primitive.ObjectIDFromHex(data.ID)
    _, err := collection.DeleteOne(context.Background(), bson.M{"_id": objID})
    if err != nil {
        http.Error(w, err.Error(), http.StatusInternalServerError)
        return
    }
    json.NewEncoder(w).Encode(map[string]string{"message": "Item deleted"})
}

func main() {
    connectDB()

    mux := http.NewServeMux()
    mux.HandleFunc("/api/items", func(w http.ResponseWriter, r *http.Request) {
        if r.Method == http.MethodPost {
            createItem(w, r)
        } else if r.Method == http.MethodGet {
            getItems(w, r)
        }
    })

    mux.HandleFunc("/api/items/update", func(w http.ResponseWriter, r *http.Request) {
        if r.Method == http.MethodPut {
            updateItem(w, r)
        }
    })

    mux.HandleFunc("/api/items/delete", func(w http.ResponseWriter, r *http.Request) {
        if r.Method == http.MethodDelete {
            deleteItem(w, r)
        }
    })

    handler := cors.Default().Handler(mux)
    fmt.Println("Server running at http://localhost:8080")
    log.Fatal(http.ListenAndServe(":8080", handler))
}
