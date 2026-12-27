package main

import (
	"fmt"
	"net/http"
	"rssagg/internal/auth"
	"rssagg/internal/database"
)
type authhandler func(http.ResponseWriter,*http.Request,database.User)

func (apicfg *apiConfig) middlewareauth(handler authhandler) http.HandlerFunc{
	return func(w http.ResponseWriter,r *http.Request){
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
			handler(w,r,user)
	}
}
