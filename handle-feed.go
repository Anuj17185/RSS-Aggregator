package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"rssagg/internal/database"
	"time"
	"github.com/google/uuid"
)
func (apiCfg *apiConfig) handleCreatefeed(w http.ResponseWriter, r *http.Request,user database.User){
	type parameters struct{
		Name string `json:"name"`
		URL string `json:"url"`
	}
	decoder:=json.NewDecoder(r.Body)
	params:=parameters{}
	err:=decoder.Decode(&params)

	if err!=nil{
		respondwitherror(w,400,fmt.Sprintf("Erron:%v",err))
		return
	}
	feed,err:=apiCfg.DB.CreateFeed(r.Context(),database.CreateFeedParams{
		ID: uuid.New(),
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
		Name: params.Name,
		Url: params.URL,
		UserID: user.ID,
	})
	if err!=nil{
		respondwitherror(w,400,fmt.Sprintf("Error:%v",err))
		return
	}
	respondwithJson(w,200,databaseFeedToFeed(feed))
}

func (apicfg *apiConfig) handlegetfeeds(w http.ResponseWriter,r *http.Request){
	feeds,err:=apicfg.DB.GetFeeds(r.Context());
	if err!=nil{
		respondwitherror(w,400,fmt.Sprintf("Error:%v",err))
		return
	}
	respondwithJson(w,200,databaseFeedsToFeeds(feeds))
}