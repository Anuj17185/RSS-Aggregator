package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"rssagg/internal/auth"
	"rssagg/internal/database"
	"time"

	"github.com/google/uuid"
)
func (apiCfg *apiConfig) handleCreateuser(w http.ResponseWriter, r *http.Request){
	type parameters struct{
		Name string `json:"name"`
	}
	decoder:=json.NewDecoder(r.Body)
	params:=parameters{}
	err:=decoder.Decode(&params)

	if err!=nil{
		respondwitherror(w,400,fmt.Sprintf("Erron:%v",err))
		return
	}
	user,err:=apiCfg.DB.CreateUser(r.Context(),database.CreateUserParams{
		ID: uuid.New(),
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
		Name: params.Name,
	})
	if err!=nil{
		respondwitherror(w,400,fmt.Sprintf("Error:%v",err))
		return
	}
	respondwithJson(w,200,databaseUserToUser(user))
}
func (apicfg *apiConfig) Getuserbyapi(w http.ResponseWriter,r *http.Request){
	apikey,err:=auth.Getapikey(r.Header)
	if err!=nil{
		respondwithJson(w,400,fmt.Sprintf("error:%v",err))
		return
	}
	user,err:=apicfg.DB.GetUserByApikey(r.Context(),apikey)
	if err!=nil{
		respondwithJson(w,400,fmt.Sprintf("error:%v",err))
		return
	}
	respondwithJson(w,200,databaseUserToUser(user))
}