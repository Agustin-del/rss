package main

import (
	"time"

	"github.com/Agustin-del/rss/internal/database"
	"github.com/google/uuid"
)

type User struct {
	ID uuid.UUID `json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Name string `json:"name"`
	ApiKey string `json:"api_key"`
}

func databaseUserToUser(dbUser database.User) User {
	return User {
		ID: dbUser.ID,
		CreatedAt: dbUser.CreatedAt,
		UpdatedAt: dbUser.UpdatedAt,
		Name: dbUser.Name,
		ApiKey: dbUser.ApiKey,
	}
}

type Feed struct {
	ID uuid.UUID `json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Name string `json:"name"`
	Url string `json:"url"`
	UserID uuid.UUID `json:"user_id"`
}

func databaseFeedToFeed(dbFeed database.Feed) Feed {
	return Feed {
		ID: dbFeed.ID,
		CreatedAt: dbFeed.CreatedAt,
		UpdatedAt: dbFeed.UpdatedAt,
		Name: dbFeed.Name,
		Url: dbFeed.Url,
		UserID: dbFeed.UserID,
	}
}

func databaseFeedsToFeeds(dbFeeds []database.Feed) []Feed {
	feeds := make([]Feed, 0, len(dbFeeds))
	for _, dbFeed := range dbFeeds {
		feeds = append(feeds, databaseFeedToFeed(dbFeed))
	}
	return feeds
}

type FeedFollow struct {
	ID uuid.UUID `json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	UserID uuid.UUID `json:"user_id"`
	FeedID uuid.UUID `json:"feed_id"`
}

func databaseFeedFollowToFeedFollow(fFollow database.FeedFollow) FeedFollow {
	return FeedFollow {
		ID: fFollow.ID,
		CreatedAt: fFollow.CreatedAt,
		UpdatedAt: fFollow.UpdatedAt,
		UserID: fFollow.UserID, 
		FeedID:fFollow.FeedID, 
	}
}

func databaseFeedFollowsToFeedFollows(databasefFollows []database.FeedFollow) []FeedFollow {
	fFollows := make([]FeedFollow, 0, len(databasefFollows))

	for _, fFollow := range databasefFollows {
		fFollows = append(fFollows, databaseFeedFollowToFeedFollow(fFollow))
	}

	return fFollows
}

type Post struct {
	ID uuid.UUID `json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Title string `json:"title"`
	Description *string `json:"description"`
	Published_at time.Time `json:"published_at"`
	Url string `json:"url"`
	FeedID uuid.UUID `json:"feed_id"`
}

func databasePostToPost(databasePost database.Post) Post {
	var description *string
	if databasePost.Description.Valid {
		description = &databasePost.Description.String
	}

	return Post {
		ID: databasePost.ID,
		CreatedAt: databasePost.CreatedAt,
		UpdatedAt: databasePost.UpdatedAt,
		Title: databasePost.Title, 
		Description: description,
		Published_at: databasePost.PublishedAt, 
		Url: databasePost.Url,
		FeedID:databasePost.FeedID, 
	}
}

func databasePostsToPosts(databasePosts []database.Post) []Post {
	posts := make([]Post, 0, len(databasePosts))

	for _, post := range databasePosts {
		posts = append(posts, databasePostToPost(post))
	}

	return posts
}
