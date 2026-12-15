package main

import (
	"encoding/json"
	"log"
	"net/http"
)

func respondwitherror(w http.ResponseWriter,code int,msg string){
	if code>499{
		log.Printf("Error:%v",msg)
	}
	type errResponse struct{
		Error string `json:"error"`
	}

	respondwithJson(w ,code,errResponse{
		Error:msg,
	})
}

func respondwithJson(w http.ResponseWriter,code int,payload interface{}){
	dat,err:=json.Marshal(payload)
	if err!=nil{
		log.Printf("marshal payload error:%v",err)
		w.WriteHeader(500)
		return
	}
	w.Header().Add("Content-Type","application.json")
	w.WriteHeader(code)
	w.Write(dat)
}