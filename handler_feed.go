package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	database "github.com/Ayush5605/rss_agg/internal/database"
	"github.com/google/uuid"
)

func (apiCfg *apiConfig) handlerCreateFeed(w http.ResponseWriter, r *http.Request, user database.User) {
	type parameters struct {
		Name string `json:"name"`
		URL string `json:"url"`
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

	err = apiCfg.DB.CreateFeed(r.Context(), database.CreateFeedParams{
		ID:        id,
		CreatedAt: now,
		UpdatedAt: now,
		Name:      params.Name,
		Url:       params.URL,
		UserID:    user.ID,
	})
	if err != nil {
		respondWithError(w, 500, fmt.Sprintf("Couldn't create feed: %v", err))
		return
	}

	feeds, err := apiCfg.DB.GetFeed(r.Context(), id)
	if err != nil {
		respondWithError(w, 500, fmt.Sprintf("Couldnt fetch feed %v", err))
	}
	

	respondWithJSON(w, 201,databaseFeedToFeed(feeds) )
}


func (apiCfg *apiConfig) handlerGetFeeds(w http.ResponseWriter,r *http.Request){
	feeds, err := apiCfg.DB.GetAllFeeds(r.Context())
	if err != nil {
		respondWithError(w, 500, fmt.Sprintf("Couldnt fetch feed %v", err))
	}
	

	respondWithJSON(w, 201,databaseFeedToFeeds(feeds) )

}


