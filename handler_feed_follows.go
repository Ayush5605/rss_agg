package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	database "github.com/Ayush5605/rss_agg/internal/database"
	"github.com/google/uuid"
)

func (apiCfg *apiConfig) handlerCreateFeedFollow(w http.ResponseWriter, r *http.Request, user database.User) {
	type parameters struct {
		FeedID uuid.UUID `json:"feed_id"`
	}

	decoder := json.NewDecoder(r.Body)
	params := parameters{}

	err := decoder.Decode(&params)
	if err != nil {
		respondWithError(w, 400, fmt.Sprintf("Error parsing JSON: %v", err))
		return
	}

	id := uuid.NewString()
	now := time.Now().UTC()

	err = apiCfg.DB.CreateFeedFollow(r.Context(), database.CreateFeedFollowParams{
		ID:        id,
		CreatedAt: now,
		UpdatedAt: now,

		UserID: user.ID,
		FeedID: params.FeedID.String(),
	})
	if err != nil {
		respondWithError(w, 500, fmt.Sprintf("Couldn't create feed follow: %v", err))
		return
	}

	feed_follow, err := apiCfg.DB.GetFeedFollow(r.Context(), id)
	if err != nil {
		respondWithError(w, 500, fmt.Sprintf("Couldnt fetch feed %v", err))
	}

	respondWithJSON(w, 201, databaseFeedToFollows(feed_follow))
}

// func (apiCfg *apiConfig) handlerGetFeeds(w http.ResponseWriter,r *http.Request){
// 	feeds, err := apiCfg.DB.GetAllFeeds(r.Context())
// 	if err != nil {
// 		respondWithError(w, 500, fmt.Sprintf("Couldnt fetch feed %v", err))
// 	}

// 	respondWithJSON(w, 201,databaseFeedToFeeds(feeds) )

// }
