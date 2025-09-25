package main

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/gorilla/mux"
)

type User struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

var users []User
var nextID = 1

func main() {
	r := mux.NewRouter()

	r.HandleFunc("/users", getUser).Methods("GET")
	r.HandleFunc("/users/{id}", getUser).Methods("GET")
	r.HandleFunc("/users", createUser).Methods("POST")
	r.HandleFunc("/users/{id}", updateUser).Methods("PUT")
	r.HandleFunc("/users/{id}", deleteUser).Methods("DELETE")

	log.Println("Server http://localhost:8080 unvaninda isleyir...")
	log.Fatal(http.ListenAndServe(":8080", r))

}

func getUser(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(users)
}

func createUser(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	var newUser User

	err := json.NewEncoder(r.Body).Decode(&newUser)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	newUser.ID = nextID
	nextID++
	users = append(users, newUser)

	w.WriteHeader(http.StatusCreated)
	response := map[string]string{
		"message": "Istifadeci ugurla yaradildi",
		"status":  "success",
	}
	json.NewEncoder(w).Encode(response)
}

func getUser(w http.ResponseWriter, r http.Request) {
	w.Header().Set("Content-Type", "application/json")

	params := mux.Vars(&r)
	id := params

	for _, user := range users {
		if user.ID == id {
			publicUser := PublicUser{
				Name:  user.Name,
				Email: user.Email,
			}
			json.NewEncoder(w).Encode(publicUser)
			return
		}
	}
	w.WriteHeader(http.StatusNotFound)
	json.NewEncoder(w).Encode(map[string]string{"error": "Istifadeci tapilmadi"})
}

func updateUser(w http.ResponseWriter, r http.Request) {
	w.Header().Set("Content-Type", "application/json")

	params := mux.Vars(&r)
	id := params["id"]

	var updatedUser User
	err := json.NewDecoder(r.Body).Decode(&updatedUser)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	for i, user := range users {
		if user.ID == id {
			users[i].Name = updatedUser.Name
			users[i].Email = updatedUser.Email

			json.NewEncoder(w).Encode(map[string]string{
				"message": "Istifadeci melumatlari yenilendi",
				"status":  "success",
			})
		}
	}
	w.WriteHeader(http.StatusNotFound)
	json.NewEncoder(w).Encode(map[string]string{"error": "Istifadeci tapilmadi"})
}
