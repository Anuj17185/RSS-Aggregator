package main

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"os"
	"rssagg/internal/database"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/cors"
	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
)

type apiConfig struct {
	DB *database.Queries
}

func main(){
	fmt.Print("Server Stating on port 8080")

	godotenv.Load(".env")
	
	port:=os.Getenv("PORT")
	if port==""{
		log.Fatalf("Port not found")
	}
	db:=os.Getenv("DB_URL")
	if db==""{
		log.Fatal("Database not found")
	}

	conn,err:=sql.Open("postgres",db)

	if err!=nil{
		log.Fatal("Can't connect to the database")
	}
	queries:= database.New(conn)
	apicfg:=apiConfig{
		DB:queries,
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
	v1router.Post("/user",apicfg.handleCreateuser)
	v1router.Get("/user",apicfg.middlewareauth(apicfg.Getuserbyapi))
	v1router.Post("/feed",apicfg.middlewareauth(apicfg.handleCreatefeed))
	v1router.Get("/feeds",apicfg.handlegetfeeds)
	router.Mount("/v1",v1router)


	srv:=&http.Server{
		Handler: router,
		Addr: "localhost:"+port ,
	}
	if err:=srv.ListenAndServe();err!=nil{
		log.Fatal("Error detected")
	}

}