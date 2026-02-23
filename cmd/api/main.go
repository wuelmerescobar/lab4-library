package main

import (
	"log"
	"net/http"

	"github.com/wuelmerescobar/lab4-library/internal/db"
	"github.com/wuelmerescobar/lab4-library/internal/handlers"
	"github.com/wuelmerescobar/lab4-library/internal/routes"
	"github.com/wuelmerescobar/lab4-library/internal/store"
)

func main() {
	database, err := db.Open()
	if err != nil {
		log.Fatal(err)
	}
	defer database.Close()

	mux := http.NewServeMux()
	routes.SetupRoutes(mux)

	memberHandler := handlers.MemberHandler{
		Store: store.MemberStore{DB: database},
	}
	mux.Handle("/members", memberHandler)
	mux.Handle("/members/", memberHandler)

	log.Println("Server running on :8080")
	log.Fatal(http.ListenAndServe(":8080", mux))
}
