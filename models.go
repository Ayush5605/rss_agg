package main

import (
	"time"

	database "github.com/Ayush5605/rss_agg/internal/database"
)

type User struct {
	ID        string    `json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Name      string    `json:"name"`
	APIKey    string    `json:"api_key"`
}

type Feed struct {
	ID        string    `json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Name      string    `json:"name"`
	Url       string    `json:"url"`
	UserID    string    `json:"user_id"`
}

type FeedFollow struct {
	ID        string    `json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	UserID    string    `json:"user_id"`
	FeedID    string    `json:"feed_id"`
}

type Post struct{
	ID          string  `json:"id"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time`json:"updated_at"`
	Title       string  `json:"title"`
	Description *string `json:"description"`
	PublishedAt time.Time `json:"published_at"`
	Url         string   `json:"url"`
	FeedID      string    `json:"feed_id"`

}

func databaseUserToUser(dbUser database.User) User {
	return User{
		ID:        dbUser.ID,
		CreatedAt: dbUser.CreatedAt,
		UpdatedAt: dbUser.UpdatedAt,
		Name:      dbUser.Name,
		APIKey:    dbUser.ApiKey,
	}

}

func databaseFeedToFeed(dbFeed database.Feed) Feed {

	return Feed{
		ID:        dbFeed.ID,
		CreatedAt: dbFeed.CreatedAt,
		UpdatedAt: dbFeed.UpdatedAt,
		Name:      dbFeed.Name,
		Url:       dbFeed.Url,
		UserID:    dbFeed.UserID,
	}
}

func databaseFeedToFeeds(dbFeeds []database.Feed) []Feed {
	feeds := []Feed{}

	for _, dbFeed := range dbFeeds {
		feeds = append(feeds, databaseFeedToFeed(dbFeed))
	}
	return feeds
}

func databaseFeedToFollows(dbFeedFollow database.FeedFollow) FeedFollow {

	return FeedFollow{
		ID:        dbFeedFollow.ID,
		CreatedAt: dbFeedFollow.CreatedAt,
		UpdatedAt: dbFeedFollow.UpdatedAt,

		UserID: dbFeedFollow.UserID,
		FeedID: dbFeedFollow.FeedID,
	}
}

func databaseFeedFollowsToFeeds(dbFeedFollows []database.FeedFollow) []FeedFollow {
	feed_follows := []FeedFollow{}

	for _, dbFeedFollow := range dbFeedFollows {
		feed_follows = append(feed_follows, databaseFeedToFollows(dbFeedFollow))
	}
	return feed_follows
}


func databasePostToPost(dbPost database.Post)Post{

	var description *string
	if dbPost.Description.Valid{
		description=&dbPost.Description.String
	}
	return Post{
		ID: dbPost.ID,
		CreatedAt: dbPost.CreatedAt,
		UpdatedAt: dbPost.UpdatedAt,
		Title: dbPost.Title,
		Description:description ,
		PublishedAt: dbPost.UpdatedAt,
		Url: dbPost.Url,
		FeedID: dbPost.FeedID,

	}
}

func databasePostsToPosts(dbPosts []database.Post) []Post{
	posts :=[]Post{}
	for _,dbPosts :=range dbPosts{
		posts=append(posts,databasePostToPost(dbPosts))
	}
	return posts
}
