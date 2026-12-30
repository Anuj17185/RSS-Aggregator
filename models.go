package main

import (
	"rssagg/internal/database"
	"time"
	"github.com/google/uuid"
)

type User struct {
	ID        uuid.UUID `json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Name      string	`json:"name"`
	ApiKey    string	`json:"api_key"`
}

type Feed struct{
	ID        uuid.UUID `json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Name      string	`json:"name"`
	Url       string	`json:"url"`
	UserID    uuid.UUID	`json:"userid"`
}

func databaseUserToUser(dbUser database.User) User{
	return User{
		ID:dbUser.ID,
		CreatedAt: dbUser.CreatedAt,
		UpdatedAt: dbUser.UpdatedAt,
		Name: dbUser.Name,
		ApiKey:dbUser.ApiKey,
	}
}
func databaseFeedToFeed(dbfeed database.Feed) Feed{
	return Feed{
		ID: dbfeed.ID,
		CreatedAt: dbfeed.CreatedAt,
		UpdatedAt: dbfeed.UpdatedAt,
		Name: dbfeed.Name,
		Url: dbfeed.Url,
		UserID: dbfeed.UserID,
	}
}
func databaseFeedsToFeeds(dbfeeds[] database.Feed) []Feed{
	feeds:=[]Feed{}
	for _,dbfeed := range dbfeeds{
		feeds = append(feeds, databaseFeedToFeed(dbfeed))
	}
	return feeds
}