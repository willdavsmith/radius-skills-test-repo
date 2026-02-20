package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/gorilla/mux"
	_ "github.com/lib/pq"
	"github.com/redis/go-redis/v9"
)

type Todo struct {
	ID        int       `json:"id"`
	Title     string    `json:"title"`
	Completed bool      `json:"completed"`
	CreatedAt time.Time `json:"created_at"`
}

var (
	db  *sql.DB
	rdb *redis.Client
	ctx = context.Background()
)

func main() {
	initDB()
	initRedis()

	r := mux.NewRouter()
	r.HandleFunc("/api/todos", listTodos).Methods("GET")
	r.HandleFunc("/api/todos", createTodo).Methods("POST")
	r.HandleFunc("/api/todos/{id}", updateTodo).Methods("PUT")
	r.HandleFunc("/api/todos/{id}", deleteTodo).Methods("DELETE")
	r.HandleFunc("/healthz", healthz).Methods("GET")
	r.HandleFunc("/readyz", readyz).Methods("GET")

	port := getEnv("PORT", "8080")
	log.Printf("Backend listening on :%s", port)
	log.Fatal(http.ListenAndServe(":"+port, r))
}

func initDB() {
	host := getConnProp("POSTGRES", "HOST", "localhost")
	port := getConnProp("POSTGRES", "PORT", "5432")
	user := getConnProp("POSTGRES", "USERNAME", "postgres")
	pass := getConnProp("POSTGRES", "PASSWORD", "postgres")
	dbname := getConnProp("POSTGRES", "DATABASE", "todos")

	connStr := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		host, port, user, pass, dbname)

	var err error
	db, err = sql.Open("postgres", connStr)
	if err != nil {
		log.Fatalf("Failed to connect to PostgreSQL: %v", err)
	}

	if err = db.Ping(); err != nil {
		log.Fatalf("Failed to ping PostgreSQL: %v", err)
	}

	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS todos (
			id SERIAL PRIMARY KEY,
			title TEXT NOT NULL,
			completed BOOLEAN DEFAULT FALSE,
			created_at TIMESTAMPTZ DEFAULT NOW()
		)
	`)
	if err != nil {
		log.Fatalf("Failed to create table: %v", err)
	}
	log.Println("Connected to PostgreSQL")
}

func initRedis() {
	host := getConnProp("REDIS", "HOST", "localhost")
	port := getConnProp("REDIS", "PORT", "6379")
	pass := getConnProp("REDIS", "PASSWORD", "")

	rdb = redis.NewClient(&redis.Options{
		Addr:     fmt.Sprintf("%s:%s", host, port),
		Password: pass,
	})

	if err := rdb.Ping(ctx).Err(); err != nil {
		log.Printf("Warning: Redis unavailable, caching disabled: %v", err)
		rdb = nil
	} else {
		log.Println("Connected to Redis")
	}
}

func invalidateCache() {
	if rdb != nil {
		rdb.Del(ctx, "todos:all")
	}
}

func listTodos(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	// Try cache first
	if rdb != nil {
		cached, err := rdb.Get(ctx, "todos:all").Result()
		if err == nil {
			w.Write([]byte(cached))
			return
		}
	}

	rows, err := db.Query("SELECT id, title, completed, created_at FROM todos ORDER BY created_at DESC")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	todos := []Todo{}
	for rows.Next() {
		var t Todo
		if err := rows.Scan(&t.ID, &t.Title, &t.Completed, &t.CreatedAt); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		todos = append(todos, t)
	}

	data, _ := json.Marshal(todos)
	if rdb != nil {
		rdb.Set(ctx, "todos:all", data, 30*time.Second)
	}
	w.Write(data)
}

func createTodo(w http.ResponseWriter, r *http.Request) {
	var t Todo
	if err := json.NewDecoder(r.Body).Decode(&t); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	err := db.QueryRow(
		"INSERT INTO todos (title) VALUES ($1) RETURNING id, title, completed, created_at",
		t.Title,
	).Scan(&t.ID, &t.Title, &t.Completed, &t.CreatedAt)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	invalidateCache()
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(t)
}

func updateTodo(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	var t Todo
	if err := json.NewDecoder(r.Body).Decode(&t); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	err := db.QueryRow(
		"UPDATE todos SET title=$1, completed=$2 WHERE id=$3 RETURNING id, title, completed, created_at",
		t.Title, t.Completed, id,
	).Scan(&t.ID, &t.Title, &t.Completed, &t.CreatedAt)
	if err != nil {
		http.Error(w, "Todo not found", http.StatusNotFound)
		return
	}

	invalidateCache()
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(t)
}

func deleteTodo(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	result, err := db.Exec("DELETE FROM todos WHERE id=$1", id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if n, _ := result.RowsAffected(); n == 0 {
		http.Error(w, "Todo not found", http.StatusNotFound)
		return
	}

	invalidateCache()
	w.WriteHeader(http.StatusNoContent)
}

func healthz(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("ok"))
}

func readyz(w http.ResponseWriter, r *http.Request) {
	if err := db.Ping(); err != nil {
		http.Error(w, "not ready", http.StatusServiceUnavailable)
		return
	}
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("ok"))
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

// getConnProp reads a connection property, checking individual env vars first,
// then falling back to parsing the CONNECTION_<name>_PROPERTIES JSON blob
// (injected by Radius.Compute/containers recipes).
func getConnProp(connName, prop, fallback string) string {
	// Try individual env var first (e.g. CONNECTION_POSTGRES_HOST)
	if v := os.Getenv(fmt.Sprintf("CONNECTION_%s_%s", connName, prop)); v != "" {
		return v
	}
	// Fall back to parsing the PROPERTIES JSON
	propsJSON := os.Getenv(fmt.Sprintf("CONNECTION_%s_PROPERTIES", connName))
	if propsJSON != "" {
		var props map[string]interface{}
		if err := json.Unmarshal([]byte(propsJSON), &props); err == nil {
			key := strings.ToLower(prop)
			if v, ok := props[key]; ok {
				switch val := v.(type) {
				case string:
					return val
				case float64:
					return strconv.Itoa(int(val))
				}
			}
		}
	}
	return fallback
}
