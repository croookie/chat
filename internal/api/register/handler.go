package register

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/croookie/chatapp/internal/auth"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"
)

func NewHandler(pool *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req RegisterRequest
		err := json.NewDecoder(r.Body).Decode(&req)
		if err != nil {
			fmt.Printf("failed to decode register request body: %v\n", err)
			return
		}
		if req.Username == "" || req.Password == "" {
			fmt.Println("empty username or password fields")
			return
		}

		var exists bool
		err = pool.QueryRow(
			context.Background(),
			`SELECT EXISTS(
				SELECT 1 FROM chatapp.users 
				WHERE username = $1
			)`,
			req.Username,
		).Scan(&exists)
		if err != nil {
			fmt.Printf("error checking username existence: %v\n", err)
			return
		}
		if exists {
			fmt.Println("username already exists")
			return
		}

		hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
		if err != nil {
			fmt.Printf("error hashing password: %v\n", err)
			return
		}

		var userID string
		err = pool.QueryRow(
			context.Background(),
			`INSERT INTO chatapp.users (username, password_hash)
			VALUES ($1, $2)
			RETURNING id`,
			req.Username,
			hash,
		).Scan(&userID)
		if err != nil {
			fmt.Printf("error inserting new user: %v\n", err)
			return
		}

		signed, err := auth.GenerateToken(userID)
		if err != nil {
			fmt.Println(err)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		err = json.NewEncoder(w).Encode(RegisterResponse{Token: signed})
		if err != nil {
			fmt.Println(err)
		}
	}
}
