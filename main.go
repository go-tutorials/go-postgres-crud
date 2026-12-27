package main

import (
    "log"
    "net/http"

    "github.com/gorilla/mux"
)

func main() {
    InitDB()
    defer db.Close()

    r := mux.NewRouter()
    r.HandleFunc("/users", GetAllUsers).Methods(http.MethodGet)
    r.HandleFunc("/users/{id}", GetUserByID).Methods(http.MethodGet)
    r.HandleFunc("/users", CreateUser).Methods(http.MethodPost)
    r.HandleFunc("/users/{id}", UpdateUser).Methods(http.MethodPut)
    r.HandleFunc("/users/{id}", DeleteUser).Methods(http.MethodDelete)

    log.Println("Server running on :8080")
    log.Fatal(http.ListenAndServe(":8080", r))
}
