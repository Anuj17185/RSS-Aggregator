package main

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/cors"
	"github.com/joho/godotenv"
)


func main(){
	fmt.Print("Server Stating on port 8080")

	godotenv.Load(".env")
	
	port:=os.Getenv("PORT")
	if port==""{
		log.Fatalf("Port not found")
	}
	router:=chi.NewRouter()

	router.Use(cors.Handler(cors.Options{
		AllowedOrigins: []string{"https://*","http://*"},
		AllowedMethods:     []string{"GET","POST","PUT","DELETE","OPTIONS"},
		AllowedHeaders:     []string{"*"},
		ExposedHeaders:     []string{"Link"},
		AllowCredentials:   false,
		MaxAge:             300,
		OptionsPassthrough: false,
		Debug:              false,
	}))

	v1router:=chi.NewRouter()
	v1router.Get("/healthz",handlereadiness)
	v1router.Get("/err",handleerr)
	router.Mount("/v1",v1router)


	srv:=&http.Server{
		Handler: router,
		Addr: "localhost:"+port ,
	}
	if err:=srv.ListenAndServe();err!=nil{
		log.Fatal("Error detected")
	}

}