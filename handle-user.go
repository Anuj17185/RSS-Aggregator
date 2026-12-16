package main

import (
	"log"
	"net/http"
)
func (apiCfg *apiConfig) handleCreateuser(w http.ResponseWriter, r *http.Request){
	log.Printf("Reached here")
	respondwitherror(w,400,"something went wrong")
}