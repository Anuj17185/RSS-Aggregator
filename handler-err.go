package main
import(
	"net/http"
)
func handleerr(w http.ResponseWriter, r *http.Request){
	respondwitherror(w,400,"something went wrong")
}