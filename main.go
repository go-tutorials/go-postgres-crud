package main

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/gorilla/mux"
	_ "github.com/lib/pq"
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

var db *sql.DB

func InitDB() {
	connStr := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		env("DB_HOST", "localhost"),
		env("DB_PORT", "5432"),
		env("DB_USER", "postgres"),
		env("DB_PASSWORD", "abcd1234"),
		env("DB_NAME", "masterdata"),
		env("DB_SSLMODE", "disable"),
	)

	var err error
	db, err = sql.Open("postgres", connStr)
	if err != nil {
		log.Fatal("open database: ", err)
	}

	if err = db.Ping(); err != nil {
		log.Fatal("ping database: ", err)
	}

	log.Println("Connected to PostgreSQL")
}

func env(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

type User struct {
	ID          string    `json:"id"`
	Username    string    `json:"username"`
	Email       string    `json:"email"`
	Phone       string    `json:"phone"`
	DateOfBirth time.Time `json:"dateOfBirth"`
}

func GetAllUsers(w http.ResponseWriter, r *http.Request) {
	rows, err := db.Query(`
        SELECT id, username, email, phone, date_of_birth
        FROM users
        ORDER BY id
    `)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	defer rows.Close()

	users := make([]User, 0)
	for rows.Next() {
		var user User
		if err := rows.Scan(&user.ID, &user.Username, &user.Email, &user.Phone, &user.DateOfBirth); err != nil {
			writeError(w, http.StatusInternalServerError, err)
			return
		}
		users = append(users, user)
	}
	if err := rows.Err(); err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, users)
}

func GetUserByID(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(w, r)
	if !ok {
		return
	}

	var user User
	err := db.QueryRow(`
        SELECT id, username, email, phone, date_of_birth
        FROM users WHERE id = $1
    `, id).Scan(&user.ID, &user.Username, &user.Email, &user.Phone, &user.DateOfBirth)

	if errors.Is(err, sql.ErrNoRows) {
		http.Error(w, "user not found", http.StatusNotFound)
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, user)
}

func CreateUser(w http.ResponseWriter, r *http.Request) {
	var user User
	if err := decodeUser(r, &user); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	err := db.QueryRow(`
        INSERT INTO users (username, email, phone, date_of_birth)
        VALUES ($1, $2, $3, $4)
        RETURNING id
    `, user.Username, user.Email, user.Phone, user.DateOfBirth).Scan(&user.ID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusCreated, user)
}

func UpdateUser(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(w, r)
	if !ok {
		return
	}

	var user User
	if err := decodeUser(r, &user); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	result, err := db.Exec(`
        UPDATE users
        SET username = $1, email = $2, phone = $3, date_of_birth = $4
        WHERE id = $5
    `, user.Username, user.Email, user.Phone, user.DateOfBirth, id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}

	affected, err := result.RowsAffected()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	if affected == 0 {
		http.Error(w, "user not found", http.StatusNotFound)
		return
	}

	user.ID = id
	writeJSON(w, http.StatusOK, user)
}

func DeleteUser(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(w, r)
	if !ok {
		return
	}

	result, err := db.Exec("DELETE FROM users WHERE id = $1", id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}

	affected, err := result.RowsAffected()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	if affected == 0 {
		http.Error(w, "user not found", http.StatusNotFound)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func parseID(w http.ResponseWriter, r *http.Request) (string, bool) {
	id := mux.Vars(r)["id"]
	if id == "" {
		writeError(w, http.StatusBadRequest, errors.New("invalid user id"))
		return "", false
	}
	return id, true
}

func decodeUser(r *http.Request, user *User) error {
	defer r.Body.Close()
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(user); err != nil {
		return err
	}
	return nil
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func writeError(w http.ResponseWriter, status int, err error) {
	http.Error(w, err.Error(), status)
}
