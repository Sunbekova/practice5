package handlers

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"practice5/internal/models"
	"strconv"
	"strings"
	"time"
)

// GET /books with pagination, filtering, and sorting
func GetBooksHandler(w http.ResponseWriter, r *http.Request, db *sql.DB) {
	start := time.Now()

	// Params
	params := r.URL.Query()
	genre := params.Get("genre")
	sort := params.Get("sort")
	limitStr := params.Get("limit")
	offsetStr := params.Get("offset")

	// Default pagination
	limit := 10
	offset := 0

	if v, err := strconv.Atoi(limitStr); err == nil {
		limit = v
	}
	if v, err := strconv.Atoi(offsetStr); err == nil {
		offset = v
	}

	query := `SELECT id, title, author, genre, price FROM books`
	conditions := []string{}
	args := []interface{}{}
	argID := 1

	if genre != "" {
		conditions = append(conditions, fmt.Sprintf("genre = $%d", argID))
		args = append(args, genre)
		argID++
	}

	if len(conditions) > 0 {
		query += " WHERE " + strings.Join(conditions, " AND ")
	}

	switch sort {
	case "price_asc":
		query += " ORDER BY price ASC"
	case "price_desc":
		query += " ORDER BY price DESC"
	}

	query += fmt.Sprintf(" LIMIT $%d OFFSET $%d", argID, argID+1)
	args = append(args, limit, offset)

	// execute
	rows, err := db.Query(query, args...)
	if err != nil {
		http.Error(w, "Database query error: "+err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	// read Results
	var books []models.Book
	for rows.Next() {
		var b models.Book
		if err := rows.Scan(&b.ID, &b.Title, &b.Author, &b.Genre, &b.Price); err != nil {
			http.Error(w, "Row scan error: "+err.Error(), http.StatusInternalServerError)
			return
		}
		books = append(books, b)
	}

	if err := rows.Err(); err != nil {
		http.Error(w, "Rows error: "+err.Error(), http.StatusInternalServerError)
		return
	}

	duration := time.Since(start)
	w.Header().Set("X-Query-Time", duration.String())
	w.Header().Set("Content-Type", "application/json")

	// send JSON Response
	json.NewEncoder(w).Encode(books)
}
