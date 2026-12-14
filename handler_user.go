package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/Ayush5605/rss_agg/internal/auth"
	database "github.com/Ayush5605/rss_agg/internal/database"
	"github.com/google/uuid"
)

func (apiCfg *apiConfig) handlerCreateUser(w http.ResponseWriter, r *http.Request) {
	type parameters struct {
		Name string `json:"name"`
	}

	decoder := json.NewDecoder(r.Body)
	params := parameters{}

	err := decoder.Decode(&params)
	if err != nil {
		respondWithError(w, 400, fmt.Sprintf("Error parsing JSON: %v", err))
		return
	}

	if params.Name == "" {
		respondWithError(w, 400, "Name is required")
		return
	}

	id := uuid.NewString()
	now := time.Now().UTC()

	err = apiCfg.DB.CreateUser(r.Context(), database.CreateUserParams{
		ID:        id,
		CreatedAt: now,
		UpdatedAt: now,
		Name:      params.Name,
	})
	if err != nil {
		respondWithError(w, 500, fmt.Sprintf("Couldn't create user: %v", err))
		return
	}
	user, err := apiCfg.DB.GetUser(r.Context(), id)
	if err != nil {
		respondWithError(w, 500, fmt.Sprintf("Couldnt fetch user %v", err))
	}

	respondWithJSON(w, 201, databaseUserToUser(user))
}

func (apiCfg *apiConfig) handlerGetUser(w http.ResponseWriter, r *http.Request) {

	apiKey, err := auth.GetApiKey(r.Header)
	if err != nil {
		respondWithError(w, 403, fmt.Sprintf("Auth error:%v", err))
		return
	}

	user, err := apiCfg.DB.GetUserByAPIKey(r.Context(), apiKey)

	if err != nil {
		respondWithError(w, 403, fmt.Sprintf("Couldn't get user:%v", err))
		return

	}

	respondWithJSON(w, 200, databaseUserToUser(user))

}
