package main
import(
	"net/http"
)
func handlereadiness(w http.ResponseWriter, r *http.Request){
	respondwithJson(w,200,struct{}{})
}