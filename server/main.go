package main

import (
	"fmt"
	"net/http"

	"github.com/gorilla/mux"
)

func Profile(w http.ResponseWriter, r *http.Request) {

	WriteJSON(w, 200, "profile accessed", nil)
}

func main() {

	InitDB()

	r := mux.NewRouter()

	r.HandleFunc("/register", RegisterUserHandler).Methods("POST")
	r.HandleFunc("/login", LoginUserHandler).Methods("POST")
	r.HandleFunc("/LogoutUserHandler", LogoutUserHandler).Methods("POST")

	protected := r.PathPrefix("/api").Subrouter()
	protected.Use(AuthMiddleware)

	protected.HandleFunc("/profile", Profile).Methods("GET")

	fmt.Println("Server running on port 8080")

	http.ListenAndServe(":8080", r)
}
