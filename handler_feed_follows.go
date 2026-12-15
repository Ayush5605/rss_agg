package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	database "github.com/Ayush5605/rss_agg/internal/database"
	"github.com/go-chi/chi"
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

func (apiCfg *apiConfig) handlerGetFeedFollows(w http.ResponseWriter, r *http.Request, user database.User) {
	feeds, err := apiCfg.DB.GetFeedFollowsForUser(r.Context(), user.ID)
	if err != nil {
		respondWithError(w, 500, fmt.Sprintf("Couldnt fetch feed followed by users %v", err))
	}

	respondWithJSON(w, 201, databaseFeedFollowsToFeeds(feeds))

}

func (apiCfg *apiConfig) handlerDeleteFeedFollow(w http.ResponseWriter, r *http.Request, user database.User) {
	feedFollowId := chi.URLParam(r, "feedFollowID")

	err := apiCfg.DB.DeleteFeedFollow(r.Context(), database.DeleteFeedFollowParams{
		ID:     feedFollowId,
		UserID: user.ID,
	})
	if err != nil {
		respondWithError(w, 500, fmt.Sprintf("couldnt delete feed %v", err))
		return
	}

	respondWithJSON(w, 200, struct{}{})
}
