package main

import (
	"fmt"
	"log"
	"net/http"

	"practice5/internal/db"
	"practice5/internal/handlers"
)

func main() {
	//Initialize database connection
	db := db.InitDB()
	defer db.Close()

	//Setup HTTP routes
	http.HandleFunc("/books", func(w http.ResponseWriter, r *http.Request) {
		handlers.GetBooksHandler(w, r, db)
	})

	//Start server
	fmt.Println("Server running on :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
