package main

import (
	"log"
	"net/http"
)
func handleerr(w http.ResponseWriter, r *http.Request){
	log.Printf("Reached here")
	respondwitherror(w,400,"something went wrong")
}